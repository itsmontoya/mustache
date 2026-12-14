# Cached reflection: 2026-12-14

Library revisions: `4f943aa` before and `984591d` after. The existing comparison harness is unchanged. The root benchmark file from the after revision was copied into the baseline checkout to run the same `BenchmarkEncoder` fixtures; new reflection workloads have no baseline because these data types were previously rejected.

Measurements use an Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings, one Go CPU, and five 200 ms samples. Runs were sequential on the same host without race or coverage instrumentation. Tables show medians; no statistical significance or universal timing guarantee is claimed.

## Design

Each parsed template owns a concurrent cache shared by its encoders and child templates. Type descriptions cache kinds, provider checks, and exported struct field indexes. Map lookup keys are converted once per type and textual key, including unsuccessful conversions. Recursive types are described lazily as values are visited, so metadata construction does not recurse through a type graph. Cache entries retain types and lookup keys, never data instances.

`Aficionado` (now named `Marshaler`) takes priority over reflection at the root and when selected as a section/list element. Its scalar callback formatting path stays intact. Other values use reflected getters directly, without boxing struct fields into interfaces or materializing list adapters. Numeric formatting reuses output capacity. Pointer/interface chains are followed with cycle detection; ordinary recursive objects need only the finite paths requested by the template.

The implementation uses standard reflection APIs and no unsafe access. Map reflection has a measurable cost: `reflect.Value.MapIndex` allocates a value for each successful lookup. Existing map wrappers are still providers, so explicitly wrapping a hot `map[string]interface{}` as `InterfaceMap` retains the direct path. Raw maps now use reflection, including within a list supplied by a provider.

## Existing reusable-writer workloads

These fixtures reuse a parsed template and encoder writing to `io.Discard`; setup and output validation are outside timing. The List100 fixture supplies raw maps as its elements, so it now measures reflection for those items.

| Workload | Before ns/op | After ns/op | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Strings | 360.9 | 355.2 | 0 | 0 | 0 | 0 |
| StringMap | 73.8 | 74.4 | 32 | 32 | 2 | 2 |
| BytesMap | 63.5 | 63.3 | 24 | 24 | 1 | 1 |
| Numbers | 123.6 | 122.4 | 0 | 0 | 0 | 0 |
| List100 | 4883.0 | 14685.0 | 1816 | 1600 | 2 | 100 |
| PrimitiveList | 215.0 | 192.5 | 144 | 0 | 7 | 0 |

## New reflection and provider workloads

Warm workloads validate output before timing and reuse a template, encoder, and preconstructed data. They write to `io.Discard`, excluding ownership of an output string. Struct and struct-pointer rows render two fields; the list rows render one name per item. The cold row parses a new template and builds its first reflection metadata on every operation, including both costs.

| Workload | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Struct | 155.6 | 0 | 0 |
| StructPointer | 170.9 | 0 | 0 |
| TypedList100 | 8238.0 | 0 | 0 |
| ProviderList100 | 5358.0 | 0 | 0 |
| RawMap | 230.3 | 32 | 2 |
| Provider | 71.8 | 0 | 0 |
| Array | 251.0 | 0 | 0 |
| Cold parse + first render | 1102.0 | 2219 | 30 |

Warm zero-allocation results describe these fixtures, not all callers or kinds. Buffer growth, pool misses, caller-side boxing, complex-number formatting, and reflected map lookups can allocate. Every parsed template also creates a cache container, including provider-only templates. The cold workload measures first-use metadata costs; this cache is scoped to the template, so it can be collected with the template rather than growing for the lifetime of the process.

## Existing owned-string workloads

The comparison module uses raw maps, so its successful lookups now use reflection. These rows expose that regression rather than comparing them with provider-only fixtures. Output ownership adds its own allocation.

| Workload | Before ns/op | After ns/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: |
| Literal | 40.1 | 53.8 | 1 | 1 |
| Value | 65.8 | 156.9 | 1 | 2 |
| RepeatedValues | 395.9 | 1441.0 | 1 | 17 |
| Escaped | 146.4 | 238.9 | 1 | 2 |
| EscapeDense | 2411.0 | 2578.0 | 1 | 2 |
| Unescaped | 58.4 | 151.4 | 1 | 2 |
| Numbers | 144.0 | 420.1 | 1 | 4 |
| MissingValue | 53.0 | 112.5 | 1 | 1 |
| Section | 102.7 | 266.7 | 1 | 3 |
| Inverted | 75.5 | 175.7 | 1 | 2 |
| LargeTemplate | 2775.0 | 11519.0 | 1 | 129 |
| List10 | 618.1 | 1661.0 | 3 | 12 |
| List100 | 5005.0 | 15267.0 | 3 | 102 |
| NestedSections | 221.9 | 600.2 | 3 | 5 |

## Compatibility and validation

- Scalars and mixed scalar lists that were rejected are now supported. Structs, arbitrary typed arrays/slices/maps, named types, and pointer/interface chains are accepted as data contexts.
- Reflected empty maps/strings/collections skip normal sections, and numeric zero is truthy. Boolean true keeps the current context. Inverted empty/missing values keep the current context.
- Reflected lookups traverse dotted names while preferring exact matches. Providers retain literal-key lookup behavior. Go field names with digits/underscores and numeric map keys are accepted by the scanner.
- Partials have a dedicated syntax token, so false/empty contexts do not suppress inclusion or turn it into list iteration.
- Unsupported kinds are rejected when used; list items and field values are visited lazily. The deprecated callback API can therefore expose a rendered prefix before an invalid list element is reached. Encoder rendering errors still leave its writer untouched.

Root tests, vet, race-enabled coverage (99.7%, 570/572 statements), formatting, and standard-library-only dependency checks passed. The comparison module passed race tests, vet, and all-fixture benchmark smoke checks. These measurements do not cover file I/O, concurrent throughput, or cross-process cache persistence.

## Reproduction and raw samples

From the after checkout, prepare the baseline and copy the root benchmark harness:

```sh
git worktree add --detach /tmp/mustache-reflection-before 4f943aa
cp encoder_test.go /tmp/mustache-reflection-before/encoder_test.go
```

Run each command in both checkouts, saving separate result files and running sequentially:

```sh
# Checkout root:
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoder$' -benchmem -benchtime=200ms -count=5 -cpu=1 .

# Its benchmarks directory:
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$/.*/Local$' -benchmem -benchtime=200ms -count=5 -cpu=1 ./...
```

Run new-type measurements only in the after checkout:

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

Raw samples: reusable writer [before](results/reflection-root-before.txt) and [after](results/reflection-root-after.txt); [new reflection types](results/reflection-types.txt); owned strings [before](results/reflection-render-before.txt) and [after](results/reflection-render-after.txt).
