# diskguard-cli

Disk Usage Guard checks a mount and fails when used space is above a limit.
It is a small Go CLI for scripts that need a quick disk-space gate.

## Quick start

Run it against a mount path. The default limit is 85 percent.

```sh
go run . /var --max 85
```

A healthy mount prints a single line and exits with code 0.

```text
ok /var 42.3% used (max 85.0%)
```

A mount over the limit prints a guard line and exits with code 1.

```text
guard /var 91.2% used exceeds max 85.0%
```

To build a local binary:

```sh
go build -o diskguard .
./diskguard /var --max 85
```

Or install from the module path:

```sh
go install github.com/sgcev/diskguard-cli@latest
```

## What it does

The command reads filesystem statistics for one path and compares the used
percentage with the configured maximum.

- The path is required and must be one argument.
- `--max` is a percentage between 0 and 100.
- The default maximum is 85.
- The check fails when used space is greater than the maximum.
- Equal to the maximum still passes.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Usage is at or below the limit. |
| 1 | Usage is above the limit. |
| 2 | Bad arguments or filesystem error. |

## How the check works

`Measure` calls `syscall.Statfs` for the path. It reads total blocks and free
blocks, then turns them into bytes. `PercentUsed` does the percentage math.
`CheckUsage` returns a typed `ThresholdError` when the limit is crossed.

The functions are separate so the math and argument parsing can be tested
without touching a real filesystem.

## Options

```text
diskguard <path> [--max percent]
```

`--max=90` and `-max 90` are also accepted. The parser is small and does not
allow more than one path.

## Project layout

- `main.go` wires the CLI output and exit codes.
- `diskguard.go` holds parsing, measuring, and threshold logic.
- `diskguard_test.go` contains table tests for parsing and percentage checks.
- `go.mod` declares the module with no external dependencies.

## Tests

Run the standard library tests with:

```sh
go test ./...
```

The tests cover normal limits, bad limits, missing paths, and the edge case
where used space is equal to the maximum. They also check zero total size and
used space larger than total size.

## Notes and limits

This is a single-mount check, not a background monitor. It does not send
webhook payloads or store history; it only returns an exit code for the caller.
On filesystems where `Statfs` is not supported, the command exits with code 2.
