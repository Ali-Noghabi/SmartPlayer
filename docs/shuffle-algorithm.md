# Shuffle Algorithm

SmartPlayer replaces uniform shuffle with a **score-based weighted random** selection
that adapts to listening behavior over time.

## Per-track persistent stats (SQLite)

| Field | Type | Description |
|---|---|---|
| `play_count` | float | Incremented on any play (decays over time) |
| `full_play_count` | float | Incremented only when completion ≥ 90% |
| `skip_count` | float | Incremented when completion < 30% |
| `total_listened_seconds` | float | Cumulative listened time |
| `last_played_at` | timestamp | Last time the track started |
| `first_seen_at` | timestamp | When the track was added to the library |
| `liked` | bool | Explicit like |
| `disliked` | bool | Explicit dislike |
| `user_score_offset` | int | Manual boost (+) or bury (−) |
| `ema_completion` | float | Exponential moving average of completion ratio |

## Event classification

When a track stops, a `PlayEvent` is written with `(song_id, started_at,
stopped_at, song_duration, reason)`.

```
c = listened_seconds / song_duration

c >= 0.90  →  full play:    play_count++, full_play_count++
0.30 ≤ c < 0.90  →  partial play:  play_count++ only
c < 0.30   →  skip:         skip_count++
```

`avg_early_skip_factor` is the rolling average of `(1 − c)` over skip events,
so songs skipped at 5 s score worse than songs skipped at 28% completion.

## Effective score formula

Computed at shuffle time, never stored.

```
base = 50

play_term  = 8 * log10(1 + full_play_count) + 4 * log10(1 + play_count)
skip_term  = 6 * log10(1 + skip_count) * avg_early_skip_factor
quality    = 30 * (ema_completion − 0.5)

like_term     = +25  if liked
dislike_term  = −40  if disliked
manual_term   = user_score_offset

days_since_play = (now − last_played_at).days   (∞ if never played)
age_days        = (now − first_seen_at).days

novelty = 15 * exp(−age_days / 14)         # 2-week glow for new tracks
revival = min(10, 0.3 * days_since_play)   # neglected tracks resurface (capped)

recent_index = position in last-50-played, or −1
cooldown = 0.05 + 0.95 * (recent_index / 50)   if recent_index ≥ 0
         = 1.0                                   otherwise

raw = base + play_term + quality + like_term + dislike_term
      + manual_term + novelty + revival − skip_term

effective_score = max(1, raw) * cooldown
```

### Constant rationale

| Constant | Value | Rationale |
|---|---|---|
| base | 50 | Neutral starting point; cold-start tracks land here + novelty |
| play log coefficient | 8 / 4 | Full plays weighted 2× partial; log gives diminishing returns |
| skip coefficient | 6 | Enough to meaningfully penalise skips; softened by early_skip_factor |
| quality multiplier | 30 | ±15 range on top of base for completion behaviour |
| like bonus | +25 | Significant but not overwhelming |
| dislike penalty | −40 | Pushes below 0 so hard-filter also kicks in |
| novelty halflife | 14 days | New tracks glow for ~2 weeks then fade |
| revival cap | 10 | Gentle nudge for neglected tracks, not a takeover |
| cooldown floor | 0.05 | Last-played track can still appear but at 5% weight |

## Weighted selection

1. Hard-filter: remove disliked tracks (unless "include disliked" is on) and
   tracks in the last `min(10, pool_size/4)` plays.
2. Compute `effective_score` for every candidate.
3. Build weights: `w_i = effective_score_i ^ k` where `k = 2.0` (default).
   - `k = 0` → uniform shuffle
   - `k = 1` → linear proportional
   - `k = 2` → sharper preference for high scorers
   - Exposed as a **Shuffle Bias** slider in settings.
4. Sample one track proportional to weights (weighted reservoir / prefix-sum draw).
5. Do **not** pre-generate the queue — recompute each pick so live feedback and
   recency stay current.

## Time decay (once per session start)

```
play_count      *= 0.995 ^ days_since_last_decay
skip_count      *= 0.995 ^ days_since_last_decay
full_play_count *= 0.995 ^ days_since_last_decay
```

Half-life ≈ 138 days (~4.5 months). Ancient listening behaviour fades but is
never erased — the EMA completion field is unaffected by decay.

## Tuning guide

- Increase `k` for more opinionated playlists (high-scored tracks dominate).
- Decrease novelty halflife if you find new tracks stay boosted too long.
- Increase the revival cap if you want a stronger "you haven't heard this in a
  while" effect.
- Adjust the `user_score_offset` per-track to manually override the algorithm.
