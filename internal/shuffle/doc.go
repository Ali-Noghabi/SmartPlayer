// Package shuffle implements the smart shuffle engine.
//
// Core concepts:
//   - SongStats: per-track persistent counters stored in SQLite.
//   - Scorer: computes effective_score from stats, recency, and novelty.
//   - Selector: weighted-random pick from a candidate pool using score^k weights.
//   - Recorder: writes playback events and updates stats + EMA completion.
//
// See docs/shuffle-algorithm.md for the full mathematical write-up.
package shuffle
