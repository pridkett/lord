#!/usr/bin/env python3
"""Synthesize LORD's original cues and encode their checked-in Opus copies."""
import math
from pathlib import Path
import random
import struct
import subprocess

RATE = 48_000
HERE = Path(__file__).resolve().parent


def tone(frequency, t):
    return math.sin(math.tau * frequency * t)


def note(t, frequency, duration, decay):
    if not 0 <= t < duration:
        return 0
    envelope = min(t / .004, (duration - t) / .018, 1) * math.exp(-t * decay)
    return envelope * (tone(frequency, t) + .22 * tone(2 * frequency, t))


def hit(t, noise):
    impact = tone(170 - 310 * t, t) * math.exp(-62 * t)
    ring = (tone(1390, t) + .5 * tone(2170, t)) * math.exp(-38 * t)
    scrape = (noise.random() * 2 - 1) * math.exp(-100 * t)
    return .43 * impact + .12 * ring + .26 * scrape


def victory(t, _noise):
    return .27 * sum(
        note(t - offset, frequency, duration, 13)
        for offset, frequency, duration in ((0, 523.25, .10), (.075, 659.25, .10), (.15, 783.99, .21))
    )


def purchase(t, _noise):
    return .23 * note(t, 1320, .14, 22) + .31 * note(t - .045, 1976, .155, 20)


def main():
    for name, duration_ms, sample in (("hit", 120, hit), ("victory", 360, victory), ("purchase", 200, purchase)):
        noise = random.Random(5)
        frames = RATE * duration_ms // 1000
        duration = frames / RATE
        pcm = HERE / (name + ".s16le")
        with pcm.open("wb") as file:
            for frame in range(frames):
                t = frame / RATE
                fade = min(t / .002, (duration - t) / .008, 1)
                file.write(struct.pack("<h", round(32767 * fade * sample(t, noise))))
        subprocess.run([
            "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-y",
            "-f", "s16le", "-ar", str(RATE), "-ac", "1", "-i", str(pcm),
            "-c:a", "libopus", "-b:a", "24k", "-map_metadata", "-1",
            "-fflags", "+bitexact", "-flags:a", "+bitexact", str(HERE / (name + ".ogg")),
        ], check=True)


if __name__ == "__main__":
    main()
