"""Fixed text chunking for TTS.

Kokoro handles at most ~510 phoneme tokens per pass, so long text must be split before synthesis.
Rules (deterministic, same input -> same chunks):
  1. Normalise whitespace.
  2. Split into sentences at . ! ? (keeping the punctuation).
  3. Greedily pack whole sentences into chunks of at most MAX_CHARS.
  4. A sentence longer than MAX_CHARS is split at word boundaries.
  5. A single word longer than MAX_CHARS is hard-split every MAX_CHARS characters.
"""
import re

MAX_CHARS = 300  # conservative: well under Kokoro's 510-token limit for English

_SENTENCE_END = re.compile(r"(?<=[.!?])\s+")


def chunk_text(text, max_chars=MAX_CHARS):
    if max_chars < 1:
        raise ValueError("max_chars must be >= 1")
    text = " ".join(text.split())
    if not text:
        return []

    pieces = []
    for sentence in _SENTENCE_END.split(text):
        pieces.extend(_split_long(sentence, max_chars))

    chunks, current = [], ""
    for piece in pieces:
        candidate = f"{current} {piece}" if current else piece
        if len(candidate) <= max_chars:
            current = candidate
        else:
            chunks.append(current)
            current = piece
    if current:
        chunks.append(current)
    return chunks


def _split_long(sentence, max_chars):
    if len(sentence) <= max_chars:
        return [sentence]
    out, current = [], ""
    for word in sentence.split(" "):
        while len(word) > max_chars:  # rule 5
            if current:
                out.append(current)
                current = ""
            out.append(word[:max_chars])
            word = word[max_chars:]
        candidate = f"{current} {word}" if current else word
        if len(candidate) <= max_chars:
            current = candidate
        else:
            out.append(current)
            current = word
    if current:
        out.append(current)
    return out
