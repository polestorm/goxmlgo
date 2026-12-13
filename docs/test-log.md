# Test log

One section for each release: the release itself, every fuzzing campaign on its code and every run of the test
corpora. Entries are added, not corrected. The log starts with v0.6.0; what came before is in
[fuzzing.md](fuzzing.md) (every fuzzing run since the first commit, in Polish) and in the table of measurements in
[testing.md](testing.md) (in Polish).

Fuzzing time is counted in core-hours for each fuzzer: wall-clock time multiplied by the number of processes, when
each process has a core of its own. A change in the code of the library starts the count again.

## v0.6.0

Released 2026-12-12, signed tag `v0.6.0` (`git tag -v v0.6.0`; the commit is the one the tag names). Code change
since v0.5.0: the reader keeps the system and public identifiers of external entities and has the new method
`Reader.UnparsedEntityURI`.

### Fuzzing

| Fuzzer | Station | From–to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzReader` (`./xmlreader`) | owner's Mac (Apple M4, darwin/arm64), working tree of the release | 2026-12-12, before the release | 1 min | 2 | 0.03 | 2 673 973 | 5 (kept in the local cache only) | none |

That run was a check of the change, not a campaign. Total for v0.6.0: 0.03 core-hours, longest run 1 minute.
A full campaign for this version has not been run yet.

Campaign on the release commit `0d026e0`, recorded 2026-12-13. Station: Mac mini M5 Pro (darwin/arm64, 15 cores),
the four fuzzers at the same time, binaries built with coverage instrumentation, seeds including the W3C XML
Conformance suite.

| Fuzzer | Station | From–to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzReader` (`./xmlreader`) | M5 Pro | 2026-12-13 02:41–10:41 | 8 h | 3 | 24 | 1 778 667 946 | 931 | none |
| `FuzzTree` (`./xmltree`) | M5 Pro | 2026-12-13 02:41–10:41 | 8 h | 3 | 24 | 1 471 412 418 | 1 916 | none |
| `FuzzRoundTrip` (`./xmlwriter`) | M5 Pro | 2026-12-13 02:41–10:41 | 8 h | 3 | 24 | 1 997 177 426 | 865 | none |
| `FuzzWriter` (`./xmlwriter`) | M5 Pro | 2026-12-13 02:41–10:41 | 8 h | 3 | 24 | 2 129 418 022 | 1 282 | none |

Total for v0.6.0 after this campaign: 24 core-hours for each fuzzer (96 in all), longest run 8 hours of
wall-clock time, 7 376 675 812 executions, no failures. The new inputs were coverage inputs in the cache of the
campaign; none was a failure, so nothing was added to `testdata/fuzz`.

### Test corpora

| Date | Commit | Corpus | Result | Raw result |
|---|---|---|---|---|
| 2026-12-12 | working tree of the release | W3C XML Conformance, reader (`TestXMLConformance`) | 1 725 of 1 727 cases in scope, as in v0.5.0 | `go test ./xmlreader -run TestXMLConformance -v`; the two failures: [differences.md](differences.md) |
| 2026-12-12 | working tree of the release | W3C XML Conformance, read → write → read (`TestRoundTrip`) | 775 of 775 documents the reader accepts | `go test ./xmlwriter -run TestRoundTrip -v` |
| 2026-12-12 | working tree of the release | W3C XML Conformance, tree (`TestTreeRoundTrip`) | 775 of 775 | `go test ./xmltree -run TestTreeRoundTrip -v` |

## v0.5.0 (summary; details in fuzzing.md)

Released 2026-11-27, commit `45c5bc8`. Commit `2c8bb62` has the same Go code (`git diff v0.5.0 2c8bb62 -- '*.go'`
is empty) and is the one that was fuzzed.

| Fuzzer | Station | When | Wall clock | Processes | Core-hours | Executions | Failures |
|---|---|---|---|---|---|---|---|
| `FuzzReader` (`./xmlreader`) | Mac mini M5 Pro (darwin/arm64) | 2026-12-04 02:53 (time recorded in fuzzing.md) | 8 h | 3 | 24 | 1 862 320 714 | none |
| `FuzzTree` (`./xmltree`) | Mac mini M5 Pro (darwin/arm64) | 2026-12-04 02:53 (time recorded in fuzzing.md) | 8 h | 3 | 24 | 1 569 855 005 | none |
| `FuzzRoundTrip` (`./xmlwriter`) | Mac mini M5 Pro (darwin/arm64) | 2026-12-04 02:53 (time recorded in fuzzing.md) | 8 h | 3 | 24 | 2 168 148 563 | none |
| `FuzzWriter` (`./xmlwriter`) | Mac mini M5 Pro (darwin/arm64) | 2026-12-04 02:53 (time recorded in fuzzing.md) | 8 h | 3 | 24 | 2 273 944 977 | none |
