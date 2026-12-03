This directory is populated by `make web` (pnpm build + csp-hashes.mjs),
which copies web/out/* here so internal/app can go:embed it. This placeholder
file only exists so `go build`/`go vet` succeed before the web app has been
built once.
