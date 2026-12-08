"""Model engines: Kokoro TTS and faster-whisper ASR.

Heavy imports happen on first use, so the HTTP layer and its tests run without the models installed.
Each engine serialises inference with a lock (models are not thread-safe).
"""
import io
import os
import threading

from chunking import chunk_text

SAMPLE_RATE = 24000  # Kokoro output rate
DEFAULT_VOICE = "af_heart"
ASR_MODEL = os.environ.get("ASR_MODEL", "small.en")  # base.en is faster but mis-hears accented speech
ASR_RATE = 16000


def decode_audio(audio_bytes, rate=ASR_RATE):
    """webm/ogg/wav bytes -> mono float32 numpy at `rate`, via PyAV.

    Done here instead of faster-whisper's decode_audio, which passes a PyAV kwarg removed in PyAV 15+.
    """
    import av
    import numpy as np

    try:
        with av.open(io.BytesIO(audio_bytes), mode="r") as container:
            resampler = av.AudioResampler(format="flt", layout="mono", rate=rate)
            chunks = []
            for frame in container.decode(audio=0):
                chunks += [f.to_ndarray().reshape(-1) for f in resampler.resample(frame)]
            chunks += [f.to_ndarray().reshape(-1) for f in resampler.resample(None)]
    except (av.error.FFmpegError, IndexError) as e:  # IndexError: no audio stream
        raise ValueError(f"cannot decode audio: {e}") from None
    if not chunks:
        raise ValueError("cannot decode audio: no samples")
    return np.concatenate(chunks).astype(np.float32)


class Kokoro:
    def __init__(self):
        self._pipe = None
        self._lock = threading.Lock()

    def load(self):
        with self._lock:
            if self._pipe is None:
                from kokoro import KPipeline

                self._pipe = KPipeline(lang_code="a", repo_id="hexgrad/Kokoro-82M")  # "a" = American English
        return self._pipe

    def synthesize(self, text, voice=DEFAULT_VOICE, speed=1.0):
        """Text -> WAV bytes. Long text is split by chunk_text before Kokoro sees it."""
        import numpy as np
        import soundfile as sf

        pipe = self.load()
        parts = []
        with self._lock:
            for chunk in chunk_text(text):
                for result in pipe(chunk, voice=voice, speed=speed, split_pattern=None):
                    audio = result.audio
                    if audio is not None:
                        parts.append(audio.cpu().numpy() if hasattr(audio, "cpu") else np.asarray(audio))
        if not parts:
            raise ValueError("no audio produced")
        buf = io.BytesIO()
        sf.write(buf, np.concatenate(parts), SAMPLE_RATE, format="WAV", subtype="PCM_16")
        return buf.getvalue()


class Whisper:
    def __init__(self):
        self._model = None
        self._lock = threading.Lock()

    def load(self):
        with self._lock:
            if self._model is None:
                from faster_whisper import WhisperModel

                self._model = WhisperModel(ASR_MODEL, device="cpu", compute_type="int8")
        return self._model

    def transcribe(self, audio_bytes):
        """Audio bytes (webm/ogg/wav, decoded by PyAV) -> {text, duration_s, words}.

        Never given the target/expected text: a primed ASR hides learner mistakes (docs/ARCHITECTURE.md).
        """
        model = self.load()
        samples = decode_audio(audio_bytes)
        with self._lock:
            segments, info = model.transcribe(
                samples, language="en", word_timestamps=True, vad_filter=True, beam_size=5)
            segments = list(segments)
        words = [{"word": w.word.strip(), "start": round(w.start, 2), "end": round(w.end, 2),
                  "confidence": round(w.probability, 3)} for s in segments for w in (s.words or [])]
        return {"text": " ".join(s.text.strip() for s in segments).strip(),
                "duration_s": round(info.duration, 2), "words": words}
