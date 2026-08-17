# trsum

`trsum` summarises request traces into latency percentiles. It reads
newline-delimited JSON spans and prints one row per route (or method, or
status). Everything runs on the Go standard library, so the binary is
self-contained.

## Quick start

```sh
git clone https://github.com/hepcook/trsum && cd trsum
go build -o trsum .
./trsum traces.jsonl --group route
```

With no path argument the tool reads stdin:

```sh
cat traces.jsonl | ./trsum --group method --sort p99
```

## Input

One JSON object per line. `duration_ms` drives the math; `route`, `method`,
and `status` drive grouping and the failure count.

```json
{"trace_id":"a1","route":"/v1/orders","method":"GET","status":200,"duration_ms":12.5}
{"trace_id":"a2","route":"/v1/orders","method":"GET","status":500,"duration_ms":48}
{"trace_id":"a3","route":"/v1/users","method":"POST","status":201,"duration_ms":7.25}
```

## Output

```text
GROUP       COUNT  FAIL  P50   P90   P99   MAX   MEAN
/v1/orders  2      1     12.5  48.0  48.0  48.0  30.2
/v1/users   1      0     7.2   7.2   7.2   7.2   7.2
```

Percentiles use the nearest-rank method on ascending samples with no
interpolation, so every value reported is a sample that actually occurred.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--group` | `route` | Bucket key: `route`, `method`, or `status`. |
| `--sort` | `count` | Row order: `count`, `p99`, or `group`. |
| `--min-count` | `1` | Drop groups with fewer samples. |
| `--json` | `false` | Emit the summary array as JSON. |

Exit codes: `0` success, `1` usage or I/O failure, `2` malformed input line.

## Tests

```sh
go test ./...
```

The suite is table-driven: percentile ranks, group keys, summaries, and row
ordering each get a case table, and `run` is exercised through in-memory
readers so no fixture files are needed.
