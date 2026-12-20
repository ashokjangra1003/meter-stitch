# Meter Stitch

Recover interval usage across rollovers of a cumulative power meter.

**Go 1.22+** · Standard library · Counter arithmetic

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a rollover. To try your own data, send one JSON object to standard input.

```json
{"modulus":1000,"readings":[995,999,4,12]}
```

The result is written to standard output.

```json
[4,5,8]
```

## How it works

Enter increasing or wrapping readings from a meter displaying 0 through modulus minus one. A decrease counts as one rollover. Replacing or resetting a meter can look like a rollover and should be flagged upstream.

Read [the implementation](intervals.go) and [the test cases](intervals_test.go) together. The tests also cover no consumption and an impossible reading. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add plausible maximum usage per interval to identify resets.
