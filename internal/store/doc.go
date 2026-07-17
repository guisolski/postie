// Package store persists collections, environments and request history to disk
// as JSON. Writes are atomic (temp file + rename) so a crash mid-write never
// corrupts existing data.
package store
