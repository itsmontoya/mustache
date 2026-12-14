// Package mustache parses a subset of Mustache syntax and encodes data to writers.
//
// Parse creates reusable templates. NewEncoder binds a writer, and Encoder.Encode
// selects the template and data for each output.
package mustache
