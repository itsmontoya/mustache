// Package mustache parses a subset of Mustache syntax and encodes data to writers.
//
// Parse creates reusable templates. NewEncoder binds a writer, and Encoder.Encode
// selects the template and data for each output.
// Data providers implement Aficionado; other values use cached reflection.
package mustache
