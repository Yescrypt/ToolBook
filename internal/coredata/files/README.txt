Populated by `make coredata` (copies data/tools and data/workflows here) so
internal/coredata can go:embed them. This placeholder lets `go build` work
before the copy has run.
