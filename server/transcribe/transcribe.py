"""Hear the family's voice messages with a Whisper model on this machine; nothing leaves the container.

  transcribe.py --download        fetch the model into /models (the only run with a network)
  transcribe.py FILE...           write /out/<FILE>.json for each audio: every word the model heard,
                                  with the probability it gave it, once per hearing

The text the family checks is made from that file by the tools (tools/transcript.go), in the
language of the research folder. Environment: MODEL (large-v3), COMPUTE (int8; float32 is slower
and a little more exact), LANG_CODE (the language spoken; empty: the model tells), PASSES (the
hearings, "plain clean"), BEAM (5), VAD (1: silence is cut out before the model hears),
VOCABULARY (a file of names and places, one per line, # for comments).
"""
import datetime
import json
import os
import sys

RATE = 16000  # what the model hears

# The hearings of one audio. "plain" is the audio as it was recorded. "clean" takes out what lies
# below and above a voice (hum, hiss) and a steady noise behind it. The model was trained on noisy
# audio and does not hear the cleaned one reliably better: on two short messages (30 December 2026,
# 24 settings: filters, the cut of silence, the width of the search, the arithmetic, the word list)
# one doubtful word came out right in some settings and wrong in others, and two words of a
# clipped sentence were wrong in all of them. So both hearings are kept, and where they differ the
# family sees both readings: the settings do not decide a doubtful word, the family does.
PASSES = {
    "plain": "",
    "clean": "highpass=f=100,lowpass=f=7000,afftdn=nr=12:nf=-30:tn=1",
}

# The model reads at most 224 tokens of a prompt and drops the beginning of a longer one.
PROMPT_TOKENS = 200


def fit_vocabulary(text, count, budget=PROMPT_TOKENS):
    """Names and places from a file, joined into the prompt that tells the model how they are spelt:
    as many of the first entries as the model reads (count: the length of a text in its tokens)."""
    entries = [line.strip() for line in text.splitlines() if line.strip() and not line.strip().startswith("#")]
    kept = []
    for entry in entries:
        if count(", ".join(kept + [entry]) + ".") > budget:
            break
        kept.append(entry)
    return ", ".join(kept) + "." if kept else None


def hearings(names):
    """The hearings asked for, each with its filters."""
    unknown = [n for n in names.split() if n not in PASSES]
    if unknown or not names.split():
        sys.exit(f"PASSES: unknown hearing {' '.join(unknown)!r}; there are: {' '.join(PASSES)}")
    return [(n, PASSES[n]) for n in names.split()]


def decode(path, filters=""):
    """The audio as the model gets it: 16 kHz, one channel, after these ffmpeg filters."""
    import av
    import numpy as np

    chunks = []
    with av.open(path) as container:
        stream = container.streams.audio[0]
        graph = av.filter.Graph()
        nodes = [graph.add_abuffer(template=stream)]
        # one channel first: a file that does not name its channels (many WAVs) would pass a filter
        # that works channel by channel untouched
        chain = ["aformat=channel_layouts=mono"] + [f for f in filters.split(",") if f] + [f"aresample={RATE}", "aformat=sample_fmts=flt"]
        for spec in chain:
            name, _, args = spec.partition("=")
            nodes.append(graph.add(name, args or None))
        nodes.append(graph.add("abuffersink"))
        graph.link_nodes(*nodes).configure()

        def pull():
            while True:
                try:
                    chunks.append(graph.pull().to_ndarray().reshape(-1))
                except (av.error.BlockingIOError, av.error.EOFError):
                    return

        for frame in container.decode(stream):
            graph.push(frame)
            pull()
        graph.push(None)
        pull()
    return np.concatenate(chunks).astype(np.float32) if chunks else np.zeros(0, np.float32)


def heard(segments):
    """What the model heard, as it is written to the file."""
    return [{"start": round(s.start, 2), "end": round(s.end, 2),
             "words": [{"word": w.word.strip(), "p": round(w.probability, 3)} for w in s.words]}
            for s in segments]


def main(args):
    from faster_whisper import WhisperModel

    model_name = os.environ.get("MODEL") or "large-v3"
    download = "--download" in args
    model = WhisperModel(model_name, device="cpu", compute_type=os.environ.get("COMPUTE") or "int8",
                         download_root="/models", local_files_only=not download)
    if download:
        print(f"model {model_name} ready")
        return
    lang = os.environ.get("LANG_CODE") or None
    vocabulary = os.environ.get("VOCABULARY")
    prompt = None
    if vocabulary:
        with open(vocabulary, encoding="utf-8") as f:
            prompt = fit_vocabulary(f.read(), lambda text: len(model.hf_tokenizer.encode(text, add_special_tokens=False).ids))
    for path in args:
        passes, seconds = [], 0.0
        for name, filters in hearings(os.environ.get("PASSES") or "plain clean"):
            samples = decode(path, filters)
            seconds = len(samples) / RATE
            segments, info = model.transcribe(
                samples, language=lang, beam_size=int(os.environ.get("BEAM") or "5"),
                vad_filter=(os.environ.get("VAD") or "1") == "1", word_timestamps=True,
                condition_on_previous_text=False, initial_prompt=prompt)
            passes.append({"name": name, "segments": heard(segments)})
            lang = lang or info.language  # the first hearing tells the language, the others keep it
        name = os.path.basename(path)
        with open(os.path.join("/out", name + ".json"), "w", encoding="utf-8") as f:
            json.dump({"file": name, "seconds": round(seconds, 1), "language": lang, "model": model_name,
                       "date": datetime.date.today().isoformat(), "passes": passes}, f, ensure_ascii=False, indent=1)
        print(f"{name}: {seconds:.0f} s, heard {len(passes)} times")


if __name__ == "__main__":
    main(sys.argv[1:])
