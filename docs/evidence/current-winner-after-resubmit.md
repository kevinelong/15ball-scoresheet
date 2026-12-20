# current-winner-after-resubmit — evidence

Date: 2026-12-20
Task: current-winner-after-resubmit
Branch: plan/current-winner-after-resubmit

## Decision

`server/OPEN-QUESTIONS.md` option 1: when `SubmitResult`
(`server/internal/api/scoring.go`) appends a new `match_results` version it first marks
every row of that match still carrying `superseded_by IS NULL` with the new row's id
(`UPDATE match_results SET superseded_by=? WHERE match_id=? AND superseded_by IS NULL`),
then inserts the new row. Result fields stay append-only; `ListMatches` resolves
`winnerEntrantId` from the single row with `superseded_by IS NULL`.

The decision is recorded as resolved in `server/OPEN-QUESTIONS.md` under
"Resolved 2026-12-20 — current winner after a reopen and re-submit (option 1)".

## Regression test

`TestCurrentResultVersionWinsAfterResubmit` in
`server/internal/api/matches_winner_test.go`: submit v1 (winner A) → reopen →
submit v2 (winner B); asserts `GET /tournaments/{id}/matches` reports B as
`winnerEntrantId`, `/matches/{id}/history` keeps both versions with winners
[A, B], v1 `supersededBy` equals v2's id and v2 `supersededBy` is empty.

`TestReviewFlagRepairPath` in `server/internal/api/bracket_review_test.go` was
updated: after replaying the flagged match and clearing the flag, the current
winner is the corrected winner (`cb.corrected`), not the stale one.

## Checks run after the last edit

```
$ python tools/gate-current-winner.py
ok  	github.com/kevinelong/15ball-scoresheet/server/internal/api	0.263s
ok  	github.com/kevinelong/15ball-scoresheet/server/internal/api	11.359s
ok  	... (all packages ok)
gate-current-winner: PASS

$ node --test *.test.js
25 passed, 0 failed.
ℹ tests 12 ... pass 12 fail 0
```

No version was bumped (repository states no version).
