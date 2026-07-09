# sysstat

A small Go CLI that reads system memory and CPU utilization directly from
the Linux pseudo-filesystem (`/proc/meminfo` and `/proc/stat`) and prints a
JSON snapshot to stdout. No third-party dependencies.

## Requirements

- Linux (relies on `/proc/meminfo` and `/proc/stat`)
- Go 1.22+

## Build

```sh
go build -o sysstat ./cmd/sysstat
```

## Run

```sh
./sysstat
```

Example output:

```json
{
  "timestamp": "2026-07-09T20:23:06Z",
  "hostname": "vm",
  "memory": {
    "total_kb": 4093928,
    "free_kb": 3461928,
    "available_kb": 3734492,
    "used_kb": 359436,
    "buffers_kb": 24884,
    "cached_kb": 434604,
    "swap_total_kb": 0,
    "swap_free_kb": 0,
    "swap_used_kb": 0,
    "used_percent": 8.78,
    "swap_used_percent": 0
  },
  "cpu": {
    "interval_ms": 150,
    "logical_cpus": 1,
    "used_percent": 0,
    "user_percent": 0,
    "system_percent": 0,
    "idle_percent": 100,
    "per_core": [
      { "name": "cpu0", "used_percent": 0 }
    ]
  }
}
```

### Flags

| Flag         | Default | Description                                                              |
|--------------|---------|----------------------------------------------------------------------------|
| `-interval`  | `200ms` | Sampling window used to measure CPU utilization (e.g. `200ms`, `1s`).     |
| `-pretty`    | `true`  | Pretty-print the JSON output. Set `-pretty=false` for compact single-line output. |

## Why CPU sampling takes an interval

`/proc/stat` only exposes cumulative jiffie counters since boot, not an
instantaneous utilization figure. To compute a percentage, the program
takes two snapshots separated by `-interval` and derives utilization from
the delta between them. A longer interval gives a more stable reading at
the cost of the program taking that much longer to run.

## Project layout

```
cmd/sysstat/          CLI entrypoint; assembles and prints the JSON report
internal/meminfo/     Parses /proc/meminfo into memory statistics
internal/cpuinfo/     Parses /proc/stat and computes CPU utilization
```

## Test

```sh
go test ./...
```
