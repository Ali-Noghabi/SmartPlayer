// Package db owns the SQLite connection, schema migrations (via goose), and
// repository types for every domain object (tracks, events, playlists,
// settings). All SQL lives here; no other package issues raw queries.
package db
