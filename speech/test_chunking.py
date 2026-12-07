import unittest

from chunking import chunk_text


class ChunkTextTest(unittest.TestCase):
    def test_empty(self):
        self.assertEqual(chunk_text("   \n "), [])

    def test_short_text_is_one_chunk(self):
        self.assertEqual(chunk_text("Hello there.  How are you?"), ["Hello there. How are you?"])

    def test_packs_sentences_without_splitting_them(self):
        text = "One two. Three four. Five six."
        self.assertEqual(chunk_text(text, max_chars=20), ["One two. Three four.", "Five six."])

    def test_long_sentence_splits_on_words(self):
        self.assertEqual(chunk_text("aaa bbb ccc ddd", max_chars=7), ["aaa bbb", "ccc ddd"])

    def test_huge_word_hard_split(self):
        self.assertEqual(chunk_text("abcdefghij", max_chars=4), ["abcd", "efgh", "ij"])

    def test_invariants_on_long_text(self):
        text = ("The quick brown fox jumps over the lazy dog. " * 40) + "x" * 700
        chunks = chunk_text(text, max_chars=100)
        self.assertTrue(all(0 < len(c) <= 100 for c in chunks))
        self.assertEqual("".join(chunks).replace(" ", ""), " ".join(text.split()).replace(" ", ""))
        self.assertEqual(chunks, chunk_text(text, max_chars=100))  # deterministic

    def test_bad_max(self):
        with self.assertRaises(ValueError):
            chunk_text("hi", max_chars=0)


if __name__ == "__main__":
    unittest.main()
