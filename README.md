# trsum

`trsum` reads newline-delimited JSON request traces and reports latency
percentiles for each group. The default group is the request route.

## Quick start

```sh
git clone https://github.com/anyak4rzh/trsum
cd trsum
go build -o trsum .
./trsum traces.jsonl --group route
```

The input file may be omitted to read from standard input.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--group` | `route` | Grouping key: `route`, `method`, or `status`. |
| `--percentiles` | `50,90,99` | Comma-separated percentiles in the range 0..100. |
| `--format` | `table` | Output format: `table` or `json`. |
| `--min-samples` | `1` | Omit groups with fewer observations. |

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | Summary completed. |
| `1` | Input file or scanner error. |
| `2` | Invalid flags or configuration. |

No environment variables are read.

## Input

Each non-empty line is one JSON object. `duration_ms` is required;
`route`, `method`, and `status` are used when grouping.

```json
{"route":"/api/users","method":"GET","status":200,"duration_ms":40}
{"route":"/api/users","method":"GET","status":200,"duration_ms":80}
{"route":"/api/users","method":"GET","status":200,"duration_ms":120}
{"route":"/health","method":"GET","status":200,"duration_ms":5}
```

Malformed lines and negative durations are counted and skipped.

## Output

```text
GROUP       COUNT  P50    P90    P99    MEAN   MIN    MAX
/api/users  3      80.00  112.00 119.20 80.00  40.00  120.00
/health     1      5.00   5.00   5.00   5.00   5.00   5.00
```

Use `--format json` for a structured payload with `groups` and `scan`
fields. Percentile values are interpolated linearly between sorted
observations.

## Development

```sh
go test ./...
go vet ./...
```
