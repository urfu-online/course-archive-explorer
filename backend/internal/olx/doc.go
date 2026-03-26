// Package olx parses Open edX OLX course exports and builds export metadata.
//
// Layout:
//   - models.go — domain types (Course, Component, …)
//   - parser.go — XML walk, verticals, video metadata index
//   - labels.go — human-readable names for videos/subtitles (export filenames)

package olx
