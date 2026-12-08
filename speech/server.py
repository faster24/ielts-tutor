"""Speech service: Kokoro TTS + faster-whisper ASR. Localhost only; the Go API is the sole caller.

Endpoints:
  GET  /health                                   -> {"status": "ok", "models_loaded": bool}
  POST /synthesize  {"text", "voice"?, "speed"?} -> audio/wav
  POST /transcribe  raw audio body (audio/webm|ogg|wav, <= 2 MB) -> {"text", "duration_s", "words": [...]}
Returns raw model output only: no scoring, no lessons (docs/BOUNDARIES.md).
"""
import json
import os
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from engines import ASR_MODEL, DEFAULT_VOICE, Kokoro, Whisper
from log import get_logger, info

log = get_logger()

HOST = os.environ.get("SPEECH_HOST", "127.0.0.1")  # localhost only: backend is the sole caller
PORT = int(os.environ.get("SPEECH_PORT", "8001"))
MAX_AUDIO_BYTES = 2 * 1024 * 1024
MAX_TEXT_CHARS = 2000
AUDIO_TYPES = ("audio/webm", "audio/ogg", "audio/wav", "audio/x-wav")

ENGINES = {"tts": Kokoro(), "asr": Whisper()}
READY = threading.Event()


class Handler(BaseHTTPRequestHandler):
    engines = ENGINES

    def log_request(self, code="-", size="-"):
        info(log, "request", method=self.command, path=self.path, status=int(code))

    def log_message(self, fmt, *args):  # silence default stderr access log
        pass

    def _send(self, status, body, ctype):
        self.send_response(status)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _json(self, status, obj):
        self._send(status, json.dumps(obj).encode(), "application/json")

    def _body(self, limit):
        n = int(self.headers.get("Content-Length") or 0)
        if n <= 0:
            raise ValueError("empty body")
        if n > limit:
            raise OverflowError(f"body over {limit} bytes")
        return self.rfile.read(n)

    def do_GET(self):
        if self.path == "/health":
            self._json(200, {"status": "ok", "models_loaded": READY.is_set()})
        else:
            self._json(404, {"error": "not found"})

    def do_POST(self):
        try:
            if self.path == "/synthesize":
                req = json.loads(self._body(64 * 1024))
                text = (req.get("text") or "").strip() if isinstance(req, dict) else ""
                if not text or len(text) > MAX_TEXT_CHARS:
                    return self._json(400, {"error": f"text must be 1..{MAX_TEXT_CHARS} chars"})
                wav = self.engines["tts"].synthesize(text, req.get("voice") or DEFAULT_VOICE,
                                                     float(req.get("speed") or 1.0))
                return self._send(200, wav, "audio/wav")
            if self.path == "/transcribe":
                ctype = (self.headers.get("Content-Type") or "").split(";")[0].strip()
                if ctype not in AUDIO_TYPES:
                    return self._json(415, {"error": f"unsupported content type {ctype!r}"})
                return self._json(200, self.engines["asr"].transcribe(self._body(MAX_AUDIO_BYTES)))
            return self._json(404, {"error": "not found"})
        except OverflowError as e:
            self._json(413, {"error": str(e)})
        except (ValueError, json.JSONDecodeError) as e:
            self._json(400, {"error": str(e)})
        except Exception as e:  # model failure: report, keep serving
            log.exception("inference failed")
            self._json(500, {"error": f"inference failed: {type(e).__name__}"})


def warmup():
    """Load both models in the background so the first real request is fast."""
    try:
        ENGINES["tts"].synthesize("Hello.")
        ENGINES["asr"].load()
        READY.set()
        info(log, "models loaded")
    except Exception:
        log.exception("warmup failed")


if __name__ == "__main__":
    threading.Thread(target=warmup, daemon=True).start()
    info(log, "speech listening", addr=f"{HOST}:{PORT}", asr_model=ASR_MODEL)
    ThreadingHTTPServer((HOST, PORT), Handler).serve_forever()
