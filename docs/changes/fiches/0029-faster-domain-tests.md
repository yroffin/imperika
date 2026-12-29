# Change 0029: Faster domain tests

Goal: `make check-go` takes about half the time, with the same rules checked. Only the tests, the Makefile and AGENTS.md change.
Specs: none. No ADR. `VERSION` stays as it is.
Written on v0.26 (d486d6a). It depends on no other change and can go before 0026.

Acceptance criteria:

1. In `internal/domain`, these tests call `t.Parallel()` first: TestAYearOfCapsules, TestAYearOfVoyages, TestAnyTargetIsReachedWithCapsules, TestAnyTargetIsReachedWithCubes, TestNobodyWalksThroughAnybody, TestNothingIsLeftInside. Those which already do keep it. A long simulation added since does the same.
2. TestAYearOfWorks becomes four lives of 92 days, seeds 1 to 4, each a parallel subtest: a single life cannot be shared between cores, and it took 45 s of 101. All its checks stay; the steel asked of each life is 250 instead of 1000.
3. `make check-go` runs every package but `internal/domain`, then `internal/domain` alone. Tests of the other packages measure a time (TestALongDraftIsQuick, TestTheSandboxLivesAHundredDaysInLessThanFiveSeconds), and must not share the machine with the simulations. A failure of either run fails the target.
4. Both runs have `GOGC=800`, only for the tests, never for the server: the heap of these tests is so small that parallel ones spend their time collecting it.
5. The comments of works_test.go ("It is not run beside others...") and printer_test.go ("one after the other...") say what is now true.
6. No limit of time is raised, no test is skipped in `make check`.
7. AGENTS.md tells the agents when to run what, with the two texts below, copied as they are.

The two runs, in place of `go test ./...`:

```make
	GOGC=800 go test $$(go list ./... | grep -v '/internal/domain$$')
	GOGC=800 go test ./internal/domain
```

In AGENTS.md, at the end of "## While coding":

```markdown
- Tests, quick while coding, complete at the end:
  - after each edit, only those of the code touched: `go test -run 'TestName' ./internal/domain`;
  - after each step, the domain without its long simulations: `go test -skip 'AYear|AnyTarget' ./internal/domain`;
  - a rule changed that a long simulation checks: run that one, once, with `GOGC=800` and `-run`.
- A new long simulation has `AYear` or `AnyTarget` in its name, so that `-skip` leaves it out, and calls `t.Parallel()`.
- Never remove, lighten or skip a test in the code to save time.
```

In AGENTS.md, under "## After coding", in place of "Run `make check`. Do not hand work back until it passes.":

```markdown
- Run `make check` whole, once all is done. If it fails, fix, run the failed test alone, then `make check` again.
  Do not hand work back until it passes.
```

Measured on 4 cores, without the cache: 102 s before, 49 s after (13 s, then 36 s). The domain without its long simulations: about 10 s.

Out of scope: making a tick faster, the tests of the pages.
