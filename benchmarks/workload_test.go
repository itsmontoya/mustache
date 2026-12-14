package benchmarks

type workload struct {
	name        string
	source      string
	data        interface{}
	want        string
	wantEscaped string
}
