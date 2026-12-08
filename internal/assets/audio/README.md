# LORD gameplay cues

The hit, victory and purchase cues are original synthesized sounds made for
this project. They contain no third-party recordings or samples and are
distributed under the GNU GPL with the rest of LORD (see NOTICE.md).

| Clip | Sound | Duration |
| --- | --- | ---: |
| hit | Low impact with a short metallic ring | 120 ms |
| victory | Three rising notes | 360 ms |
| purchase | Two bright register tones | 200 ms |

Run `python3 internal/assets/audio/generate.py` from the module root with
FFmpeg and its libopus encoder installed. The script writes mono 48 kHz
signed 16-bit little-endian PCM and encodes the same waveforms as Ogg Opus.
Both representations are embedded at build time.
