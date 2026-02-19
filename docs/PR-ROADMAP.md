# PR roadmap (commit batches)

These commits were created in order on `main`. Use them as PRs by creating branches from each commit and opening PRs into `main`, or keep as linear history.

| # | Branch suggestion | PR title | Commit |
|---|-------------------|----------|--------|
| 1 | `pr/bootstrap` | Bootstrap brainwaves-next structure and toolchain | 291ec95 |
| 2 | `pr/contracts` | Add v1 event contracts and compatibility checks | 86be77f |
| 3 | `pr/platform-libs` | Add shared platform libraries for bus, security and telemetry | c9a1876 |
| 4 | `pr/gateway-ingest` | Implement gateway and ingest raw event flow with persistence | a3378d3 |
| 5 | `pr/flutter-capture` | Scaffold Flutter capture app with Android bridge and sync queue | 293f106 |
| 6 | `pr/processor-inference` | Add processor and inference workers for event pipeline | 76d86b9 |
| 7 | `pr/ml-orchestrator` | Add ML orchestrator training and promotion API scaffold | 045c0e1 |
| 8 | `pr/infra-ci` | Add local platform infra, CI gates and operational docs | f2dd3be |

**Documentation repo:** `brainwaves-documentation` has one commit: *add brainwaves next go flutter implementation blueprint* (`docs/brainwaves-next-go-flutter-blueprint.md`).

**Push brainwaves-next:** After adding a remote (e.g. `git remote add origin git@github.com:arianthox/brainwaves-next.git`), run `git push -u origin main`.
