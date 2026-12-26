# Consumer-API amendment: no figure for the readings `infer` picks

**Status:** accepted, 2026-12-26, by perigrin directly. Asked "May we drop the figure that counts type inference's wrong picks?", perigrin: "Drop it". The question and the answer are in `docs/assessments/chart-precedence-v2/rulings.md`.

**Amends:** `2026-12-13-chart-consumer-api-design.md`: row G1a of §3's table, and row A of §5.3, where it names G1a. Nothing else changes.

## 1. What the design says now

- Row G1a: "From milestone A, at every oracle site where the forest holds more than one reading, the reading `infer` keeps is graded against perl's, and the wrong picks are reported as their own figure, not gated."
- §5.3, row A, delivers "G1a's grading of `infer`'s picks".

Both rest on perigrin's earlier answer on "Type errors too": "Keep, report the misses".

## 2. What it becomes

- Row G1a is dropped. The ratchet gets no key for `infer`'s picks, and A does not wait for one.
- `infer` still picks readings as §5.2 says. Of "Keep, report the misses", "Keep" stands.

## 3. Why

Measured on 2026-12-26 over the 2,278 files with recorded oracle facts that the chart reads:

| | Count |
|---|---|
| Places with more than one reading | 2,046 |
| `infer` rules a reading out and settles on another | 659 |
| The readings agree, and `infer` takes one | 1,278 |
| `infer` leaves it open | 109 |
| Oracle sites | 8,603 |
| Sites where the reading `infer` keeps changes the grade | 0 |

The oracle records five kinds of fact: references taken, hashes read, regex matches, line reads and anonymous hashes. In these files the readings never differ in one of them. The figure would read 0 and could not move, whether `infer`'s picks are right or wrong.

## 4. What stays open

Whether the 659 picks are perl's is not measured. Recording more from perl, such as whether a word became a call or a file handle, would grade most of them. That is an issue for after the release.
