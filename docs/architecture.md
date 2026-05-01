# Architecture

## Component diagram

```mermaid
graph TD
    UI["Frontend (Wails/Svelte)"]
    APP["app.go (Wails bridge)"]
    AUDIO["internal/audio\nPlayback engine"]
    LIB["internal/library\nScanner + Watcher"]
    SHUFFLE["internal/shuffle\nScorer + Selector"]
    DB["internal/db\nSQLite + Migrations"]
    CONFIG["internal/config\nSettings"]
    TAGS["internal/tags\nTag reader/writer"]
    META["internal/metadata\nMusicBrainz / Art"]
    EQ["internal/eq\nEqualizer DSP"]
    RG["internal/replaygain\nGain normalization"]
    PL["internal/playlist\nCRUD + Import/Export"]

    UI <-->|bindings| APP
    APP --> AUDIO
    APP --> LIB
    APP --> SHUFFLE
    APP --> PL
    APP --> CONFIG
    AUDIO --> EQ
    AUDIO --> RG
    LIB --> TAGS
    LIB --> DB
    SHUFFLE --> DB
    PL --> DB
    META --> DB
```

## Data flow: "user clicks Shuffle Next"

1. **UI** calls `app.ShuffleNext()` via the Wails binding.
2. **app.go** asks `shuffle.Selector` for the next track ID, passing the current
   pool (playlist, album, or full library) and the last-50-played list.
3. **Selector** loads `SongStats` from the DB for every candidate, computes
   `effective_score` via `Scorer`, builds the weight vector, and samples one
   track using weighted random.
4. **app.go** records the current track's play event via `shuffle.Recorder`
   (completion ratio, reason=`switched_track`), which updates SQLite stats
   and the EMA completion field.
5. **app.go** tells `audio.Player` to load and start the selected track.
6. **UI** receives the `TrackChanged` event and updates the now-playing bar.

## Key design rules

- No package-level mutable state. Every subsystem is injected via constructor.
- `internal/shuffle`, `internal/audio`, `internal/library`, `internal/playlist`
  each expose a named interface + at least one fake in-memory implementation
  for tests.
- `time.Now()` never called directly in business logic — a `Clock` interface
  is injected so decay and cooldown tests can control time.
- All SQL lives in `internal/db`. No raw queries outside that package.
