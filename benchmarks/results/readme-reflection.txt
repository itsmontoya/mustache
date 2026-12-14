goos: darwin
goarch: arm64
pkg: github.com/itsmontoya/mustache
cpu: Apple M3
BenchmarkEncoderReflection/Struct         	 1361450	       155.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 1518405	       156.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 1525725	       156.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 1535179	       157.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 1527259	       156.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 1379068	       173.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 1414651	       169.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 1399333	       168.6 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 1420292	       169.0 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 1418025	       171.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   28940	      8309 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   28869	      8330 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   29030	      8237 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   29038	      8279 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   29066	      8265 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   44870	      5324 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   44278	      5315 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   42937	      5357 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   45022	      5314 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   45076	      6318 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/RawMap                  	 1000000	       230.6 ns/op	      32 B/op	       2 allocs/op
BenchmarkEncoderReflection/RawMap                  	 1000000	       238.3 ns/op	      32 B/op	       2 allocs/op
BenchmarkEncoderReflection/RawMap                  	  990490	       240.2 ns/op	      32 B/op	       2 allocs/op
BenchmarkEncoderReflection/RawMap                  	 1000000	       237.5 ns/op	      32 B/op	       2 allocs/op
BenchmarkEncoderReflection/RawMap                  	 1000000	       235.6 ns/op	      32 B/op	       2 allocs/op
BenchmarkEncoderReflection/Provider                	 3087943	        74.06 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3247611	        73.42 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3241665	        73.14 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3277766	        72.88 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3224122	        72.57 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	  946201	       256.4 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	  956556	       261.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	  943968	       255.4 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	  951122	       253.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	  954511	       253.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflectionCold                     	  219805	      1098 ns/op	    2219 B/op	      30 allocs/op
BenchmarkEncoderReflectionCold                     	  212122	      1112 ns/op	    2219 B/op	      30 allocs/op
BenchmarkEncoderReflectionCold                     	  215834	      1115 ns/op	    2219 B/op	      30 allocs/op
BenchmarkEncoderReflectionCold                     	  216698	      1107 ns/op	    2219 B/op	      30 allocs/op
BenchmarkEncoderReflectionCold                     	  220440	      1104 ns/op	    2219 B/op	      30 allocs/op
PASS
ok  	github.com/itsmontoya/mustache	12.871s
