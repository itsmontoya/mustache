goos: darwin
goarch: arm64
pkg: github.com/itsmontoya/mustache
cpu: Apple M3
BenchmarkEncoderReflection/Struct         	 2201790	       109.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 2188190	       109.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 2186726	       109.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 2191863	       109.4 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Struct         	 2179802	       109.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 2092754	       114.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 2116119	       113.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 2085381	       115.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 2107630	       114.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/StructPointer  	 2101796	       113.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   57145	      4163 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   57345	      4166 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   57081	      4175 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   56385	      4173 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/TypedList100   	   57414	      4187 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   77894	      3073 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   78477	      3068 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   78081	      3067 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   77560	      3082 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/ProviderList100         	   77727	      3077 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/RawMap                  	 2736380	        91.83 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/RawMap                  	 2569848	        86.75 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/RawMap                  	 2759596	        86.98 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/RawMap                  	 2743063	        86.89 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/RawMap                  	 2722448	        87.27 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3491966	        68.56 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3505203	        68.27 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3520388	        67.89 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3544108	        68.32 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Provider                	 3511015	        68.07 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	 1373611	       176.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	 1360275	       174.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	 1366447	       172.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	 1390964	       174.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflection/Array                   	 1386732	       173.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoderReflectionCold                     	  229557	      1038 ns/op	    2315 B/op	      28 allocs/op
BenchmarkEncoderReflectionCold                     	  237000	      1048 ns/op	    2315 B/op	      28 allocs/op
BenchmarkEncoderReflectionCold                     	  237098	      1047 ns/op	    2315 B/op	      28 allocs/op
BenchmarkEncoderReflectionCold                     	  233130	      1039 ns/op	    2315 B/op	      28 allocs/op
BenchmarkEncoderReflectionCold                     	  234296	      1042 ns/op	    2315 B/op	      28 allocs/op
PASS
ok  	github.com/itsmontoya/mustache	13.458s
