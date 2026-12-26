# Consumer-API amendment: the editor checks the whole file after each edit

**Status:** accepted, 2026-12-26, by perigrin directly. Asked "May the editor move to the chart as planned, even though each edit takes 3.6 to 6 times as long as with RD?", perigrin: "Yes. It's easier to maintain and extend than RD". The question, the plan as put and the answer are in `docs/assessments/chart-precedence-v2/rulings.md`.

**Amends:** `2026-12-13-chart-consumer-api-design.md`, §5.3: the sentences quoted in §1. Nothing else changes.

## 1. What the design says now

- Row A: "The editor's incremental analysis keeps its shape: the damaged subs are found by diffing the previous parse against the new one, before inference, as they are today; `Reanalyze` walks the damaged subs on the new forest and reuses the previous analysis for the rest."
- Between A and B, on a broken buffer: "the editor reports the chart's refusal as a syntax error and keeps the analysis from the last version that parsed."
- The same paragraph: "The repair tests that need recovery are skipped with the reason "error recovery, milestone B" and return in B."

## 2. What it becomes

- **No reuse in A.** The editor parses and analyses the whole file after each edit. Reusing the previous analysis for undamaged subs is postponed, and is no longer part of A.
- **The kept analysis moves with the text.** While a file does not parse, the editor shows the results of the last version that did, at the positions their text has now. An error on a line that has been changed since then disappears. Where an edit touched the text an answer is about, the editor gives no answer.
- **The tests of RD's own repair code are deleted** with that code, each listed in the pull request. The tests of what recovery gives a user are still skipped with the reason "error recovery, milestone B" and return in B.

## 3. What stays open

- A kept answer is as old as the version it comes from. A variable's type does not follow an edit elsewhere in the file until the file parses again.
- A file that does not parse when it is opened has the syntax error alone.
- For B: the client sends the whole text after each change, so where it typed is worked out by comparing the texts. Between identical words the comparison can name the wrong one: replaying 750 commits of perl5 and PerlOnJava as typed edits, 105 of about 1.41 million kept words were given the place of another copy of the same word. Range edits (`TextDocumentSync` 2) say exactly where, which is the reason to have them. The code that applied them goes with RD's repair, since no client could reach it; it is in git before the pull request that moves the editor.
