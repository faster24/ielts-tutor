import json
import threading
import unittest
import urllib.error
import urllib.request
from http.server import ThreadingHTTPServer

import server


class FakeTTS:
    def synthesize(self, text, voice, speed):
        return b"RIFF" + text.encode()


class FakeASR:
    def __init__(self):
        self.calls = []

    def transcribe(self, audio):
        self.calls.append(audio)
        return {"text": "hello", "duration_s": 1.0, "words": []}


class ServerTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.asr = FakeASR()
        handler = type("H", (server.Handler,), {"engines": {"tts": FakeTTS(), "asr": cls.asr}})
        cls.httpd = ThreadingHTTPServer(("127.0.0.1", 0), handler)
        cls.base = f"http://127.0.0.1:{cls.httpd.server_port}"
        threading.Thread(target=cls.httpd.serve_forever, daemon=True).start()

    @classmethod
    def tearDownClass(cls):
        cls.httpd.shutdown()

    def call(self, path, body=None, ctype="application/json"):
        req = urllib.request.Request(self.base + path, data=body, headers={"Content-Type": ctype})
        try:
            with urllib.request.urlopen(req) as r:
                return r.status, r.headers["Content-Type"], r.read()
        except urllib.error.HTTPError as e:
            return e.code, e.headers["Content-Type"], e.read()

    def test_health(self):
        status, _, body = self.call("/health")
        self.assertEqual(status, 200)
        self.assertEqual(json.loads(body)["status"], "ok")

    def test_synthesize(self):
        status, ctype, body = self.call("/synthesize", json.dumps({"text": " Hi "}).encode())
        self.assertEqual((status, ctype, body), (200, "audio/wav", b"RIFFHi"))

    def test_synthesize_rejects_bad_text(self):
        for payload in [{"text": ""}, {"text": "x" * 2001}, [1]]:
            self.assertEqual(self.call("/synthesize", json.dumps(payload).encode())[0], 400, payload)
        self.assertEqual(self.call("/synthesize", b"{not json")[0], 400)

    def test_transcribe(self):
        status, _, body = self.call("/transcribe", b"audio", "audio/webm;codecs=opus")
        self.assertEqual(status, 200)
        self.assertEqual(json.loads(body)["text"], "hello")
        self.assertEqual(self.asr.calls[-1], b"audio")

    def test_transcribe_rejects(self):
        self.assertEqual(self.call("/transcribe", b"x", "text/plain")[0], 415)
        self.assertEqual(self.call("/transcribe", b"", "audio/webm")[0], 400)
        big = b"x" * (server.MAX_AUDIO_BYTES + 1)
        self.assertEqual(self.call("/transcribe", big, "audio/webm")[0], 413)

    def test_unknown_path(self):
        self.assertEqual(self.call("/nope", b"{}")[0], 404)


if __name__ == "__main__":
    unittest.main()
