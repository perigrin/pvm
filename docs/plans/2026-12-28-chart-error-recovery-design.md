# Error recovery: blank the broken statement and read again

**Status:** accepted, 2026-12-28, by perigrin directly. Asked "Shall I build error recovery by blanking the broken statement and reading the file again?", perigrin: "Blanking". The proposal as put and the answer are in `docs/assessments/chart-precedence-v2/rulings.md`.

**Builds:** milestone B of `2026-12-13-chart-consumer-api-design.md` (§5.3), whose mechanism `2026-12-06-chart-replaces-rd-design.md` left open. What this document says of a broken file replaces what those two and `2026-12-26-chart-editor-amendment.md` say of it.

## 1. What it is for

One syntax error stops `psc check` from checking anything else in the file, and leaves the editor with the part before it. Code in an editor is half-typed much of the time. With recovery, the rest of the file is still checked and shown.

Not goals: an answer inside the broken statement, a guess at what was meant, and a tree for text that perl would not read at all.

## 2. Approaches

| Approach | For | Against |
|---|---|---|
| **Blank the broken statement in memory and read the whole file again (chosen)** | No change to the grammar, the lexer or the loader. It works for whatever refused the file: a token, a quote with no end, a missing `}`. | Each repair costs one more read. Nothing is known inside the blanked text. |
| An error rule in the grammar | One read. More of the broken statement could be kept. | It changes the grammar tables. The lexer has often read the rest of the file wrongly by then: a quote or a `}` that is missing changes the tokens after it, which no grammar rule repairs. |

## 3. The evidence

A throwaway version was run on real files with one break at a random place: files of perl 5.42.0's library, the PerlOnJava unit tests, and perl5's `cpan` and `dist`.

| | A tidy broken line added | A line cut short, or one token deleted |
|---|---|---|
| broken files | 1226 | 973 |
| readable after recovery | 1208 | 943 |
| outline after the break: right / missing | 17603 / 230 | 11816 / 163 |
| hover after the break: same / missing / different | 33432 / 972 / 63 | 24231 / 1479 / 215 |
| new type errors that the unbroken file does not have | 2 | 3 |
| repairs needed: median / nine in ten / most | 1 / 1 / 10 | 1 / 2 / 10 |

- The rows from the third on count only the files that could be read after recovery. "Same" compares with the unbroken file, and does not say that its answer is right.
- With two breaks in a file, 736 of 757 were readable.
- Recovery took 2.3 times as long as one read (median), and up to about 4 times in nine of ten files.
- Of the 30 failures in the second column, many are character tables that hold data and no statements.

## 4. How it works

1. The file is read as today. If it is not refused, nothing else happens.
2. Where it is refused, the broken text is found from the tokens before the refusal and the brackets open there:
   - **a statement:** from its first token to the next line that is indented no deeper, or, if that does not get the file past the refusal, to the `;` or the `}` that ends it;
   - **a block with no `}`,** which shows where the code ends: the first line that is indented no deeper than the line of its `{` and does not close it is where the `}` goes;
   - **a `}` too many:** that one byte.
3. The text is blanked with spaces, line ends kept, so that every byte after it stays where it is. A `}` is written over a space or a line end. The user's file is never written.
4. The file is read again, and from step 2 if it is refused again. It stops after 12 repairs, when a repair changes nothing, or when the time in §6 is up.
5. If it stops without a readable file, everything is as it is today: `psc check` reports the first error alone, and the editor shows the part before it.

## 5. What is reported

These are the orchestrator's calls, put to perigrin with the proposal except where marked.

- **The first syntax error is an error,** with the words and the place it has today. A later one is a note, because perl 5.38.2, 5.42.0 and 5.44.0 stop at the first, and a later one may come of the repair.
- **`psc check` checks the rest.** "Nothing else in the file was checked" is said only where recovery failed. Otherwise the message says which lines were not checked.
- **What the blanked text names is not trusted.** A type error or a missing name is not reported if it involves a variable, a sub or a package that the blanked text names, as that text may assign or declare it. A blanked `use` counts as an import that was not read. The editor withholds a hover by the same rule, and a definition only where the blanked text may declare the name.
- **In the editor, the results of the recovered file replace the kept ones.** Inside the blanked text the answers of the last version that could be read stay, moved with the text as now. (The orchestrator's call, not put.)
- **What the editor shows does not come and go with each statement typed.** The first syntax error is published before any repair is tried, with what the last version still says; the results of the recovered file follow. An error of the last readable version stays where the blanked text keeps psc from telling whether it is still true, as long as nothing but the blanked text has changed since that version. After a change elsewhere, which may have settled it, it stays only if the recovered file reports it too, before anything is withheld: a missing error is better than a false one. The note on an import, whose list of names would change with every word typed, stays as it was in the last readable version, once, while that import is still not read. It loses only the number of a line that has moved. The message then says that some results are from the last version psc could read.
- **The part before the error is shown alone** only where recovery fails or runs out of time and no version was read further. It withholds by the same rule, so for all that the rest of the file names.
- The exit code of `psc check` does not change: a file with a syntax error fails.

## 6. The time it may take

A text that is read wrongly can be very slow: a list of words that lost its quote took over two minutes for 1.5 kB (issue a46cedca, 10 seconds since its loop was repaired). So recovery has a limit. It ends 10 seconds after `psc check` began on the file, or after 2 in the editor, before a repair or partway through the read of one (issue 6002a394). The first read of a file, before any repair, has no limit. Both numbers are the orchestrator's, not put.

In the editor a request, such as one for the outline, waits for the parse of the current text, however long that takes, because an outline is asked for once. Only where the text has a syntax error does it wait for the recovery too, half a second at most (the orchestrator's number). Then it is answered from the last version that was read, moved with the text, or, where there is none, from the part before the error. While someone types faster than the recovery ends, a request does not wait for one, and one that the next key overtakes is answered at that key: the editor asks again after it. One file is recovered at a time, beside the reads of other files, so that none of those waits for a recovery.

## 7. Built when

- The programs of the four tests skipped with "error recovery, milestone B" give what a user needs from them: one error for one break, and the type errors elsewhere. The codes they name are those of the deleted parser, so the tests take psc's.
- A test breaks files of the unit tests at fixed random places, and holds the shares of §3 to a floor: 97% readable, 97% of the outline after the break.
- A file that can be read gives the same result as before, and takes no longer.

## 8. Left to the builder

The name and the place of the code (one package that both `psc check` and the editor use), how a repaired text is held, and the wording of the notes. Nothing a user sees names declaration files or Typed Perl.
