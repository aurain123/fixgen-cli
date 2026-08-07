# fixgen-cli

Deterministic fixture generator. It reads a JSON schema description, seeds a stdlib math/rand source, and writes one JSON record per line to stdout. The same schema, count and seed always produce the same output.

Schemas can be local paths or http(s) URLs. Remote fetches time out after ten seconds and fail on any non-200 status.

```
go run . schema.json --count 20 --seed 9
```

Build with `go build -o fixgen .` and run the tests with `go test ./...`.
