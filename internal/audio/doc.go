// Package audio provides the playback engine: format decoding, output device
// management, and transport controls (play/pause/stop/seek/volume).
//
// The primary interface is Player. Inject it via constructors; never import
// this package's concrete types from outside internal/.
package audio
