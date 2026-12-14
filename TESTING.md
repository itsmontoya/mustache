# Testing

Run the suite, static checks, and the same race-enabled coverage measurement used by CI:

```sh
go test ./...
go vet ./...
go test -count=1 -race -covermode=atomic -coverprofile=/tmp/mustache-coverage.out ./...
go tool cover -func=/tmp/mustache-coverage.out
```

Tests assert rendered output, supported value conversions, section behavior, syntax errors, partial-file failures, provider errors, callback compatibility, writer failures, short writes, encoder reuse, and concurrent rendering. Comparison benchmarks live in the separate [benchmarks](benchmarks/README.md) module. From that directory, run `go test -run '^$' -bench . -benchtime=1x ./...` for a correctness smoke check; see its documentation for repeated measurements and recorded baseline results.

Statement coverage is **98.9% (519 of 525 statements)**, up from about 51% after repairing the original test suite. The six uncovered statements are:

| Location | Remaining statements | Reason |
| --- | ---: | --- |
| Package-level `Render` | 1 | Existing no-op placeholder; completing its public behavior needs a separate change. Use `Parse` followed by `NewEncoder(w, tmpl).Encode(data)`. |
| `parser.parse` | 1 | No parser transition enters `stateRootEnd`. |
| `getSection` | 1 | The initial nil guard makes the later nil switch case unreachable. |
| `Renderer.processSection` | 1 | The conversion helpers only return the types already handled by the switch. |
| `Renderer.processInvertedSection` | 1 | The conversion helper only returns the types already handled by the switch. |
| `Template.renderData` | 1 | The conversion helper only returns the types already handled by the switch. |

No coverage exclusions or synthetic parser states are used to inflate the result. Reaching 100% requires addressing the placeholder and the unreachable code.
