"""Tests for the parts of transcribe.py that need no model: they run in the image, without a network."""
import os
import sys
import tempfile
import unittest
import wave
from types import SimpleNamespace as NS

import numpy as np

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import transcribe  # noqa: E402


class Vocabulary(unittest.TestCase):
    def test_an_empty_file_gives_no_prompt(self):
        self.assertIsNone(transcribe.fit_vocabulary("# only a comment\n\n", len))

    def test_lines_become_one_prompt_without_comments(self):
        text = "# names\nAnna Muster\n\nLindenau\n"
        self.assertEqual(transcribe.fit_vocabulary(text, len), "Anna Muster, Lindenau.")

    def test_the_model_reads_only_a_short_prompt_so_the_first_entries_are_kept(self):
        text = "Anna\nLindenau\nNeumann\nAltstadt\n"
        # a count of characters stands in for the model's count of tokens
        self.assertEqual(transcribe.fit_vocabulary(text, len, budget=16), "Anna, Lindenau.")
        self.assertIsNone(transcribe.fit_vocabulary(text, len, budget=3))


class Heard(unittest.TestCase):
    def test_words_are_written_with_their_probability_and_the_seconds_of_their_stretch(self):
        seg = NS(start=0.0, end=5.71234, words=[NS(word=" Soy", probability=0.23999), NS(word=" yo.", probability=1.0)])
        self.assertEqual(transcribe.heard([seg]), [
            {"start": 0.0, "end": 5.71, "words": [{"word": "Soy", "p": 0.24}, {"word": "yo.", "p": 1.0}]}])

    def test_the_hearings_asked_for_are_known(self):
        self.assertEqual(transcribe.hearings("plain clean"), [("plain", ""), ("clean", transcribe.PASSES["clean"])])
        with self.assertRaises(SystemExit):
            transcribe.hearings("plain loud")


class Decode(unittest.TestCase):
    """The audio as the model gets it: 16 kHz, one channel; for the hearing "clean" with the hum taken out."""

    def setUp(self):
        self.dir = tempfile.TemporaryDirectory()
        self.path = os.path.join(self.dir.name, "tone.wav")
        rate, seconds = 44100, 2
        t = np.arange(rate * seconds) / rate
        # a mains hum below the voice and a tone inside it, on two channels
        signal = 0.4 * np.sin(2 * np.pi * 50 * t) + 0.4 * np.sin(2 * np.pi * 1000 * t)
        frames = np.repeat((signal * 32767).astype("<i2")[:, None], 2, axis=1)
        with wave.open(self.path, "wb") as f:
            f.setnchannels(2)
            f.setsampwidth(2)
            f.setframerate(rate)
            f.writeframes(frames.tobytes())

    def tearDown(self):
        self.dir.cleanup()

    @staticmethod
    def part(samples, hertz):
        t = np.arange(len(samples)) / transcribe.RATE
        return abs(np.dot(samples, np.exp(-2j * np.pi * hertz * t))) / len(samples)

    def test_plain_is_the_audio_at_the_rate_of_the_model_on_one_channel(self):
        samples = transcribe.decode(self.path)
        self.assertEqual(samples.dtype, np.float32)
        self.assertEqual(samples.ndim, 1)
        self.assertAlmostEqual(len(samples) / transcribe.RATE, 2.0, delta=0.05)
        self.assertGreater(self.part(samples, 1000), 0.15)
        self.assertGreater(self.part(samples, 50), 0.15)

    def test_clean_takes_the_hum_out_and_leaves_the_voice_band(self):
        plain = transcribe.decode(self.path)
        clean = transcribe.decode(self.path, transcribe.PASSES["clean"])
        self.assertAlmostEqual(len(clean) / transcribe.RATE, 2.0, delta=0.05)
        self.assertLess(self.part(clean, 50), self.part(plain, 50) / 2)
        self.assertGreater(self.part(clean, 1000), self.part(plain, 1000) / 2)


if __name__ == "__main__":
    unittest.main()
