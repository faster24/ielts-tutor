"""Kokoro TTS service. Runs in conda env "kokoro" (see environment.yml).

Endpoints:
  GET  /health      -> {"status": "ok"}
  POST /synthesize  {"text": str, "voice": str} -> audio/wav
       Not built yet: returns 501. See feature-lists.json "tts-synthesize".
       Long text must go through chunking.chunk_text() before Kokoro.
"""
import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from log import get_logger, info

log = get_logger()

HOST = os.environ.get("TTS_HOST", "127.0.0.1")  # localhost only: backend is the sole caller
PORT = int(os.environ.get("TTS_PORT", "8001"))


class Handler(BaseHTTPRequestHandler):
    def log_request(self, code="-", size="-"):
        info(log, "request", method=self.command, path=self.path, status=int(code))

    def log_message(self, fmt, *args):  # silence default stderr access log
        pass

    def _json(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self.path == "/health":
            self._json(200, {"status": "ok"})
        else:
            self._json(404, {"error": "not found"})

    def do_POST(self):
        if self.path == "/synthesize":
            self._json(501, {"error": "not implemented"})
        else:
            self._json(404, {"error": "not found"})


if __name__ == "__main__":
    info(log, "tts listening", addr=f"{HOST}:{PORT}")
    ThreadingHTTPServer((HOST, PORT), Handler).serve_forever()
