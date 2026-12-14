package benchmarks

import "io"

type standardTemplate interface {
	Execute(io.Writer, interface{}) error
}
