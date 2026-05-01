# SmartPlayer

A cross-platform desktop music player written in Go with an intelligent shuffle engine
that learns from your listening behavior — plays, skips, likes, and recency — to serve
*better* random ordering than uniform shuffle.

> **Status:** Phase 0 scaffold. Playback engine and smart shuffle are in active development.

---

## Features (planned)

- **Smart Shuffle** — score-based weighted selection that adapts to what you actually listen to
- Local library scanning with automatic tag reading (MP3, FLAC, OGG, WAV, and more)
- Like / dislike / manual boost to influence shuffle weight
- Playlists, album view, search, lyrics display
- 10-band equalizer, ReplayGain, gapless playback, crossfade
- Runs natively on Linux, macOS, and Windows

## Supported formats

| Format | Decoder |
|--------|---------|
| MP3    | go-mp3 (pure Go) |
| FLAC   | go-flac (pure Go) |
| OGG Vorbis | oggvorbis (pure Go) |
| WAV    | stdlib |
| ALAC, APE, WMA, Opus | ffmpeg (optional, auto-detected) |

## Install

Pre-built binaries are available on the [Releases](https://github.com/aliab/smartplayer/releases) page.

## Build from source

Requirements: Go 1.22+, Node 20+ (for the UI), [Wails CLI](https://wails.io/docs/gettingstarted/installation)

```bash
git clone https://github.com/aliab/smartplayer
cd smartplayer
wails build
```

Or for development (hot reload):

```bash
wails dev
```

## Shuffle algorithm

The shuffle engine computes a weighted score per track based on play history, skip rate,
completion ratio, explicit likes/dislikes, recency cooldown, and novelty bonus.
See [`docs/shuffle-algorithm.md`](docs/shuffle-algorithm.md) for the full write-up.

## License

MIT — see [LICENSE](LICENSE).
