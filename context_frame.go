package mustache

import "github.com/itsmontoya/mustache/internal/data"

type contextFrame struct {
	a     Marshaler
	value data.Value
}
