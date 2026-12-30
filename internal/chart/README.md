<!-- ABOUTME: Orientation for internal/chart, pvm's parser for Perl: an Earley chart over perl's own grammar. -->
<!-- ABOUTME: Describes its packages and files, how they fit together, its tools and checks, the ratchet's output contract and its test data. -->

# internal/chart

An Earley chart parser for Perl. It recognizes a file over `perly.y`'s
grammar, ported onto `internal/lexer`'s tokens, judges perl's operator
precedence during recognition, builds a shared packed forest of every reading
left, and keeps a bareword's readings by the subs, imports and features in
scope where it stands. It is measured against the pinned perl's own verdicts and
parse facts. Nothing outside `internal/chart` reads its forest, lattice or
chart except through `cst/`, the consumer API.

## How the parts fit

`forest.Parse(tab, src, scope)` is the pipeline, in this order:

1. **Lex.** `lex.LexChoices` gives each reading a declaration could give a
   word, lexed when it is first asked for, and the fix-up
   (`forest/fixup.go`) decides every branch point under the scope given, so
   `Parse` reads one path, the decided one. An undeclared word reads as perl
   5.42.0 reads it, not as the plain lex does: the plain lex reads a term
   after any undeclared word, so `foo / 25;` would open a pattern, where perl
   divides (`('foo' / 25)`). The path's tokens are mapped, each by one lookup
   in the compiled token table, to a terminal-set id: every terminal of
   `perly.y` the token can be.
2. **Narrow.** `forest.Narrow` drops a token's library-operator readings
   (`PLUGIN_*`) wherever no library operator of its spelling is in scope.
3. **Recognize.** `recognize.New` builds the judged recognizer: an Earley
   recognizer over the generated LR(0) tables that refuses each completion and
   scan bison's precedence resolutions of `perly.y` forbid.
4. **Build.** `forest.Build` reads the shared packed forest from the finished
   chart's sets, Leo memos and inserted `;`s.
5. **Resolve.** `forest.Resolve` keeps, for each scope-decided word, the
   readings toke.c gives it under the subs, packages, imports and features in
   scope at its byte.
6. **Count.** `(*Forest).CountReadings` counts each statement's readings; a
   statement above 2^10 collapses.

A refused file gets a `Refusal` naming its reason (`lex-unmapped`, `grammar`,
`scope` or `precedence`) and byte, and no forest. `forest.ParseWith` is the
same on a recognizer the caller keeps. `forest.ParseWithOptions` is
`ParseWith` behind an option: `forest.Options{Linear: true}` lexes the plain
lex (`lex.Lex`) and decides no branch point; the zero value, what `Parse` and
`ParseWith` pass, decides. The scope comes from the caller: `load`
builds it from a file's `use` statements and `BEGIN` blocks, and the forest
never loads a module.

A caller can end a parse that has begun: the editor does when an edit replaces
the text, and recovery from a syntax error when its time is over. It gives a `func() error` to `cst.ParseFrom`, `load.ModuleCache`'s
`LoadUntil` and `FactsUntil`, or `load.Result`'s `Resolved` and `Retry`, or sets
`infer.NodeProjectIndex.Stop`, which gives it to all of them. Below those it is
a `*lex.Stop`, in `recognize.Options` or passed on, which every loop that can
be long takes a step of. Every 256 steps it asks the function, and an error
ends the parse with that error. What outlives the parse, a `ModuleCache` or a
`Recognizer`, holds nothing half made, so a step is never taken while one is
being written. A new loop over tokens, items or nodes takes steps too.

The grammar's tables are generated from `grammar/perly.go` and `CORE.tpm`
(`make chart-tables`), committed as text and embedded at build, so start-up
loads data and derives nothing from the grammar. `recognize.Embedded` is the
entry point that loads them.

## Packages

### The root package: `internal/chart`

Test-support code shared by the ratchet and the tests, and most of the
grammar's port tests:

- `bench.go`: the bodies of `BenchmarkLex`, `BenchmarkRecognize` and
  `BenchmarkExpected`, outside a test file, so the ratchet times the same code.
- `branching.go`: the branch-point count (below), shared by `offline/census/`
  and its tests.
- `labels.go`: reads the committed perl labels (`testdata/labels/`) and checks
  them against a corpus file list.
- `oraclefacts.go`: reads and writes the committed oracle facts
  (`testdata/oracle/`), perl's per-file parse facts.
- `precedence.go`: the precedence referee, the chart's verdict and grouping
  against bison's on the committed sentences, and the sentences' coverage of
  bison's (rule, token) resolutions (`CountPrecedence`).
- `port_*_test.go`: one file per grammar family, holding the family's accepted
  and refused snippets (`testdata/port/`).
- The other tests hold the corpora, the lists and the records under
  `testdata/` to their rules.

### `grammar/`

The chart's grammar and its LR(0) tables.

- `perly.go`: `perly.y`'s rules as data, one rule per line in `perly.y` order,
  each citing the alternative it implements, `lhs: rhs # perly.y:N`, or
  `# perly.y:N, fitted: <why>` where the rule takes what `internal/lexer`
  emits in place of what toke.c does. Token classes are declared beside the
  rules by terminal name, with the neighbour flags a class may test. The
  operator classes, builtin classes and precedence levels are not kept here:
  they are derived from `CORE.tpm`. What is left is the grammar's keywords,
  the precedence tokens `CORE.tpm` does not declare (anchored by a named
  `CORE.tpm` operator) and `boundTerminals`, the terminals bound by name to a
  `CORE.tpm` operator or sub.
- `generate_core.go`, `versions.go`, `plugop.go`: the derived
  classes: operators and levels from `CORE.tpm`, builtins by shape, the
  version tokens after `package`, `use` and `no`, and a library operator's
  level to the `PLUGIN_*` terminal toke.c gives it.
- `input.go`, `lr0.go`, `first.go`, `expect.go`, `leo.go`: the generator's
  input types, the LR(0) automaton with nullable closure, FIRST and FOLLOW,
  each state's expected terminals and static Leo eligibility.
- `tokens.go`: compiles the token classes into a sparse table. A token's key
  (its kind, text, flags, prefix, and the classes of the two tokens before it
  and the one after) yields a terminal-set id in constant time, without
  allocating and without a regexp.
- `refuse.go`: the generator's refusals; an inconsistent grammar gets an error
  and no tables.
- `ledger.go`: the port ledger, which marks each `perly.y` alternative ported,
  fitted, excluded (for a reason from a closed list) or refused by precedence.
- `levels.go`: compares the grammar's precedence levels with the level table of
  `docs/specs/perl-parser/04-expressions.md` and
  `parse.LevelsAccountedFor()`.
- `derivation.go`, `embed.go`, `tables.go`: the committed derivation, the
  embedded tables and the text tables, with drift checks against a fresh
  build. `RuleKeys` names each table rule by its text and its `perly.y`
  line, so two rules of one text have two names.

### `grammar/cmd/gen/`

The generator's entry point, run by `make chart-tables` from the repository
root. It reads `CORE.tpm` with the committed derivation and writes the tables,
the derivation and their embedded form into `grammar/testdata/tables/`, and
the operators `CORE.tpm` spells as words into `internal/lexer/coreops.go`:
the lexer cannot read `CORE.tpm` itself, since it is what `tpm` reads it with. A
`CORE.tpm` it cannot read, or one whose derivation has not reached a fixed
point, writes nothing and exits 1.

### `lex/`

The chart's token layer over `internal/lexer`.

`internal/lexer` has an opt-in branching mode, `lexer.Cursor`. With the
mode off, `Tokenize`, `TokenizeTyped`, `TokenizeBarewords`, `Checkpoints` and
`Resume` from a checkpoint give the tokens they
gave before the mode existed, which `TestLexerModeOffTokensUnchanged` holds
against a golden over T1, perl.git `t/` and chalk. At a branch point (`Branch points`, below) the mode emits each
segmentation a declaration could give the word (`Cursor.Branch`) and follows
each beside the default reading until they rejoin: at one byte, with equal
states and the same four significant tokens behind the cursor
(`Cursor.Rejoins`), since a state does not carry those. Two scanners read
further back (`endsTerm` through a run of `x` words, and `containerTypeSigil`
in typed mode), so where the readings' tokens differ a rejoin counts only once
both, lexed on to the end of input, give the same tokens, as the census checks
its own; `TestBranchModeCensusCounts` holds the mode to the census's point and
unrejoined counts. A branch that has not
rejoined within `lexer.BranchBound` significant tokens of its word, or by the
end of input, is closed there and reported unrejoined; the fix-up decides it by
the same rule as any point, and nothing is marked. A point inside a branch is
followed by the same rule, within its own bound. The mode emits and decides
nothing: it takes no declarations, and which reading stands is the fix-up's
(`forest/fixup.go`). Incremental reparse does not checkpoint a branching lex.

`Cursor.Words` is the form `forest.Parse` reads (`lex.Choices`). A node is a
word that could be a branch point (`Cursor.Candidate`) in the lexer state it
is met in, and each of its readings has the tokens from the word up to the
next node. A node's reading is lexed when it is first asked for, and kept,
and paths that meet a word in one state (`sameKey`, below) are one node from
there on. One walk to the end of input asks for few of the readings a file
could have, so it lexes in proportion to the source where the whole lattice
below multiplies: in nested blocks of an undeclared word
(`TestNestedUndeclaredBlocksStayLinear`), and where the pattern reading of a
`/` runs over a `sub`, `package` or `use constant`, or a line chains heredocs
(`TestImportedConstantsStayLinear`).

"Kept" is per node and reading, not per byte: a path that reaches the same
text in another state lexes it again. The fix-up walks on to the end of
input after each decision that changes its path, so what it lexes in all
grows with those decisions times the source, at most one walk for each path
it parses (the same two tests), as its re-parse does, and on flat code the
re-parse takes most of the time.

What it holds does not grow with the decisions. Once a path is walked under
one, the nodes and readings beside it are let go (`Words.Keep`), and
`TestAbandonedPathsAreFreed` holds what is left to twice what one walk down
the decided path holds. A path that comes back to text let go lexes it again,
and no more than that (`TestWordsKeepLexesNoMoreThanItMust`).
A node's number stays its own: one that was let go panics if it is used.

Known limits, timed on the whole of `forest.Parse` unless said otherwise:

- a word used again starts as it was last decided (`forest/`,
  below), so what costs is the number of different words to decide, and of
  uses that go against the last. 320 lines of `$r = $r * c1 / 180`, each
  with a constant of its own name, take 1.9 s; with one name for all, as in
  320 subs of `return $r * pi / 180`, 0.2 s. A word whose reading changes at
  every use, as between two packages, costs a path a use again;
- the size of the file still counts: a 100 KB file of 14-line subs, each
  dividing once by the same imported constant, takes 0.6 s, and one of 8-line
  subs 1.2 s, on two paths each;
- where a word's readings lex alike up to the `}` that closes its block, as
  in `node { name => 'n', child => ` or `new Foo { child => ` nested, telling
  that takes both readings to that `}` from every level, so one walk is a
  square of the depth. `new Foo` changes no path; the hash config changes one
  for each different word, so with one word for all levels it takes 0.04 s at
  40 levels, 0.15 s at 80 and 0.6 s at 160, and with a word of its own for
  each level it is a cube, 1.4 s at 80. The memory is one walk's, a square of
  the depth: about 600 MB resident at 160. It is not only hash configs:
  `foo { a => ` nested, `foo` imported with the prototype `&@`, does the same;
- `foo <<A, foo <<A, ...` chained on one line takes 0.4 s at 40 heredocs and
  3.1 s at 80, nearly all of it in the recognizer, not the lexer.

A reading nothing has asked for yet is still there to ask:
`TestWordsMatchForks` holds the path of random decisions, and the points on
it, to a cursor forked at each decided word, and to `OnDemand`'s lattice,
and `TestWordsMergeOnlyEqualStates` holds a source on which merging by the
lookup's hash alone, without `sameKey`, gives a path another's tokens.

`Cursor.OnDemand` lexes every reading up front, for the census, the tests
and `lex.Chart`, and its nodes multiply on the sources above. It
lexes the file into a lattice whose nodes are (byte, lexer
state): it steps the plain lex, and at each word on the plain path that could
be a branch point (`Cursor.Candidate`) it also steps the word as each reading,
on a clone of the state before it. While the plain path is the only one
alive, its tokens up to the next word that may be a candidate are one edge
and make no nodes between them, since no path can merge there
(`TestOnDemandRunIsOneEdge`). A node is kept per byte and key, and two
paths whose keys agree at one byte are one node from there on, so a reading
that rejoins the plain lex stops being lexed apart. The key is the byte, the
state (the declared-subs set included) and the window the scanners read
behind the cursor: the last four significant tokens and the trivia among and
after them, extended back over a run of `x` words and the token before it,
and in typed mode, where `containerTypeSigil` walks back over brackets
without limit, the whole history. Without the `x`-run
part, `foo /1/ x x x x x*%y` merges a reading that has not rejoined. Readings
are asked at a candidate word on any path, so a word inside another word's
reading has readings of its own, followed by the same rule within that
reading: perl 5.42.0 reads `foo / bar / 2; #/` as `('foo' / 'bar') / 2`,
which needs `bar` read as a value on `foo`'s operator reading
(`TestOnDemandForksInsideReadings`). A reading that never rejoins is lexed
on to the end of input. `Lattice.InReading` counts the words off the plain
path whose readings lex otherwise, which the census records per corpus.
`Lattice.Points` reads `Cursor.Branch`'s points back
off the lattice, at plain nodes only: each reading from a plain node, up to where it reaches a
plain node or `BranchBound` significant tokens, kept where it never rejoins
or lexes tokens of its own. `TestOnDemandAgreesWithForkRejoin` holds them to
`Cursor.Branch`'s over T1, perl.git `t/` and chalk and on the `x`-run case;
three points rejoin on demand later than fork-and-rejoin's bound reaches
(perl.git `op/lexsub.t` at bytes 9913 and 20164, `op/lvref.t` at 10532), and
the test names them. A clone shares the declared-subs sets until one of the
two writes them, so a set two forks still share compares as one map,
without walking it, and the key costs no copy; sets written apart compare
by content; a word is cloned for only where it can be a candidate. The
states are compared field by field, by type. A field the comparison missed
would merge paths that lex on differently, and nothing verifies a merge, so
`TestSameKeyListsEveryLexerField` changes each field of the lexer's state in
turn, those of the structs it holds included, and fails where the comparison
does not see the change, unless the field is listed there as left out with
the reason.

- `hook.go`: what the chart tells `internal/lexer` of signatures, class and state, the
  features it reads by: whether `sub f (...)` holds a signature or a
  prototype, and whether `class NAME` opens a package. The lexer asks at the
  end of each `use` or `no` statement (the `;` of the bracket depth it began
  at, whatever its arguments hold) and at each `}`
  (`lexer.State.WithFeatures`), and ends what it is told with the enclosing
  block, on every path of the lattice. The answer is the file's own statement
  as `Map` reads it, then the loader's hints for that byte. Recursive descent
  never sets the hook, so its tokens are as they were
  (`TestSignatureHookOffChangesNothing`). `Stream.Retold` is the byte of the
  first hint that changes either feature on a stream, or puts another sub in a
  word's place, from which the file must be lexed again.
- `lex.go`: `Lex`, `Map` (over tokens the caller already has) and `MapTyped`
  (over `.tpm` tokens). Every token gets a set; one no class admits gets set
  0, the empty set, and `Lex` also returns the byte of the first such token,
  or -1. `Map` tracks the features in force itself (`Stream.FeaturesAt`):
  `isa`, `signatures`, `try`, `defer`, `class`, `state`, `switch`,
  `current_sub`, `fc`, `evalbytes`, `keyword_any`, `keyword_all`,
  `indirect`, `bareword_filehandles`, `say`, `smartmatch` and
  `apostrophe_as_package_separator`, and the `utf8` pragma, each on or
  off. A file starts with perl 5.42.0's default bundle on (`indirect`,
  `bareword_filehandles`, `smartmatch`, `apostrophe_as_package_separator`).
  A `use` or `no` of `feature` or `experimental` with quoted names, `use
  VERSION` and `use utf8` or `no utf8` set what they name, to the end of the
  enclosing block. What a module's import or a `BEGIN` block turns on or off
  the lexer cannot read: the loader does, and its caller hands `Map` each such
  call as a `Hint`, the feature names and the byte the call applies from, to
  the end of the block that byte is in. So every feature is known when a token
  it gates is classed, and what the loader could not read is taken as absent,
  its gap at the `use`. A `Hint` also carries the packages a module makes as
  it loads (`Stashes`): perl drops the class name of a typed `my Foo $x`, and
  refuses one naming no package that exists, so from the end of the `use`
  `Map` drops such a name too. A list item that is no quoted name (`use feature @f`)
  ends the names `Map` reads, and is such a gap. With `isa` or
  `say` off, `Map` reads the word as a plain word alone, as toke.c does
  (on perl 5.42.0 `no feature "say"; say Foo(1);` deparses as
  `'Foo'->say(1)` and `say $x;` as `$x->say`). `Lex` drops a
  UTF-8 byte order mark at byte 0 before lexing, as perl 5.42.0's toke.c
  does, and nothing else follows from it: `use utf8` stays off. `Tokenize`
  is that drop over the production lexer's tokens, lexed with the chart's
  hook (`hook.go`). `Lex`, the loader's scan of a file or
  module, the ratchet's lex and tdt keys and `offline/tdt/align` lex through
  it; `CensusFile` drops the mark itself, since its cursor lexes too; and
  `tpm.Read` does not drop one, since a `.tpm` file is no source perl reads.
  Every token's offset is still into the source as given, so after a mark each sits three
  bytes on. A byte order mark anywhere else is lexed like any other byte,
  as it is in perl.

  `Decode` is the other mark perl recognises, UTF-16, which is applied
  before lexing (where, below), as perl 5.42.0's `swallow_bom` does (toke.c, observed
  on 5.42.0, whose script reader decodes the file to UTF-8 as it reads it):

  - `FF FE` opens UTF-16LE and `FE FF` UTF-16BE; the mark is dropped and the
    rest decoded. `FF FE` whose third and fourth bytes are each NUL or past
    the end of the first line (`FF FE` alone, `FF FE 00`, `FF FE 00 00`, but
    not `FF FE 0A`) is the UTF-32LE mark, which perl refuses ("Unsupported
    script encoding UTF-32LE"), as it does `00 00 FE FF`; the chart refuses
    both, `lex-unmapped` at byte 0. A file of `FE FF` alone is an empty program.
  - With no mark, a file whose first line (through the first `0A` byte) is at
    least four bytes and opens `xx 00 yy 00`, with `xx` not NUL, `EF`, `FE` or
    `FF` and `yy` not NUL, is UTF-16LE, and one opening `00 xx 00 yy`, with
    `xx` and `yy` not NUL, is UTF-16BE. Anything else is not decoded: an
    ASCII or UTF-8 source, with NUL bytes in a string or after `__END__`
    too, and a UTF-16 file whose first line is shorter than that, which perl
    then reads as the bytes it is.
  - A surrogate pair is one character; a lone surrogate, which perl dies on
    ("Malformed UTF-16 surrogate"), is refused `lex-unmapped` at its first
    byte; an odd final byte is dropped, as perl drops it. A U+FEFF opening
    the decoded text is refused at byte 2, as perl refuses it ("Unrecognized
    character \x{FEFF}"); it is no second UTF-8 mark.

  Every span stays an offset into the file as given: `Decode` returns the
  decoded UTF-8 and, for each of its bytes, the offset in the file of the
  UTF-16 character it came from, and each reader maps back through it. A
  decoded character's UTF-8 bytes all map to where its code units start, so a
  span covers whole code units. The decoded source is read as UTF-8 bytes.

  Source is decoded where it enters: `forest.Parse` and `forest.SubjectFacts`
  (the latter sees what the former sees), `load.Build`, `load.Load` and the
  module read, since perl decodes a `use`d module as it does the file. Every
  position a reader reports stays an offset into the file as given: a span, a
  refusal byte, a `load.Decl`, `Unread`, `Operator`, `Hint` or `Skipped`
  `Pos` and a `CompileError`'s, and the `forest.Scope` a caller passes
  `forest.Parse` is read the same way. `load.File.Stream` and `.Forest` are
  over the decoded text, whose offsets `load.File.Pos` maps back. A module
  that is malformed UTF-16 is refused with the loader's other refusals.
  `CensusFile`, the ratchet's lex and tdt keys and verdict stage, and
  `forest.StatementEnd` read the bytes as given: they measure a corpus, or
  find a statement's end for a caller that has the decoded text, and no
  analysis passes through them. The corpora hold two UTF-16 files of 7,962
  (Module-Metadata's `BOMTest/UTF16LE.pm` and `UTF16BE.pm`). A module the
  loader refuses as malformed UTF-16 names its byte in the file.

  A decoded source is lexed with `use utf8` on from byte 0 (`lex.LexDecoded`,
  over `lexer.TokenizeUTF8`), because perl marks the decoded line buffer as
  UTF-8 (toke.c's `add_utf16_textfilter`): `my $é` and `package Cœur;` name an
  identifier with no `use utf8`, as in Module-Metadata's two UTF-16 files, and
  `print length("é")` is 1. A source that is no UTF-16, a UTF-8 one with a
  mark included, is lexed as before, `use utf8` off: perl refuses `my $é` in
  it, and so does the chart, `lex-unmapped`. A `no utf8` does not turn the
  mode off in a decoded source, as in perl 5.42.0, whose line buffer is
  UTF-8 whatever the pragma says (`no utf8; my $é = 42; print $é;` in UTF-16
  prints 42), so `lexer.TokenizeUTF8` keeps it on through one; in a plain
  source `no utf8` turns it off as before.

  `use bytes` is the exception: it makes perl read a decoded source as bytes
  again, so `use bytes; my $é = 42;` dies on 5.42.0 ("Can't use global $\xc3
  in "my"") and the chart refuses it, `lex-unmapped`, unless `use utf8` is in
  force too. `lexer.TokenizeUTF8` tracks `bytes` and an explicit `use utf8`
  to the end of the enclosing block, as perl scopes them. `no bytes` turns
  the identifiers back on; `use bytes ()` and `use bytes qw()` call no
  `import`, so they change nothing, and neither do `use utf8 ()` and `no utf8
  ()`; `require bytes` and a bare `-bytes` are no pragma. A string such as
  `use bytes; print "é";` is no identifier and still parses.
  A plain source does not track `bytes`.

  **Known gap.** A pragma turned on by code at compile time, `BEGIN { require
  bytes; bytes->import }` or `use if 1, "bytes"`, is invisible to the lexer,
  which sees only `use bytes` and `no bytes` written as such.

  **Known gap.** perl decodes a file lazily, in 160-byte blocks as its lexer
  asks for lines (toke.c's `utf16_textfilter`), and never past the line
  holding `__END__`, so a lone surrogate after that line is no error to it;
  `Decode` decodes the whole file and refuses one anywhere. That refuses
  where perl accepts, and never reads a file differently.
- `stream.go`: the stream is the lexer's own token slice (`Stream.Raw`) with
  the chart's ids beside it. Trivia attaches to the next significant token
  (`Stream.Lead`, `Stream.Tail`), so `Stream.Text` gives back the source,
  less a leading byte order mark.
  Heredoc bodies attach to their opener, in a side table (`Stream.Body`).
  Every index a stream keeps (`Tokens`, `Stream.Features`, the trivia and
  the heredoc bodies) counts its own tokens, and `Map` gives a token its set
  from the classes two tokens back and one ahead in the same stream (the
  neighbour classes: `NotNext`, the token before a `{`, `afterUse`). So a
  branching lattice maps each branch's whole token sequence as a stream of
  its own, never one branch's tokens beside another's neighbours: at a
  branch point the word, the token before the fork, maps apart by the token
  after it, and only one reading's `<<` owns a heredoc body or reads a `use
  feature` as code (`TestLexMapNeighbourClassesPerBranch`). `BranchLattice`
  lays each reading's own mapped and narrowed stream beside the plain lex
  (`TestBranchLatticeHoldsEachReading`).
- `lattice.go`: the token lattice the recognizer reads, nodes at token
  boundaries joined by tokens. Up front it is linear. A branching lattice
  has more than one edge leaving a node, and its edges are read by node,
  never by their index.
- `branching.go`: `Chart`, the chart's lattice from the on-demand lex,
  behind `Options{Branching}`. With the option off it is `Lex`'s linear
  lattice. With it on, a pre-check first lexes the file plainly
  (`lexer.Cursor.PlainUnlessCandidate`) and stops at the first word a
  declaration could read otherwise; a file with none, G7's module among
  them, is plain mode: the plain lexer's tokens alone, never lexed on demand
  (`TestChartPlainModeNeverLexesOnDemand`), and the pre-check calls a file
  plain exactly where the on-demand lex would ask no reading
  (`TestPlainModeExactlyWithoutReadings`). A file with such a word is lexed
  on demand; where no reading lexes tokens of its own its lattice is the
  same linear one (`TestChartLatticeOptionOnNoPointsIsLinear`).
  Otherwise each path, the plain lex, or the route to a reading's node (the
  plain lex, then the readings and steps that first reach it) then that
  reading's own tokens on, is mapped by `Map` as a stream of its own
  (`Path`), and the chart's nodes are the paths' token boundaries keyed by
  the on-demand node after the token and the byte the token ends: two
  readings that end a token at different bytes never share the node after
  it. Every path ends on one final node. The lattice holds perl's
  segmentation at each census point (`TestChartLatticeHoldsPerlSegmentation`)
  and at a point inside a reading (`TestChartLatticeHoldsNestedReading`).
  `LexChoices` is for the fix-up (`forest/fixup.go`), and lexes a file with a
  candidate word as it is asked (`lexer.Words`), so a `Choices` is for one
  goroutine: `Choices.Path` is the one path that takes, at each
  node a decision names, that reading's edge where it lexes otherwise than
  the node's own step, and the node's own step everywhere else, mapped as a
  linear stream, with the points on it in byte order, nested ones included
  (`TestChoicesPathByDecisions`).

### `recognize/`

A YAEP-style Earley recognizer over the generated tables and a chart/lex
lattice.

- `recognize.go`, `sets.go`: items are an LR(0) state, the distance back to
  its origin and its context; Earley sets are interned, so equal content at
  two positions is one set. A complete item's rule completes only if the next
  token can follow its left-hand side.
- `judge.go`: the reduce side of the judged recognizer. `recognize.New`
  derives perly.y's precedence for tables whose rules are perly.y's and
  refuses a completion bison's resolutions forbid, recording each refusal per
  parent for the forest. `NewNoPrecedence` judges nothing; `NewJudged` takes
  an explicit precedence. Where edges with different sets leave one node, the
  lookahead a completion there is judged against is their union. No fork the
  census's branched constructs emit has a union under which an item
  completing at it gets two reduce verdicts (`TestLookaheadUnionAtForkSafe`,
  and over the T1 files' forks `TestLookaheadUnionAtCorpusForksSafe`); `foo
  Bar` alone never forks, its readings differing only in a mark `lex.Map`
  does not map:
  `foo {`'s union is set 1626's two terminals, which split only `indirob ::=
  scalar`, and nothing completes that rule after a word.
- `cache.go`: the transition cache, (set, token, lookahead) to the next set,
  valid while the origin sets it read match.
- `leo.go`, `leo_memo.go`, `leodisagree.go`: Leo memos complete a right
  recursion in one step; `Options.NoLeo` turns them off, and `LeoDisagree`
  compares the two.
- `slipper.go`: the `;` toke.c inserts before a `}` and at end of input,
  scanned zero-width beside a node's set, never in it. An inserted `;` is
  followed only by its `}`: where a `}` edge and another leave one node, the
  `;` is scanned for the `}` edge alone, and the other edge scans from the
  node's own set (`TestSlipperSemicolonOnBranchingLattice`).
- `expected.go`: `Expected(pos)`, the terminals a node's set expects next.
- `narrow.go`: ids for the narrowed terminal sets the committed tables lack,
  from `NarrowedBase` up.
- `finished.go`: read-only accessors the forest reads a finished chart
  through.
- `embed.go`: `Embedded`, which loads perly's tables and judgement, and
  `EncodeJudged`, which `make chart-tables` writes them with.

`make fuzz-chart-recognize` fuzzes it: recognition never panics, and
acceptance agrees with and without the transition cache and lookahead.

### `prectab/`

A grammar's precedence tables: bison's LR(0) states and LALR(1) lookaheads
built from the grammar's tables, and the state-free tables generated from
them. It imports only `grammar`, so the recognizer and the forest both read
it. `NewPrecedence` builds them; `Feasible` counts the conditions the judged
recognizer rests on, each 0 on `perly.y`; `PredictionContexts` is the context
a predicted item carries.

### `forest/`

The shared packed forest and everything after recognition.

- `forest.go`: `Parse`, `ParseWith`, `Build` and `ChartRefusal`. A node is a
  symbol or rule position over a span of lattice nodes; nothing is added to an
  Earley item. `(*Forest).Derivations` enumerates trees up to a limit.
  `Parse`'s forest carries each token's byte span in the source,
  `Forest.Spans`, one per lattice edge: a one-token leaf, from node k to
  k+1, spans `Spans[k]`, its first byte to the byte past its last, trivia
  and heredoc bodies outside it. Edge k runs from node k because the
  lattice is linear. A zero-width leaf, the slipper's inserted `;`, and an
  empty node have no entry in `Spans`; `cst/` gives their byte position.
  `Build` reads a branching lattice by node, as the recognizer's tests give
  it one: a token's leaf from node i to node j is an edge from i to j whose
  set admits it, and each branch's derivations hang from the nodes it shares
  with the others. `Parse` never gives it one: every branch point is decided
  first, so its lattice is the decided path's, linear.
  shortcut: `Build` refuses a lattice with a `;` inserted at a node more than
  one edge leaves, since that `;` is followed only by its `}`; keep the `;`'s
  completions apart if the lexer ever forks there.
- `prefix.go`: `Prefix`, a refused chart's forest up to the token it died at,
  from which the loader reads the statements before it.
- `resolve.go`: `Narrow`, `Resolve` and `LibraryOperators`. `Narrow` narrows
  each lattice edge by its own token, so two edges from one byte narrow
  apart. Resolve reads the decided path, one linear stream. A word whose token
  admits a call reading is scope's: resolve keeps the readings toke.c's
  `yyl_just_a_word` and `intuit_method` give it under the declarations in
  scope at its byte, then drops from the next token the readings toke.c's
  expectation there rules out. In a `use` or `no` statement with two readings,
  what stands after the module is its version or opens its import list; resolve
  keeps the one toke.c's `S_force_version` has, a version where the bytes are
  digits, `_` and `.`, after a `v` or not, up to a space, `;`, `{`, `}` or the
  end of the file (`TestResolveUseVersion`). Declared subs, packages, classes and features
  come from the file's own forest; imports and library operators from the
  caller's `Scope`, each from its position. A hint (`$^H`, `%^H`: features,
  `strict`, `warnings`), a lexical export (`use builtin`, the builtin bundle
  of `use v5.39` and later, `builtin::export_lexically`) and a library
  operator, which is a `%^H` hint, last to the end of the lexical scope
  enclosing their `use`: a block's `}`, including a sub body's, a `package
  NAME { }` block's and a control block's, or the end of the file, so a hint a
  loaded module's own `use` sets ends with that module's file. A `package
  NAME;` statement ends none of them. A `no` switches a hint off from its own
  position without ending that scope. A package export is a glob in its
  package, and no block ends it (on 5.42.0, `{ use List::Util qw(max); } max
  1,2` deparses to `&max`).
  A `Scope` the loader gives (`Scope.Loaded`) settles what the file's own
  tokens leave open, once per fact, so every site resting on one fact gets
  the same answer. The features are known already: `Parse` maps the file under
  the loader's hint calls (`Scope.Hints`), so a feature keyword keeps only its
  keyword's readings or only a plain word's, and a `sub` its signature's
  readings or only its prototype's. The lexer was told the same hints
  (`lex/hook.go`), so a sub's parentheses are already the token the feature
  gives them. A sub the loader
  records (an export, or any sub a loaded
  module defines, in any package, `Result.Defined`) is a sub in its package
  from the end of the `use` that brings it, so a word naming it there,
  unqualified or qualified, is a call (on 5.42.0, with `M` defining `sub
  Foo::Bar`, `Foo::Bar->new` deparses to `'Foo::Bar'->new` before `use M`
  and to `Foo::Bar()->new` after; with `T3` defining `main::foo`, `package
  Foo; use T3; package main; foo 1, 2;` compiles). A qualified name nothing
  records is no sub, and a prototype the loader could not read is the
  default, a list operator. A sub's name after `sub` is `PRIVATEREF` only
  after `my sub` or `state sub`, or where a `my` or `state` sub of that name
  or a lexical export of it is in scope, and otherwise `BAREWORD` (perl
  5.45.0's `-Dp` shifts `PRIVATEREF` for both names of `my sub foo; sub foo
  {1}` and for `use builtin "trim"; sub trim {1}`, and `BAREWORD` for `our
  sub foo; sub foo {1}`; only that pinned debugging perl has `-Dp`, and
  5.42.0 compiles each alike). A qualified name the loader has not recorded,
  read once every package is open, after the first load of a module from
  its `.tpm`, is a loader gap (`Forest.Gaps`, or `Refusal.Gaps` where the
  file is refused) at the file's statement that led to that load, once per
  name. `load.Result.Parse` parses under the loader's scope and adds each to
  the loader's `Unread`, so a consumer reads every loader gap there, the
  file refused or not. Under any other scope
  every qualified name keeps
  all its readings, and a sub's name both.
- `fixup.go`: the fix-up, which keeps one branch at each branch point.
  `Parse` lexes the file as it is asked (`lex.LexChoices`), decides its
  points in byte order and parses the one decided path as a linear stream,
  under the scope given. The loop starts from the plain path and takes each point on the
  current path in turn. At each it asks the caller for the scope in force at
  the word's byte, given the current path and its forest, builds a
  resolver over that path as `newResolver` does, and keeps the reading the
  rule below gives. Where the kept reading lexes otherwise than the path did,
  the path is taken again from the lattice and re-parsed, and the points on
  the new path, nested ones inside the kept reading included, are taken on
  from there: perl 5.42.0 reads `foo / bar / 2; #/` as `('foo' / 'bar') / 2`,
  `bar` decided inside `foo`'s operator reading. Where the caller's answer
  brings a hint that turns signatures, class or state on or off on the path, the file
  is lexed again with it: the decisions before the hint's byte are kept, by
  their word's byte, those after it are dropped, and the caller is asked again
  (`TestLexedAgainWhereAModuleSpeaks` in `load/` counts the lexes). Each decision that changes
  the path re-parses the whole file, so a file pays one parse more than the
  decisions that change its path, each as long as the file
  (`TestFixupDenseFileCost` times a dense one). A point's decision reads only
  what is in force at its byte, so a declaration later in the file, or in
  another package, decides nothing there, and a `my sub` stops at its
  block's `}`.
  A word not decided yet starts with the reading it was last decided to
  have, the word and the byte after it alike (`useAt`): the two things its
  rule asks for that need no parse. Its package is left out, since a sub
  imported into two mostly reads alike in both. That is only where the path
  starts. Each use is decided in its turn by the same rule, and one decided
  otherwise takes the path again as above, so a word used over and over
  costs one parse, not one a use (`TestRepeatedWordTakesOnePath`), and one
  whose reading changes part-way reads as it did
  (`TestRepeatedWordStillChecked`). A start that proves wrong where the
  word's own step was right loses a parse, and one that proves right saves
  one; a word that has lost two more than it saved starts with its own step
  for the rest of the file, so guessing costs at most two parses for each
  word in one run of the fix-up. The loader and the parse after it each run
  it, so the two together can cost more: up to five extra parses in the runs
  measured.
  Whatever is guessed, the path, its points and the decisions belong
  together, and all three, the forest and what the loader reads are what a
  run with no guess gives (`TestGuessChangesNothing`, over generated
  programs). That holds because a point is decided by the text before it
  alone, so nothing the loader answers there may turn on the path after it.
  `Decide` is the same loop for a caller that gives the scope
  point by point and parses the decided path itself: the loader, which
  answers each point in compile order (`load/`).
  The decision is resolve's own lookup (`resolver.lookup`) and the features
  in force (`resolver.features`) at the word, never a second port of
  `yyl_just_a_word`; a scope no loader gave is read as a loader's that
  brought nothing, so what it cannot know is taken as absent: a qualified name
  nothing declares is no sub, and an import whose prototype is not known has
  none. The rule, as
  `testdata/branching/constructs.txt` holds it against perl 5.42.0 and
  `chart.PerlReading` reads perl's report: a declared word by its prototype,
  the empty one an operator after it, one opening with `&` a block before
  `{`, any other a term (so `($)` reads `{` as a hash); an undeclared word in
  a handle slot (a filehandle-taking list operator's, or `sort`'s), before
  `(`, or in an indirect object's class slot, after an undeclared word no
  keyword names, that is not a filehandle and that is not itself an
  indirect object's class, a term (perl 5.42.0 reads `new Foo { a => 1 };`
  as `'Foo'->new({'a', 1})`, `foo bar baz / 2` as `'bar'->foo('baz' / 2)`,
  and `print STDERR foo { a => 1 };` as `print STDERR (foo {'a', 1})`; only
  the handles perl opens before the file, not ones the file opens, are
  known),
  before `{` a block under the `indirect` feature and an
  operator without it (where perl refuses), before a scalar, or a word no
  keyword names, a term under `indirect` (an indirect object), and an
  operator everywhere else. A construct `constructs.txt` disposes as the same
  segmentation under every declaration, a library's `:infix` word among
  them, is no branch point, so nothing is decided there. The file's own `sub
  NAME` and `use constant` decide in the lexer, which knows them from their
  position on, so no point arises at a name the lexer holds.
  Where the current path has no derivation, as before a later `no` turns off
  a feature, the packages and subs in force are read from what it holds before
  the token it dies at (`prefix.go`; `TestFixupNoForestReadsPackageInForce`).
- `precedence.go`: the precedence constraint. `Constrain` applies bison's
  resolutions to a built forest by state-free keys; `ConstrainReference` does
  the same by parser state. Neither runs in `Parse`: they are the tests'
  referees.
- `readings.go`: the readings count, read from the forest's statement
  nodes, never its tokens.
- `facts.go`: the chart as a `parseoracle` subject (`SubjectFacts`), read
  from the decided path `Parse` reads (below).
- `equality.go`: the forest-equality differential. `V1Forest` is the
  reference pipeline, a no-precedence chart pruned by `Constrain`;
  `ForestDiff` and `ForestSuperset` compare a candidate's forest with it by
  verdict and reachable nodes.
- `bench.go`: the body of `BenchmarkForest`, outside a test file.

### `cst/`

The consumer API: the only way a package outside `internal/chart` reads a
parse. `Parse(src, scope)` parses a source under a scope the caller gives,
usually the loader's, and is the `SPPF` over its forest or the chart's
refusal. `Node` is the interface every consumer reads; `SPPF` is a view over a
`Parse` forest's arrays that implements it, allocating nothing per read;
a `CST`, built from the reading kept at each SPPF node, implements it too,
with at most one reading per node, and outlives its forest. A
node gives its symbol and its readings' rules by their names in the committed
grammar, its byte span, an identity that survives an edit elsewhere in the
source, and its marks. Lattice nodes, Earley items, `Alt`s and rule-position
nodes stay behind it. `forest.Parse` decides every branch point, so the
forest is over one linear path and a node's span is read through its first
and last tokens' `Forest.Spans`.
`TestNoConsumerImportsChartInternals` holds every
package outside `internal/chart` off importing `forest/`, `recognize/` and
`lex/`; it checks import paths only, not what another chart package
re-exports.
`cst/README.md` is its orientation.

### `load/`

The chart's loader: a file's `use` statements resolved to the declarations
they import, each at the byte where it takes effect and in the package in
force there.

- `begin.go`: `Build`, then load, in compile order. `Build` builds the plain
  lex's forest, before any scope. Loading reads the file's `use` and `no`
  statements, `BEGIN` blocks and `class` declarations from the forest of
  its decided path and resolves each as it ends, as perl compiles. A fact
  applies from the end of the statement or `BEGIN` block that brings it in;
  a run-time `require` gives nothing. Each statement of compile-time code is
  evaluated, allow-listed (`quiet`) or an unknown write (below). The top-level
  file's forest is built un-narrowed and a module's narrowed to an empty
  scope; `Result.File` is the top-level file as the loader decided and read
  it.
- `scan.go`: finds the `use` and `no` statements on the decided path's
  tokens and the package in force at each, and reads an import list
  (literal names, quoted strings, `qw`, lists of them; anything else is
  computed). The package comes from the tokens, not the forest, because a
  gap after the byte a refused path dies at names its package too, and no
  forest holds that part.
- `exports.go`, `forest.go`: a module's facts (prototypes, exports, `@ISA`,
  glob assignments, every sub it defines in any package), read from its
  embedded `.tpm` or from its own chart forest, and one `use` applied to
  them.
- `builtins.go`: `use builtin`, its version bundles and `use VERSION` from
  5.39 importing `builtin::` functions lexically.
- `load.go`: `Load`, `LoadINC` and `ModuleFacts`. Modules load in `use`
  order, each at most once per call. What is not read is
  recorded unread with its reason, never guessed; refused modules and skipped
  `BEGIN` blocks are recorded too. Where the chart refuses the path decided
  so far (the top-level file's parse un-narrowed), the statements that end
  before the byte it dies at are read, as perl compiles each before it reads
  on; each later `use` and `no` the scanner finds, and not yet resolved, is a
  loader gap at its end and each later `BEGIN` block a skipped block, since
  nothing says what they would bring. A `class NAME :isa(BASE)` or a
  declaration with an attribute of the file's own is read or a gap the same
  way, once a token stands after it: perl reads what follows an attribute
  before it acts on it.
  A module whose decided path the chart refuses is not read.
- `modulecache.go`: `ModuleCache`, which keeps what loads read of modules for
  the loads after them. `ModuleCache.LoadINC` gives what `LoadINC` gives
  (`TestModuleCacheMatchesUncached`), and is safe for loads at the same time.
  `ModuleCache.ModuleFacts` does the same for `ModuleFacts`; its facts share
  what the cache holds, so a caller only reads them.
  What a module's source means depends on the `@INC`, the perl version and
  every module it loads, so a source that has not changed is not enough to
  take its reading from the cache. The key is the source (decoded, with
  whether it was UTF-16, and whether it is read as a `.tpm`). What is held is
  the parse of the path the fix-up decided, its forest as built, with each
  question the fix-up asked, the `use`s and `BEGIN` blocks resolved for it, the
  hints they added, the answer, and the subs the path declares, by which an import
  may take a sub's place. A load runs those statements again, in turn. Where each
  adds the hints and gives the answer it did, the path is the one held and
  nothing is parsed; from the first that does not, the fix-up is asked again,
  given the answers before it, and goes on.
  The forest resolved is kept with the scope it was resolved under, and the
  facts read from it with the module's name, the perl version and everything its own
  statements brought in or left unread. Another scope, or any of those
  different, has that part done again.
  Whether a source behind a `.tpm` with no `:hint` shows any hint is held too,
  where it shows none: `Test::More`'s takes a third of a second to read, for each
  file that uses it. The key is the module, the `@INC`, the working directory and the perl,
  with those of the sources the load asked before it. The answer is taken while
  every path looked at for it has what it had, which takes 2 ms. One that rests on a file test,
  a `chdir`, a module a `BEGIN` block put in `%INC` or a source asked before it
  that shows a hint is not held.
  A cache holds at most 160 MiB, drops the readings least recently used past
  that, and holds none larger than a quarter of it. A reading's size is an
  estimate, about a quarter to a third too low. Not cached are the file loaded
  itself and a module with a `BEGIN` block that reads more of a path the fix-up
  then left than the subs it declares.

  Measured in loads alone with one cache in one process (perl 5.42.0's `@INC`), on every
  `.pm` of chalk's `lib/` and then of perl 5.42.0's core library, when the limit was
  80 MiB:

  | | chalk, 224 files | core, 764 files |
  |---|---|---|
  | modules read from source | 3,869 | 7,123 |
  | parse taken from the cache | 95% | 95% |
  | facts taken from it too | 84% | 86% |
  | time without a cache | 17.7 s | 59.5 s |
  | time with it | 3.8 s | 12.1 s |
  | peak heap without a cache | 193 MB | 241 MB |
  | peak heap with it | 269 MB | 461 MB |

  The limit was chosen on 2026-12-26 from whole runs of `psc check` on one core, by
  their CPU time and peak memory:

  | limit | all of Chalk, two runs | perl 5.42.0's library, one run |
  |---|---|---|
  | 100 MiB | 43.9 s, 404 MB | 20.8 s, 775 MB |
  | 120 MiB | 39.2 s, 482 MB | 20.8 s, 809 MB |
  | 160 MiB | 35.3 s, 556 MB | 20.5 s, 938 MB |

  Below 160 MiB the cache drops modules that Chalk's next files need, and the time
  on Chalk is more than a tenth longer. The output is the same at each limit.

  Where the file writes a typed `my`, `our` or `state`, each module's
  `package` and `class` statements, and those of the modules it loads in
  turn, are packages from the end of the statement that loads it (a hint with
  pragma `stash`): on perl 5.42.0, `use N; my N::Sig $s;` compiles where
  `N.pm`, or a module it uses, holds `package N::Sig;`. So are the packages of
  the qualified names it writes (`$N::Sig::x`, `sub N::Sig::f`), since perl
  makes a package as it compiles one. What its XS makes is not seen, so a
  module that loads XS counts as not read here.
  Where a class could come from a module not found or not read, a typed `my`
  may name any one package from there on, with a gap. Any gap at a statement
  or block as a whole counts (a string `eval`, a call to a sub of the file's),
  since what is not read may load a module. Two gaps do not: a sub of the
  file's own assigned by path with prototypes that differ, and the `import` a
  module writes out itself, where its body calls nothing and writes no state a
  parse reads. A body that makes a package through a name held in a string
  counts as such an `import`, though perl then has the package: with Q.pm
  `package Q; sub import { my $r = \&{"Foo::x"}; } 1;`, `use Q; my Foo $z;`
  is refused and compiles on 5.42.0. `*{"Foo::x"}`, `@{"Foo::ISA"}` and a file
  handle named by a string are the same. A choice inside a module still opens the class: `use M; my
  N::Bar $s;`, which perl refuses, is accepted with a gap there. So does the end of a
  `use`, a `BEGIN` block's `require` (in an `eval` too, known missing or not),
  a `use base` or a `use parent` of that module; of a `require` in compile-time
  code that the loader does not follow (`use if` on an unknown condition,
  `require M if $x`); and of any of them for a file that was read and loads
  such a module in turn. It is an exception to
  "Build it as if Unread brings nothing" (perigrin: "this is a development tool
  / language server not a compiler front end"). A misspelled class name after it
  is not caught. Before it, and in a file whose modules were all read, perl's
  "No such class" still refuses it. Only a plain variable or a list of them
  may follow the class: `my N::Sig %$s` is perl's "Can't declare hash
  dereference". A module known by its `.tpm` alone counts
  as not read here, since a `.tpm` does not say which packages loading it makes.

The loader decides each branch point (below, "Branch points") as perl's
compile order reaches it (perigrin: "Incremental loader", then "Re-parse is
fine (Recommended)"). The file is lexed as it is asked (`forest.Decide`),
and before the loader resolves a statement that ends past the next point, it
answers the fix-up with the scope its resolved statements hold at the word's
byte: for the top-level file `Result.Scope`'s form, each fact from its
position; for a module what it has brought in so far. Where the decision
changes the token stream, the loader re-parses the decided path and reads
the statements that end after the point from the new parse; nothing is
reloaded, and what it has resolved is kept. A statement that
turns a feature on or off maps the path's tokens again under the hints so
far, and the loader re-parses it only where that changes a token's terminals,
which only a later `isa` or `say` can. Signatures and class change the tokens
themselves, so where a module's import or a `BEGIN` block turns either on or
off, the loader stops at that statement, and the file is lexed again from
byte 0 with the change known, parsed and decided on from there. A module that
turns on what is on already costs nothing more, and neither does a statement
`Map` reads itself, as `use feature "signatures"` or `use experimental
"class"`. Each other one costs a lex and a parse of the whole file. What
share that is depends on the file: of two of about 1,000 lines, one went from
97 to 116 ms and the other from 60 to 93 ms and 50 to 79 MB. The cost grows
with the number of such statements: 80 take 1.7 s where 80 that change nothing
take 0.1 s (`docs/plans/2026-12-23-chart-feature-hook-amendment.md`). An import the
loader cannot read, as Mojo::Base 9.55's and Modern::Perl 1.20250607's, is a
gap and turns nothing on. So is a computed list of the pragma's own, as
`use feature @{["signatures"]};`, so a signature after it that reads otherwise
as a prototype, as `($x, $y = "a)b")`, is refused where perl takes it. Where
the chart refuses a path,
the first parse and a module's narrowed one included, the statements that end
before the byte it dies at are still resolved, inside a block or sub still
open there too, and the path is mapped and read again under what they turn on
or off: on 5.42.0, `use M; class Foo; my Foo $x;` compiles where `M` turns
`class` on, and `use M; no M; isa(1);` where `M` turns `isa` on and off. Each
reading follows at least one more resolved statement, so the readings end, but
each reads the whole file: a file with many statements that each turn a
feature on or off, words between them reading otherwise, costs the square of
their number (200 blocks that each turn `isa` on and off, 11 KB, take seconds).
`forest.Prefix` gives those statements: it recognizes the tokens before that
byte as if the file ended there, leaving out the last ones where the file
cannot end after them (`for my $x`), and builds the forest of what stands open
at the last of them. So a `use`, a `sub`
or a pragma on a discarded branch does not apply, and a module named only
there is not loaded: on 5.42.0, `foo / 25; use M; 1 / 2;` with `foo`
undeclared compiles `use M` and fails `Can't locate M.pm`, while with `foo`
imported first the `use M` lies inside a pattern, and perl reports a syntax
error and loads nothing. A `use` or `BEGIN` block nested in another
statement before the point, a `BEGIN` block's own `use` included, has ended
before it, so it applies there. A module's points are decided the same way,
as its `use` compiles it. A fact the loader cannot read is taken as absent
at the point, and its gap sits at its source, where
`docs/plans/2026-12-14-chart-compile-time-state-amendment.md` places it: an
import whose prototype is not read reads as one with none, and a module
that may define subs no list shows defines none there. A point is never
marked and keeps one branch. Where the path decided so far has no forest,
the statements before the point are not read (above), and the point is
decided as the fix-up's known gap decides it.
- `hints.go`: the hint calls a module's `import` makes on its caller's
  compiling scope, tagged on the module and applied at each `use` as
  `Result.Hints`.

The loader tags each hint call a module's `import` makes on the compiling
scope, reading the module (its `.tpm` if one exists, else its chart parse)
and running nothing (§5.2a). perl 5.42.0 runs `use M LIST` as `BEGIN {
require M; M->import(LIST) }`, so a hint call there is in force from the end
of the `use`. Tagged: `feature`, `strict`, `warnings` and `utf8`, each through
`->import(...)`, `->unimport(...)` (off) and `->import::into($target, ...)`,
and on perl 5.42.0 `experimental->import(...)`. A `utf8` hint is reported and
not told to the lexer.

The loader reads an `import` only while every statement up to and around a hint
call is of a shape it knows. These are the shapes, and any other that may bear
on a hint call makes the call a gap:

- a hint call as a statement, or another module's `import` called so, with that
  module's tags. Its list is literal, or holds a `$] OP NUMBER ? A : B` the
  resolved perl's version decides. A bare word in it is a call unless `=>`
  follows it, and a string with a backslash is computed: both are gaps, there
  and where a `use` list is tested for a flag;
- `CLASS->import($_) for WORDS` and `$_->import for WORDS`;
- a statement under `if` or `unless` on one `$] OP NUMBER`, where the perl is
  known. A block under one is a gap;
- a call of a sub of the same file, a `return` in it ending it alone;
- `my ($class, @args) = @_;`, with any number of scalars, `my @args = @_;`,
  `shift;`, `my $class = shift;`, `my ($class, $caller) = (shift, caller);`,
  `my $x = shift->new(...);` and `unshift @args, WORDS;`;
- `return unless @args;` and `return unless my @args = @_;`, after which the
  use list holds an element;
- `while (my $flag = shift @args)` (or `shift`) with branches `if ($flag eq
  '-x')`: a call in one is tagged with the flag that selects it and applied only
  where the `use` list names it before an element perl holds false, once for
  each time it does. `push @args, $class` in the loop changes no flag. The
  test may be written `'-x' eq $flag`;
- `for my $flag (@args)` (or `@_`) with the same branches, which goes over every
  element, a false one too. `next;` in a branch ends that element's pass;
- `builtin::export_lexically(NAME => \&sub, ...);`: each sub is declared as a
  lexical export, with the prototype the file gives it. It is a name gap where
  the value is anything else;
- `goto &X::import;`.

An exit not every use takes (`return`, `die`, `croak`, `exit`, `next` and the
like under any other condition) makes each hint call after it a gap: under a
flag, for the uses that name the flag, and after a `next` or `last` with no
label only to the end of its loop. A `die` or `croak` within an expression,
`eval "..." or die $@`, is let pass, since perl refuses the file there.

A flag's test counts only while nothing changes the variable: after `$flag =~
s/^-//`, in a condition or an inner loop too, it is a gap. So are `CALL if
@args`, and `for (@args)`, whose `$_` an `s///` or a sub may change unnamed.

`goto &X::import` passes `X`'s `import` the `@_` it is reached with: the use's
own arguments, less what `shift` took, after the literal words an `unshift @_`
put before them.

A module with a `.tpm` whose `import` states no `:hint` has its hints read from
its own source, where it is installed (perigrin, 2026-12-23: "Read the source
(Recommended)"): those of its `import`, of its `unimport` at a `no`, and of its
top level where it is first loaded, each with its gaps. The `.tpm` still says what else the module exports and
defines, and what the source shows of that is not reported. A module not on
`@INC`, one the chart refuses, or one whose source shows no `import` of its own
is a gap at the `use`, as it was. perl's own `Exporter` sets none and is not
read: on 5.42.0 neither `Exporter.pm` nor `Exporter/Heavy.pm` touches `$^H` or
`%^H`. A file of that name in a directory perl searches before its default ones
is read as any module's.

Of two `sub import`s in a file the last is read, as perl keeps it. An `import`
that a literal glob assignment in the file may replace is a gap.

Code of another file that an `import` runs reaches the caller's scope too, and
is not followed. It is a hint gap where the code names it, itself or through
subs of its own file: a sub of another file named or called as `M::f`, `M->f`
or by its imported name, when that sub may make a hint call or its module is
not found, or refused with a word in it that a hint call needs, and `require M`,
when `M`'s top level may make one and has not run. A literal glob assignment
in the file, in a `BEGIN` block too, is one of its own subs here, and what it is
assigned is looked at as a sub's body is.

So is an `import` that another module exports to `M` or defines as `sub
M::import`, when it may make a hint call.

A sub returning a class name hides a class: where a sub or a glob of the name
comes before `Base->import`, that is a gap, and where something
unread comes before it, the class is read and a gap says so. A hint pragma's
own name is not doubted so for what is unread, since a gap there would be one
at every module that loads something the loader does not read.

Some ways remain silent. An `import` a module inherits is not read, and the
use has only the record that the module may define subs in its caller, except
behind a `.tpm`, where it is a gap (issue 01a2a4ee). An `import` another
module's code puts in `M` under a computed name leaves no record. A method called on an
object or a class the code does not name, a `require` of anything but a plain
word with a variable in the name or later in the statement (`require 'Top.pm' and
$x;` too; with none it is a gap), `do 'FILE'` and a string `eval` that holds only a `require` are not marked: a gap at
the first would be one at nearly every use of `Mojo::Base`. Nor is a call into
another file at a module's top level, which has the record that the module may
define a sub, nor `$^H` written under another name (`*^H`, `${"\cH"}`), nor an
array of the arguments emptied as `@{_}` or `@{a}`, nor a `next` or `last` that a
helper sub or a string `eval` runs out of the import's loop. A hint call in the
body of a heredoc or in a signature's default value is not marked, nor a class
that a `my sub` or `state sub` of its name hides. A lexical export is given the
prototype of the package's sub where a `my sub` of the name hides it or a glob
assignment replaces it, and of the sub in `M` where a `sub M::import` written in
another package means its own.
Taking a reference by a computed name (`\&$name`, `\&{...}`) calls nothing; a
later call of a reference is a gap where the file has a sub that may make a
hint call, a reference to an `import` or a string holding `::import`, and is
silent otherwise.
And one file is looked at, not what its subs call in a third.

A `warnings` tag carries the categories as the call names them, which
are what perl keeps in `${^WARNING_BITS}`. A call in only some readings of the
module's forest is a gap at the `use` and brings no hint. `Foo::Bar->import`
(and `Base->import`) is the class's where the file loads `Foo::Bar` with a `use` and no sub of that
name is known before the call, and `Foo::Bar::->import` always (both measured on
5.42.0, where a sub declared after the call changes nothing). Where a load or
`BEGIN` block before it is left unread and may declare names, the class is read
and a gap says so. `use M ()` calls no
`import` and a run-time `require` brings no hints. A `BEGIN { X->import }` in a file applies X's tags
to that file's own scope from the block's end, as a `BEGIN` block's
`feature->import` does; a module's `BEGIN` blocks set hints in its own scope
only, while its top level, read as its `import` is, reaches the scope that
first loads it, by a `use` or a `BEGIN { require M }`, and no later one (both
measured on 5.42.0). What the loader cannot decide (a call under a condition
the rules above do not decide, a computed list where a flag selects, a hint
pragma other than these four named in a `.tpm`, a call through a variable or
by `import_into`, an import called as a sub, a `goto` to a sub no name gives,
an `export_lexically` of a computed name or under a condition, a write to `$^H`, `%^H` or `${^WARNING_BITS}` (any use but `$^H & BITS`,
`= $^H;` and `if ($^H{KEY})`, or a string `eval` that names one), an import cycle perl never
returns from) is a loader gap at the `use`, recorded unread and taken as
absent, never tagged on (perigrin, 2026-12-24: "I can't tell so "off" is a
fine default"). It changes nothing, so a feature already on stays on.

The loader records every sub a module defines, in any package, as
`Result.Defined` (§5.2a), since perl reads a qualified name as a call once
such a sub exists: on 5.42.0, with `M` defining `sub Foo::Bar`,
`Foo::Bar->new` deparses to `'Foo::Bar'->new` before `use M` and to
`Foo::Bar()->new` after. A definition is a named sub, a forward declaration
(`sub Foo::Bar;`) included; a literal glob assignment of a sub at the module's
top level (`*name = sub {...}`, `*name = \&other`); and whatever the module's
own `use` statements, `BEGIN` blocks and top-level `require`s define or import
into its packages, so a module it loads gives its definitions too (on 5.42.0,
`M::nf()->new` after `use M` where `M` imports `nf` from `N`). A `.tpm` gives each sub its packages declare, and
an `.xs` each sub it implements. Each is
recorded by its qualified name with its prototype, from the end of the `use`
that first loads the module. What the loader read of a module is used again
only while everything that reading asked of other modules (whether each has
run, is being compiled or neither) has the answer it had; otherwise the module
is read again (`ask` in `load.go`), so one first read in an `eval` that may
die, or in a circle of modules, defines what it would if it had not been read.
One load reads modules again `maxAgain` times in all, as modules that each load
all the others in evals would be read without end. After that a module that
would be read again has a gap ("is not fully read"), and defines each sub that
its last reading or a module it loads for certain does, its prototype unknown
where two of them differ. It counts as one that may die. A sub of a module that
died while two others loaded each other may still be taken as defined there.
perl runs a module's body on its first load only,
and under `use M ()` as well, so its definitions are given once: `use M ()`
gives them and no export, and a later `use M qw(b)` gives `b` alone, since
`import` runs on every `use`. A glob assigned inside a sub is not defined
until the sub runs, so it is not recorded (on 5.42.0, `'Glob::three'->new`
where only an uncalled sub assigns `*Glob::three`). One after a `return` of the
file itself, which perl never reaches, is taken as assigned. A glob is one the
forest reads as a glob, so `$a * $b` is none. One assigned under a computed
name (`*{"..."}`, `*$name`), under a condition or a loop, in a block inside a
`BEGIN` block, two in one statement or as a list (`(*a, *b) = ...`), or read
more than one way, is a loader gap at the `use`, never a recorded sub. A
glob aliased to a glob holding no sub the loader read (`*a1 = *nosuch`)
defines nothing, as on 5.42.0. A phaser's block (`sub END {...}`, `INIT`,
`CHECK`, `UNITCHECK`, `ADJUST`) is no sub of its name. A gap in what any
module loaded on the way defines (one not read at all, a `BEGIN` block not
read, a module read more than one way) reaches the `use` that loaded it. A
definition whose prototype the loader cannot read is recorded with it unknown
and unread. One defined in the package in force at that `use` is also a
declaration of the file `Load` reads (`Result.Decls`) there, from the end of
the `use`, since perl reads a word as a call to a sub its package holds
whoever defined it: on 5.42.0, with `T3.pm` holding `package T3; package
main; use subs qw(foo); 1;` or `package main; sub foo {} 1;`, `use T3; foo 1,
2;` deparses as `foo(1, 2)`. One defined in any other package is in
`Result.Defined` alone, from which `resolve` settles a word reading it,
unqualified from that package or by its qualified name (on 5.42.0, `package
Foo; use T3; package main; foo 1, 2;` compiles).

An export is the sub of that name in the module's package, with the
prototype the module gives it, which may come from a glob assignment or from
what the module itself imports; or the default, a list operator, where it
gives none (on 5.42.0, an imported `frob` with no prototype makes `frob
"bad", 2` read as `frob('bad', 2)`, and an imported `FOO` with `()` makes
`FOO + 1` read as `FOO() + 1`). A prototype the loader cannot read leaves the
export unread.

What a sub writes in parentheses after its name is read as a prototype, though
it may be a signature where something before it, not read, may have turned
signatures on. The declaration then carries `Decl.MaybeSignature`
(`MayBeSignature`), through an export, `builtin::export_lexically` and
`*g = \&f` too, and `internal/infer` reports no `call_arity` from it.

**Known gap.** The parse does not ask for that mark, so it can refuse a file
perl compiles. With `D.pm` holding `BEGIN { my $f = "signatures"; require
feature; feature->import($f) }` and then an exported `sub none () {0}`, perl
5.42.0 compiles `use D; my $x = none 1;` as `none(1)`, and dies of one argument
too many only where the call runs; the chart refuses the file at `1`.

`use subs LIST` is read natively, with no `subs.pm` found and no perl
resolved, as perl 5.42.0's `subs.pm` 1.04 does it: each name is assigned
`*{"${callpack}::$sym"} = \&{"${callpack}::$sym"}`, so it is an imported sub
in the package in force, from the end of the `use`, with no prototype or the
one a sub of that name declared before it already has, whether the file
declared it or a module it loaded defined it (on 5.42.0, `use T9; use subs
qw(foo); foo 1;` is refused where `T9` defines `main::foo()`). On 5.42.0, `use subs
qw(foo); foo 1, 2;` deparses as `foo(1, 2)`; `foo 1, 2; use subs qw(foo);` is
"Number found where operator expected"; and `sub foo($); use subs qw(foo); foo
1, 2;` deparses as `&foo(1), '???'`. It is the package's glob, so it outlasts
the block it is in and is not seen from another package. A qualified name is
prefixed by the package in force all the same: `use subs 'Foo::bar'` in
package `P` declares `P::Foo::bar`. A `'` separates packages there as `::`
does, inside `subs.pm`'s own scope whatever the caller's features: on 5.42.0,
`use subs "Foo'bar"; package Foo; bar 1, 2;` compiles, under `no feature
"apostrophe_as_package_separator"` too. A list the loader cannot compute is a
loader gap at the `use`, declaring nothing, and `no subs` declares nothing,
since `subs` has no `unimport`.

`use autouse 'MODULE' => LIST` is read natively too (perigrin: "Yes, model
it (Recommended)"), as `autouse.pm` 1.11 on perl 5.42.0 runs it. Where
`MODULE` is not loaded yet it is not loaded now, nor looked for: each name
is a sub in the package in force from the end of the `use`, with the
prototype its item ends in (`carp($)`), or none, and a name qualified by
`MODULE` is a sub there. Where it is loaded, `MODULE->import` is called with
the names less their prototypes, so each has the one `MODULE` gives it. A
name qualified by another package where `MODULE` is not loaded, no
`MODULE`, and a loaded `MODULE` whose source writes out the `import` it ends
up with are `autouse`'s
errors, which refuse the file as a module not located does. A list the
loader cannot compute is a gap. Where something unread may have loaded
`MODULE`, or a module known only by its `.tpm`, which does not say what it
loads, each name is a sub either way: it is declared where its item and
`MODULE` give it one prototype, and is a gap at that name otherwise.

A module's source is searched for on the invocation's `@INC` in perl's order
and nowhere else (perigrin, 2026-12-14: "It should follow Perl"): `use lib`
and `BEGIN { unshift @INC, ... }` earlier in compile order, the most recent
first since they prepend; then `-I` as the invocation passes it, a relative
entry against its working directory; then `PERL5LIB`; then the resolved
perl's default. On 5.42.0, `PERL5LIB=/p5 perl -I/i -e 'use lib "/u"; BEGIN {
unshift @INC, "/s" } print "@INC"'` prints `/s /u /i /p5` before the
defaults. Neither the file's own directory nor `.` is searched (perl has not
since 5.26), nor a project `lib` the invocation does not name. `LoadINC` takes
the invocation's parts and its working directory (`INC.Cwd`, this process's
where empty); `Load(dirs...)` passes `dirs` as `-I` with no perl resolved. A
file named `./...`, `../...` or by an absolute path is never searched for on
`@INC`: perl reads the first two against its working directory, as it does a
relative `@INC` entry, and the last as it stands. On 5.42.0,
from `w` with `w/t/test.pl`, `perl -It -e 'BEGIN { require "./test.pl" }'`
dies `Can't locate ./test.pl`, and `BEGIN { require "../w/t/test.pl" }`
compiles. Any other name is joined to each `@INC` entry as written, one with a
`..` inside it too (`TestLoaderRequiresByPath`).

A module is located when the file has already put it in `%INC` at compile
time (a literal `$INC{'M.pm'} = ...` in a `BEGIN` block before the `use`), its
facts then read from the package of that name in the same file as perl has
compiled it by then; when its `.pm` is found on `@INC`; or when a `.tpm`
declares it. The file's own forest is not narrowed as a module's is, so a hint
call that package's `import` makes in only some of its readings is a hint gap
at the `use` too. `strict`, `warnings`, `feature`, `lib`,
`subs` and `autouse`, which the loader reads natively, are located with no `.pm` found
while the whole `@INC` is not known; where it is known, each must be found on
it as any module must: on 5.42.0, `BEGIN { @INC = () } use subs qw(foo);` is
`Can't locate subs.pm in @INC (you may need to install the subs module) (@INC
entries checked:)`, and one a module the file loads cannot locate is a loader
gap at the `use` that loads it, as any module it cannot locate is (perl dies
there with "Compilation failed in require"). A version after one of them is compared with the literal
`$VERSION` its located `.pm` assigns, as perl's `VERSION` compares them: on
5.42.0, `use strict 99;` is `strict version 99 required--this is only version
1.14`, perl's compile error at the `use`, and `use strict 1.0;` compiles. A
number is a version only where perl reads one: `use strict .5;` and `use
strict 01.14;` are an import list (on 5.42.0, "Unknown 'strict' tag(s)"),
where `use strict 01;` and `use strict 0.5;` compile. A
version the loader cannot compare (the pragma not located, no literal
`$VERSION`, a version other than a decimal) is a loader gap at the `use`,
which then declares and hints nothing. In a module the file loads, a version
it falls short of or cannot compare is a loader gap at the `use` that loads
the module (on 5.42.0, `use V;` with `V.pm` using `subs 99` is "subs version
99 required--this is only version 1.04 ... Compilation failed in require"). A `BEGIN {
X->import }` requires nothing, so where `X` is not found it takes the
same-file package's facts too.

A module not located is perl's compile error at the `use`, `Can't locate
Foo/Bar.pm in @INC (you may need to install the Foo::Bar module) (@INC
entries checked: ...)` in 5.42.0's wording, only when the loader knows the
whole `@INC`: a perl was resolved, or a list assigned to `@INC` has replaced
the default the loader does not know, and no `use lib` or `unshift @INC`
argument is computed, no code reference is on `@INC` and no `%INC` write has a
computed key. A `require` of a file not found is perl's compile error in the
same state, `Can't locate FILE in @INC (@INC entries checked: ...)`. An
absolute file that is not there is `Can't locate /FILE` whatever `@INC` holds,
and so is a `./` or `../` file where the caller names perl's working directory
(`INC.Cwd`). Where it does not, as `psc` does not, the file is looked for from
this process's, and one not found there is a gap: perl may be run from
elsewhere. A `do` of any of them is no error. `Result.Errors`
holds one such error for each module or file a statement cannot locate (`use
parent 'Nope', 'Gone'` has two), in file order, and `Result.Error` the first,
the one perl stops at. The rest of the file is still read, and the
module is also a loader gap, recorded unread with its reason, as every module
not located is. An error after the first supposes that the missing module would
not have changed `@INC`. Where the error is withheld because perl may look
elsewhere, the module or file is in `Result.Withheld` with why, for a note at
the statement; one a `require` in an `eval` misses is not, since perl goes on.
The reason is the last thing that may have changed `@INC`, or the file's own last
edit of it where it has one. In `psc check`, a name such a module might have
brought gets no note of its own, as after the error.
A module that a loaded module cannot locate is a gap at
the `use` that loads it, not an error. The ratchet counts a file with an error
as it did when loading stopped there: its verdict is the parse under an empty
scope (`loadCounted`).

What `internal/infer` finds against perl's rules is a note, not an error, where
something unread may take it back: `use Unread; hex(1, 2)`, since Unread may
bring a `hex`. The note names the first import that may, and `psc check` gives one
for all the findings that rest on the same one. An import whose hints alone are
unread brings no name, so it takes back only what a hint decides: whether `($)` is a
prototype, and whether `fc` is a builtin.

A file the chart refuses after an import that is not read is parsed again, with
what that import may have brought (`supply` in `load/supply.go`, called by
`Result.Parse`; perigrin, 2026-12-24: "accepted with a note unless we know
exactly why perl would reject something"). `resolve` names the words whose
dropped readings leave a part of the file no derivation (`Refusal.Wants`). Each
that no feature gates is read as a sub of unknown prototype, from the last
import before it that may bring it, one into the word's own package first.
Code that is not read (a file or a module not found or not read in full, a `use
if` not known to run, a statement of a BEGIN block) may define a sub in any
package (`Unread.Anywhere`). Any other gap serves its own package, and in a
BEGIN block the package around the block too (`Unread.Around`), but for a sub
assigned one of two prototypes by path, whose package is known. A module's own
`import` that is not read is taken to define subs in the package that uses it
alone, so a word that it defines in another (`*{"main::h"}`) is refused. A
feature is turned on only when no such
word is left, because a `try` or a `say` may be refused for a word inside or
beside it. It comes from the last such import whose block is still open at the
word, as a hint ends with its block; a sub stays after it. Where the grammar
refuses the file before `resolve` can name a word, the word there (`$x isa
Foo`), or else a `class` statement before it, wants its feature, at every place
it is written so. A refused parse gives all the words it is refused for: 200
undeclared words in statements of their own take one more parse, not 200. A word
that is refused only once another is known (`foo bar 'x'`) takes a further one.
A file gets ten more at most (`maxParses`), after which the first refusal
stands. Signatures are never turned on: without them a sub's parentheses read as
a prototype. If the file is then accepted, each is a gap at the word, naming the
import; no sub is declared (`Result.Decls`). If not, the first refusal stands
and nothing is recorded. A file the chart accepts is never parsed again, so its
reading does not change. A word whose lexing led to the refusal before `resolve`
(`foo /a b/;`) is not helped, nor is one that needs its prototype known (`array
{ ... }`), nor a sub named as a feature's keyword (Spiffy's `field`).

**Compile-time code.** perl runs code while it compiles a file, and parses the
rest of the file against the state that code leaves: stashes, `%INC`, `@INC`,
the hints and the lexical names. The loader reads that code and runs none of
it, under the compile-time state amendment
(`docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, perigrin:
"Rule now, model later (Recommended)"). Compile-time code is a `BEGIN` block's
body; a `use` or `no` statement's list; a module's top level as it loads, and
a module's `UNITCHECK` block, which runs before the `use` returns; the
`import` or `unimport` a `use` or `no` runs; a `class` declaration's
`:isa(BASE)`; and an attribute perl does not define on a sub or `our`
declaration, whose `MODIFY_*_ATTRIBUTES` handler perl calls at compile time.
A `UNITCHECK` block in the file itself runs after the file is compiled, so it
changes nothing the file's parse reads (on 5.42.0, `UNITCHECK { *main::uu =
sub {1} } uu 1, 2;` is a syntax error), and neither does a `my` or `state`
declaration's attribute, whose handler runs at run time. In compile-time code
each statement is one of three things.

- **Evaluated**, its effect applied where perl applies it, in the package in
  force at the statement (on 5.42.0, `BEGIN { package P; *f = sub ($$) {1} }`
  defines `P::f`, not `main::f`):
  - `require MODULE`, which loads the module and imports nothing; `require
    'FILE'` and `do 'FILE.pl'`, which declare what the file defines: in the
    requiring package, where perl compiles the file, and a sub under the
    file's own `package` statement in that package, `package main`
    included (on 5.42.0, `package Foo; BEGIN { require "./h.pl" }` defines
    `Foo::helper`, an `o.pl` under `package Other` defines `Other::helper`
    alone, and an `m.pl` under `package main` `main::mhelper`). A module a
    `use` loads is read the same way: a sub under no `package` statement is
    the using package's. A `do`
    of any other file is a gap: perl runs it anew, and a missing one is no
    error (on 5.42.0, `BEGIN { do "No/Such.pm" } print 1;` compiles, where
    `require` fails with "Can't locate"). A `require` in a sub's body loads
    nothing until the sub runs, so it is none.
  - `CLASS->import(LIST)` and `CLASS->unimport(LIST)`, applied as `use` and
    `no` apply them, so `BEGIN { require M; M->import(LIST) }` brings what
    `use M LIST` brings. It does so even where nothing has loaded `CLASS`,
    where perl does nothing.
  - `no M LIST`, which loads `M` as `use` does (a module not located is
    perl's "Can't locate" at the `no`) and applies the hint calls `M`'s
    `unimport` makes, tagged as its `import`'s are. A `.tpm` module that
    declares an `unimport` is a hint gap, as one declaring an `import` is, and
    so is a `Dynamic` module with no `unimport` of its own, which may inherit
    one through `@ISA` or define one by a computed glob.
  - `use if COND, M => LIST` and `no if ...`, where `COND` is a literal or
    `$]` compared with a number (`<`, `<=`, `>`, `>=`, `==`, `!=`), against
    the resolved perl's `$]` (`INC.Version`). Any other condition, or `$]`
    with no perl resolved, is a gap at the `use`, its module's facts taken as
    absent. A false condition loads nothing: on 5.42.0, `use if 0,
    'Missing::Module';` compiles.
  - `use experimental LIST` and `no experimental LIST`, where the resolved
    perl is 5.42.0, as its `experimental.pm` 0.035 does for each name: a name
    among `${^WARNING_BITS}`'s `experimental::` categories has that category
    turned off and, where it is a feature, the feature turned on; another
    feature is turned on; `postderef`, `switch` and `declared_refs` bring
    `postderef_qq`, `smartmatch` and `refaliasing` with them. On 5.42.0, `use
    experimental 'class'` turns on the `class` feature and turns off
    `experimental::class`. A name the table does not hold, or any other perl,
    is read as any other module is.
  - A glob assignment, `*name = sub {...}` with or without a prototype,
    `*name = \&other` or `*name = *other`, which defines the sub from the end
    of the `BEGIN` block, in that package or the one its name qualifies;
    `*name = \$var` defines none.
  - An `if` or `unless` statement each path of which assigns the same names'
    globs a sub: the name is defined, with the
    prototype the paths share. Where they differ, or one is not read, nothing
    is declared and the block is a gap: a sub whose prototype is not known may
    not be why a file is refused, and on 5.42.0 `BEGIN { if ($x) { *t = sub
    ($) {1} } else { *t = sub () {2} } } t / 2;` compiles where `$x` is false.
    An arm holds those assignments (`*name = sub {...}` or
    `*name = \&other`) and nothing else but a `use` or `no` and a `my` that
    calls nothing.
    An arm that does not assign it, or a missing `else`, is read only where its
    condition says a sub of that name is there already, by `defined &name` or
    `$PKG::{name} && *{$PKG::{name}}{CODE}`: that path's prototype is the one
    the loader holds. Where it holds none the sub is taken as absent and the
    path as not taken, unless something the file loaded or ran is unread and
    may have defined it: then its prototype is not known.
    `*name = sub {...} unless defined &name` is read
    the same way. On 5.42.0, `BEGIN { if ($x) { *t = sub (&) {1} } else { *t =
    sub (&) {2} } } t {3};` compiles whatever `$x` holds, and with no `else`
    only where `$x` is true. Any other `if` that assigns a glob is a gap, and
    declares nothing: one with a `die`, a `return` or an `if` in an arm, say.
    A sub so chosen stays declared where it is removed through a computed name
    (`my $n = 'f'; undef *$n`) or by a later block (`BEGIN { undef *f }`), as
    one of a plain `*f = sub ...` does.
    The prototype decides how a call reads, and its arguments are not checked
    against it: `sub A (&) {1} A "t";`, which perl refuses with "Type of arg
    1 to main::A must be block or sub {}", is accepted.
  - `eval {...};`, up to its first `require`: the globs it assigns a sub
    before it, which cannot fail, and the `require`, which does nothing where
    the whole known `@INC` lacks the file (no error of the file's here). A
    module that may die as it loads (it, or one it loads, holds a `die` or an
    `exit` outside its subs, or asks for a newer perl) is a gap instead, and a
    certain load after it, of that module or of one it loads, still defines
    that one's subs, over any put in their place between the two: `BEGIN {
    eval { require M }; *M::f = sub (&) {1} } use M; M::f { 2; 3 };`, with an
    `f ($$)` in M, is refused, where perl ran M the first time. What follows the `require`, or any other statement, may not run, so it is a gap
    if it may define anything. An `eval` that opens with neither is a gap in
    the same way. An `eval` whose value is used is still
    an unknown write, but for one: `if (eval {...; require M; ...}) {...}`,
    where only a `local` or an entry taken off a localized `@INC` stands
    before the `require`, changes nothing where the whole known `@INC` lacks
    `M`.
  - Neither shape is read, and so is a gap, after a statement of the block that
    may leave it (a `return`, `last`, `next`, `redo` or `goto`).
  - `$INC{'M.pm'} = ...`, which locates `M` in the file.
  - Each `@INC` edit, changing the loader's `@INC` as it changes perl's:
    `use lib` and `unshift @INC, ...` at the front, `push @INC, ...` at the
    end, `no lib LIST` removing every entry equal to one listed, `shift
    @INC` and `pop @INC` removing the first or last entry, and `@INC =
    (LIST)` replacing it. On 5.42.0, `perl -I/a -I/b -e 'BEGIN { shift @INC;
    push @INC, "/z" } no lib "/b"; print "@INC"'` prints the defaults and
    then `/z`. With no perl resolved the default's entries are unknown but
    still edited as perl edits them: on 5.42.0, `perl -Ia -e 'BEGIN { shift
    @INC } use IM;'` dies Can't locate with `a` gone, and here `IM` is a gap,
    never read from `a`. An entry not computed leaves `@INC` unknown.
    An edit in a module, of `@INC`, of `%INC` or by `chdir`, stands once the
    module is read, even where its load may have died, in an `eval` say, and
    what it defines is dropped; one read again makes its edits again.
  - `chdir 'DIR'`, `chdir('DIR')` or `chdir 'DIR' or die ...`, under no
    modifier or `if`/`unless` a `-d`, `-e` or `-f` test on a literal, which
    moves the working directory against the filesystem as perl's does: perl's
    own `t/` preamble, `chdir 't' if -d 't'`. Any other `chdir` is an unknown
    write that leaves the working directory unknown, so a `./` or `../`
    `require` or `do` after it is a gap.
  - A module's export lists and `@ISA` assigned at its top level.
  - `use parent LIST` and `use base LIST`, which load each literal base as
    `require` does, `-norequire` loading none.
  - `class NAME :isa(BASE)`, which loads `BASE` as `require BASE` does,
    unless a class `BASE` is declared earlier in the file, and calls no
    `import`: on 5.42.0, a sub `IsaBase.pm` defines is callable after `class
    Kid :isa(IsaBase) {}`, one its `import` would define is not, and `class
    K2 :isa(NoSuchBase) {}` fails with "Can't locate NoSuchBase.pm". A
    version after `BASE` calls `BASE->VERSION`, and is a gap.
  - A class's named `method` and its fields' `:reader` and `:writer`
    accessors, each a sub of the class from where it compiles: on 5.42.0,
    after `class C { field $x :reader; field $y :writer; method m {1} }`,
    `C::x`, `C::set_y` and `C::m` are defined. These are declarations only
    where the class feature is in force, as `lex.Map` finds it (`lex/`, the
    features), whatever turned it on, an import included. Without it,
    `class`, `field` and `method` are calls to subs of those names (on 5.42.0,
    `sub field { *main::g = sub ($) {1} } BEGIN { field $x } g 1, 2;`
    compiles).
- **Known to leave the state unchanged** (the allow-list, `quiet` in
  `begin.go`): a `package` statement, a sub declaration (its body does not
  run), a `use` or `no` (each read as its own), a format, and a statement,
  `local` ones included, whose tokens call no sub and write none of the state a
  parse reads. A call is a word other than the perl builtins `quiet` lists
  (which call no code of the file's and write no such state), a method call,
  `&name`, a string `eval`, a `do FILE`, `bless` or `tie`, an `s///e`, a `(?{
  })`, or an interpolation the loader cannot see into: `@{ EXPR }` or `${ EXPR
  }` whose `EXPR` is not a name or a plain variable, or a subscript (`$a[...]`,
  `$h{...}`, after `->` too) that is not a number, a word, a plain string or a
  plain variable, in a quote or an interpolating heredoc's body. That state is
  a glob, a stash (`%M::`, `$M::{x}`), anything written through a dereference,
  whose name may be symbolic (`delete ${"main::"}{f}`, `delete ${$n}{f}`, `push
  @{__PACKAGE__ . '::ISA'}, ...`), `@ISA`, `@EXPORT`, `@EXPORT_OK`, `%EXPORT_TAGS`, `%INC`, `@INC`,
  `%SIG`, `$^H`, `%^H`, `${^WARNING_BITS}`, `chdir` (which moves every relative
  `@INC` entry), and an attribute. Reading a variable is not a call: a value is
  tied or overloaded only by code the loader did not evaluate, which has
  already written unknown.
- **Neither: an unknown write**, whose reason is its line and kind. Where its
  target is one name and its value is not read, it declares that name with an
  unknown prototype (`BEGIN { *f = $x }`). A write to a name perl calls later
  (`CORE::GLOBAL::*`, any `import`, `unimport`, `VERSION`, `DESTROY`,
  `AUTOLOAD` or `MODIFY_*_ATTRIBUTES`, `%SIG`) is unbounded at the write,
  whether or not its sub is read: on 5.42.0, `BEGIN { *CORE::GLOBAL::require =
  sub {1} } use Nonexistent;` compiles. So is a `use M VERSION` or `no M
  VERSION` where `M` defines its own `VERSION`, and a module whose `import`
  installs a source filter (`filter_add`, or `use Filter::Simple`), at the
  `use`, the rest of the file read as written. Any other unknown write is
  unbounded.

**The kind of gap.** `Unread.Hints` says that only the hints an import sets are
not read: a `.tpm` declares the module's names, so none is hidden, `use
Test::More`. A consumer that asks only whether a name may have been brought in
reads past it. A gap in a module read from its source is never one, even where a
hint call is what is not read (`TestUnreadHintsHideNoName`). `Unread.Conditional` says that perl
may not run the import at all, a `use if` whose condition is not known true
(`TestUnreadConditional`). `Unread.Packages` says that every sub the import
brings is known, and only what packages a typed `my` may name after it is not.
`Unread.Supplied` marks a gap at a word, not at an import: the file parses only
as if the import had brought that word or its feature.

**The loader gap.** What the loader fails to detect that perl would is taken
as absent (perigrin: "Build it as if Unread brings nothing"): names already
recorded keep their facts, the hints in force stay, `@INC` and `%INC` keep
their entries, and the `use` gets a diagnostic naming the gap. One exception:
after anything not read, a typed `my` may name any
package (above, at the hint with pragma `stash`). Never "cannot be
known", and never both readings kept. Where the diagnostic sits:

- **One per unknown write in the file**, an `Unread` with module `BEGIN` at
  the end of the `BEGIN` block holding it (where its effect would begin),
  naming the write's line and kind. The block is listed in `Skipped` as well.
  An attribute's gap sits at its declaration's end.
- **One per module**, an `Unread` at the file's `use` or `no` through which
  the module was loaded, directly or through other modules (at the `BEGIN`
  block's end for `BEGIN { require M }`, at the declaration for `:isa`),
  joining every unknown write in its compile-time code, its top level
  included, and every gap in what the modules it loads define: the
  definition gap, "M may define a sub that is not read: ...". An unknown
  write in a module's own code makes it `Dynamic` (§3.4), and at a direct
  `use` the module-wide `Dynamic` line stays beside the definition gap; it is
  an existing diagnostic, not the write's gap.
- **"Can't locate" becomes a gap** after an unbounded unknown write, an unknown
  write to `@INC` or `%INC`, or a write to `CORE::GLOBAL::require`, since each
  may have made the module locatable: on 5.42.0, `BEGIN { eval q{unshift
  @INC, "lib"} } use Foo;` finds `lib/Foo.pm`.
- **And after an import that may have done so, or have ended the program**
  (`load/reach.go`): one whose body, or a sub it calls, in its own file or in
  another one read, writes `@INC` or `%INC`, calls `lib`'s import, exits,
  installs a source filter, or runs what is not read (a string `eval`, a `do
  FILE`, a `require` or an import of a computed name, a call through a
  reference, a method no sub of the file has). So is one of a module the chart
  refuses, one whose list has `skip_all`, and one of a `use if` whose condition
  is not known, unless its module is not there, has a `.tpm` or is a pragma
  other than `lib`.
  A module's top level that writes
  `$INC{'M.pm'}` puts `M` there as a `BEGIN` block does, its package compiled
  to the end. An import that does none of this leaves "Can't locate" an error,
  and so does a `.tpm`'s, which says nothing of `@INC`: on 5.42.0, `use
  Test::More tests => 1; use Gone;` is refused, and `use Test::More skip_all
  => 'x'; use Gone;` is not (`TestMissAfterImport`).

A string `eval` at run time brings nothing, as in perl, and gives no gap.

A `use constant` declares each name it writes as a literal, a qualified one
(`'Z::A'`) in its own package. One it computes
(`$n => 1`, `@list`, `{ %h }`, a string with an escape, a word no `=>`
follows, which may be a call) is a gap at the `use`, as other names not read
are. Where a module exports a name nothing read of it defines, and something
in it is a gap, the name is imported with an unknown prototype: it reads as a
list operator, so where a module exports such an `A`, `my $x = A / 2;` is still
refused. Among a hash's keys only a plain scalar, an element of one or a plain
hash (`%h`, `%$h`) is read past, as one value or whole pairs; past anything
else no later key is read, since nothing says how many values it gives. A call
as a value (`C => two(), D => 3`) is taken as one too, and gives no gap: a gap
for every call would be noise.

A qualified name read from a package the loader has not closed is not the
loader's to give a gap for: that read is settled in `resolve`. The subs perl
5.42.0 defines before the file's first statement are recorded rather than
open, each from the file's first byte with its prototype: `builtins.go`
holds every `builtin::` function a qualified call reads, all but `import`,
and `startup` every other (in `DynaLoader`, `Internals`, `PerlIO`,
`PerlIO::Layer`, `Regexp`, `Tie::Hash::NamedCapture`, `UNIVERSAL`,
`constant`, `mro`, `re`, `utf8` and `version`), read by walking the stashes
with `prototype()` from a script that loads no module itself (a `no
strict` would load `strict.pm`, whose subs perl does not define at
start-up); so `utf8::encode $x` is a call, and `utf8::nosuch` and
`strict::bits` no subs. A pragma the loader models rather than reads (a
quiet pragma such as `strict`, `warnings` or `overload`, and `constant`,
`experimental`, `subs`, `autouse` and `if`) is in perl's own `@INC`, which the loader may not
search, so its first `use`, or `require` in compile-time code, records the
subs perl 5.42.0 defines when it loads it, its own and those of the modules it loads (`pragmaSubs`, measured
the same way): on 5.42.0, `use overload; BEGIN { overload::constant qr =>
sub {...} }` and `use constant X => 1; warnings::warnif "a", "b";` compile. A package a `.tpm` declares is open, and so is every
package once a module is loaded from its `.tpm`: `Result.Opened` is the end
of the file's statement that led to the first such load, directly or
through other modules.

### `tpm/`

The `.tpm` reader on the chart's engine: perly's committed grammar plus the
rules a declaration adds (typed signature parameters, return types,
`multi sub`, typed `our`, attribute arguments naming an operator or list
words).

- `grammar.go`: `Read` lexes typed Perl with `lex.MapTyped`, narrows,
  recognizes judged, builds and resolves the forest, and finds the statements,
  the steps `forest.ParseWith` takes for a `.pl` file. `Grammar` is the
  extended grammar and its tables, which `cst/` names a forest's rules by.
- `facts.go`, `scalar.go`: `ReadFacts`, each statement's one reading read
  into its package's facts: signatures, prototypes, shapes, declared syntax,
  typed `our` variables, exports, operators and their relations, and the hint
  tags a declared `import` carries (`:hint(...)`, the same tags the loader
  reads from a module's source; a `.tpm` governs where present). A statement
  with more than one derivation is an error, never a reading picked silently.
  `Maybe[T]` is `T|Undef` to the lattice, and means one more thing
  where it is written (perigrin's rulings, 2026-12-22), which narrows RFC
  0001's "`Maybe[T]` is `Undef|T`":
  - A return written `Maybe[T]` is an Undef the sub gives only when it fails.
    The package lists the sub in `FailureUndef`, which a consumer reads to
    judge the result without that Undef. CORE.tpm writes it for `fileno`,
    `open`, `read` and the other builtins perl 5.42.0 gives undef only on
    failure; a return written `T|Undef` is an Undef of normal use.
  - A parameter written `Maybe[T]` is a slot where an array or a hash is
    refused rather than taken as its count. The package lists the sub in
    `Uncounted`. CORE.tpm writes `Maybe[Scalar]`, which is `Scalar`, for the
    slot of `defined`, `exists` and `delete`, the builtins perl 5.42.0 -c
    refuses an aggregate in.

  `:extra_args` marks a sub that perl compiles a call of with more arguments
  than its signature takes. The package lists it in `ExtraArgs`, and its
  signature and prototype are unchanged. CORE.tpm writes it on `eval`,
  `evalbytes`, `goto`, `not`, `prototype` and `scalar`.

  `:elements(...)` says what the elements of the list a sub gives are:
  `container`, those of its first argument; `list`, those of its list;
  `result`, what its block gives for each; `keys`, keys. The package lists it in
  `Elements`, and an argument that is none of these is an error. CORE.tpm writes
  it on `values`, `splice`, `reverse`, `sort`, `grep`, `map` and `keys`.

  `:guard(...)` says what a true return of a sub proves of its one argument:
  `object`, a blessed reference; `ref`, a reference; `bool`, a Boolean. The
  package lists it in `Guards`, and an argument that is none of these is an
  error. Scalar::Util.tpm, builtin.tpm, Moose.tpm and Moose::Role.tpm write it.

  `:writes(...)` names the parameters a sub puts something in, a handle or
  what it read, or empties. The package lists their slots in `Writes`, and a name that is no
  parameter's is an error. CORE.tpm writes it on `open`, `opendir`, `sysopen`,
  `socket`, `socketpair`, `accept`, `pipe`, `select`, `read`, `sysread`, `recv`,
  `ioctl`, `fcntl` and `delete`.

  `:tainted(...)` says where a sub gives what comes from outside the program:
  `result`, `list` for its result in list context alone, or parameters that hold
  it afterwards. The package lists it in `Tainted`, by slot, and any other name
  is an error. CORE.tpm writes it on `readline`, `readpipe`, `readdir`,
  `readlink`, `getc`, `glob`, `read`, `sysread`, `recv`, `shmread`, `msgrcv`,
  `getpwent`, `getpwnam` and `getpwuid`, as perl marks them under `-T`.

  `:strong` marks a builtin that parses as itself whatever sub of its name
  there is, the ones `regen/keywords.pl` writes with a `+`. The package lists
  it in `Strong`, and `make chart-tables` puts it in the token table
  (`TokenTable.Strong`), where the lexer's hook reads it. A word with no line in CORE.tpm, as `last`,
  `require`, `if` or `my`, is the grammar's, so `perly.go` marks its class
  itself. `grammar/testdata/strong.txt` holds perl's answer for every named
  operator and every keyword with a class of its own
  (`TestStrongWordsArePerls`).
- `derive.go`: between a sub's prototype and its types, the table of
  `docs/rfcs/0001-type-libraries.md` read both ways.
- `levels.go`: the precedence order from `:equiv`, `:tighter` and `:looser`,
  for `CORE.tpm` and for a library's operators (`LibraryLevels`).
- `bootstrap.go`: `FixedPoint`, which requires reading `CORE.tpm` with what
  it derives to yield the same facts.
- `core_package.go`: `CORE`, the package `CORE.tpm` declares, read once per process
  with the committed grammar: each builtin's typed signatures and each
  operator, the one table a consumer types builtins and operators from.

`tpm/testdata/refused.txt`
lists the inputs the reader refuses. `tpm/testdata/tpm-errors.txt` lists what
the reader makes of deliberately bad files, and `tpm/testdata/default-shapes.txt`
holds generated signature defaults to perl.

### `cmd/ratchet/`

The chart ratchet, `make chart-ratchet`: it measures the chart against
perl and prints the contract lines (below). `compare.go` holds the contract
and the regression rules; `verdicts.go`, `population.go`, `oracle.go`,
`leo.go`, `lex.go`, `tdt.go` and `speed.go` measure the keys; `perlgit.go`
reads the perl.git `t/` corpus; `scope.go` builds the chart's scope from its
loader, the one builder its verdicts and its grading share. `tdt.go` aligns
perl's `-DT` pairs with the lexer's plain lex, mapped whole, which is one path
of a branching lattice and which branching leaves as it is
(`TestTDTAlignmentOnBranchingLattice`).

### `cmd/g7/`

A minimal binary that loads the embedded tables, the `.tpm` grammar and one
module's imports, parses the module and prints its per-stage start-up split,
then `branching=on` or `branching=off`, read from the `forest.Options` it
parses the module under, never typed (`TestG7ReportsBranchingOption`).
`offline/g7.sh` builds it and times it from exec.

### `cmd/chalkaccept/`

G1's chalk count: the loader and `forest.Parse` over each file named, from the
working directory with the `-I` given, printing the files refused and
`chalk-accept: <accepted> of <total>`. `offline/chalk-accept.sh` builds it and
runs it from chalk's root with `-Ilib` over `lib/` and `script/`.

### `offline/`, `offline/oracle/`, `offline/shim/`, `offline/tdt/align/`

Scripts and programs run by hand, never by `make chart-ratchet`. They build the
pinned `-DDEBUGGING` perl, the bison referees of `perly.y` and its toy
grammars, perl's labels and oracle facts, the `-DT` captures and their
alignment with `internal/lexer`'s tokens, perl's grouping at each pair of
adjacent levels, the criteria lint and the timing of `cmd/g7/`. Their output
that tests read is committed under `testdata/`. `make test` runs
`criteria-lint.sh` and the tests of `offline/tdt/align/`, and nothing else
here. `offline/README.md` gives each script's inputs, usage and output.

## The grammar

`grammar/testdata/perly/alternatives.txt` is the reference list, bison's
report of `perly.y`'s alternatives at the pinned perl, regenerated byte for
byte by `offline/perly-alternatives.sh`. `grammar/testdata/perly/ledger.txt`
marks every one. `TestPortLedger` holds the citations in `perly.go` and the
ledger equal, and `TestUnfittedRulesMatchPerlyY` every rule not marked
`fitted:` to the text of the alternative it cites. The alternatives whose
actions refuse unconditionally have no rule, and the four comparison chains
are refused by precedence; each has `testdata/refusals/<line>/refused.pl`,
which the chart refuses, beside `accepted.pl`, a nearby form it accepts.

All seven of `perly.y`'s start forms are start rules. A file is recognized by
the program form, the only one graded; the others begin with their `GRAM*`
selector, which the lexer never emits.

toke.c is the authority for which terminal a token is. Where a token's key
cannot see what toke.c reads, a class tests a neighbour flag (`Glob`, `Name`,
`Label`, `SortParen`, `Array`), a flag on the token itself (`Global`,
`LineColon`, `Blanks`, `PunctName`), or a prefix (a version's shape, a package
name, `CORE::`). `PunctName` marks a `*` before a glob name of punctuation (`*#`,
`*;`) or digits (`* 2`), a glob's sigil even after a word that may be a sub's call, so
`sub A {} A *# x 1;` repeats as perl 5.42.0 does. After a word that is never
a call the `*` still multiplies, so `x *| x 1;`, `CORE::time *| x 1;`,
`goto L *| x 1;` and `require Foo *| x 1;` are refused: a keyword, a `CORE::`
word, `isa` or `say` with its feature off, and the label or module name a
loop exit or `require` forces. The fitted terminals `CAST_*` (a cast's sigil, which pvm emits
apart from the variable) and `amper: PRIVATEREF` (a word before `(`) stand
for toke.c's own tokens.

A `+` or `-` after a scalar is read by `PL_expect`, as toke.c reads it. After
a list operator's scalar, yyl_dollar's `print $fh -1` heuristic sets `XTERM`
where a space follows the scalar and a `+` or `-` against a term comes next,
and the operator is then the unary one; everywhere else it is the binary one.
So `print $x + 1` and `return $x +1` are additions, and `print $x +1` is a
filehandle (perl 5.42.0). `TermFollows` on the scalar carries this. The lexer
sets it after print, printf, say, exec, system and sort and after a word it
reads as a call, and `lopScalar` (`internal/chart/lex`) sets it wherever else
toke.c may take that branch: after any other word (`CORE::say $x -1`,
`die $x -1`, `isa $x -1` without the feature), after a keyword's `(`, and
across a comment (`print $x #c` with `-1` on the next line). It never does
after `return` or `grep`, where perl adds.

An unmarked scalar takes the binary operator alone. A marked one takes the
unary operator alone right after a handle taker's word, and both anywhere
else, because there the mark may not be perl's: perl subtracts in
`$o->print($x -1)`, `&print($x -1)`, `say($x -1)` without the feature or with
a lexical `say`, and `print STDERR $x -1`. The grammar decides, and where it
allows both, as in `print($x -1)`, the reading perl does not take stays as an
extra one. An operator that is only prefix (`!`, `~`, `\`) keeps its reading
after either. **Known limit.** Directly after `sort`, a `system` or `exec`
that a sub overrides keeps both: in `use subs "system"; sort system $x -1;`
perl 5.42.0 takes the sub as `sort`'s comparison and sorts the list
`($x - 1)`.

After a named operator (`UNIOP`, `LSTOP`, `LOOPEX`, `require`) toke.c leaves a
term expected, and after a comma too, where the token table, which reads no
operator's arguments, gives `-`, `+` and `*` an infix reading beside a term's.
Resolve keeps the term's (`resolver.termAfter`): `ref - 1`, `return -1` and
`push @a, -1` negate, and `defined *x` names a glob. After a comma only an
infix reading goes, and only where the token can also begin a term, since a
list may end in a comma: perl 5.42.0 compiles `substr $x, 0, 1, = 1`.
A feature keyword's own readings stand, so `next when 2` keeps the modifier.
`forest/testdata/termafter.txt` records each form with perl's reading of it
(`TestTermAfterNamedOperator`).

What follows a sub's name comes from the prototype of the sub the word really
names, as follows.

- `internal/lexer` keeps the subs the file declares, by package or lexical
  scope, each with whether its prototype is `()`, opens with `&`, or is
  neither. After `()` it lexes an operator. A `{` opens a block after `&` and
  an anonymous hash after any other, in a lex with the chart's hook alone;
  a lex without it guesses from what is inside
  (`forest/testdata/constantsub.txt`, `protobrace.txt`).
- Where another sub is in force instead, the loader says so in a hint
  (`lex.Hint.Replaced`), and the file is lexed again if it spells the name
  after it, unless the name is of a word no sub replaces. The lexer then takes the word as a sub's it does not know, a
  branch point, and resolve decides it by its scope (`State.WithReplaced`).
  A sub replaces the file's own of its name (`sub t ($) {1} BEGIN { *t = sub
  () {2} } t / 3`), and a builtin where perl marks it imported
  (`GvIMPORTED_CV`): an exporter's, `use subs`, a glob assigned from another
  package, or one so marked in `CORE::GLOBAL`. `use constant hex => 5` alone
  is not marked, but it is with no value or where the file has a sub `hex`.
  A sub in `CORE::GLOBAL` is then called past what the package has unmarked, a
  constant or a sub of its own, wherever that stands. One rule says which sub a
  builtin's name calls (`load.Decl.Overrides`), and resolve and
  `internal/infer` both ask it.
- After a builtin's name that is a sub's, a lexical `my sub time ($)`'s too,
  no table of builtins applies: `time /3/` opens a pattern. This holds in
  a lex without the chart's hook as well.
- Any sub named `lock` replaces that builtin. A word that parses as itself
  whatever sub there is (`:strong`, `tpm/`, above) is never replaced, nor is
  one after `CORE::`.

`forest/testdata/override.txt` records each operator after each kind with
perl's reading (`TestOperatorAfterOverride`). **Known limits.**

- A sub whose prototype the loader did not read leaves the builtin's reading.
- A lexical import of a builtin's name does not replace it, nor does a
  `CORE::GLOBAL` sub a loaded module puts there.
- `our $hex; use constant hex => 5; hex / 3` is refused: perl marks the
  constant imported since the name has a glob, and only a sub's is seen.
- `use constant lock => 5; sub lock ($); lock / 3` is refused, where perl
  keeps the constant.
- After a declared sub `foo`, `foo when (2)` keeps a call to `when` beside the
  modifier, since the word's classes there do not say whether perl looks it up
  (`resolver.feature`); `foo when 2` keeps the modifier alone.
- The table has no reading for a term perl takes in `fc *{$y}` under its
  feature, so it is refused; it was read as a product.
- `x` is a word wherever perl expects a term (`addWordX`), so `$z = x $y` is
  `$y->x`. After a word scope cannot decide it keeps both readings, and after
  a block's `}` `internal/lexer` cannot tell whether a statement ended: it
  opens a pattern at the `/` of `x / 2`, which is refused, and reads the `&` of
  `sub x () {7} x x & 3` as a sub's sigil, as perl does, but in
  `do {1} x x & 3` too, where perl reads an operator.
  Two forms are refused where `x` is a constant: after a handle that has the
  name of another package's constant, or of a lexical one out of scope
  (`print OUT x & 3`), which the lexer takes for that constant, and after a
  feature keyword as a handle, its feature off (`print method x %h`), where
  the table gives `x` no call.
- An undeclared word before a scalar in a filehandle's slot is the handle, so
  `binmode x $y` is not perl's `binmode($y->x)`. toke.c's `intuit_method`
  takes a name that starts with no capital for a method there, after any such
  operator but `print` and `say`, unless a handle of that name exists
  (`open(fh, "<x"); printf fh $y{a}, 1;`, and `stderr` always) or the
  `indirect` feature is off (`use v5.36; my %y; printf out $y{a}, 1;`).
  Resolve reads neither, and all of these stay accepted
  (`forest/testdata/wordx.txt`).

### Families

Each family has a `port_*_test.go` and a pair of snippet directories under
`testdata/port/`, its accepted forms and its `-refused` ones.
`testdata/port/refused-where.txt` records where each refused snippet is
refused, `<snippet> <table|grammar> <byte>`.

- **Attribute lists.** `internal/lexer` emits an attribute's name and its
  argument as tokens where toke.c emits one `ATTRLIST`, so the attribute rules
  are fitted to the lexer's tokens. For the chart the argument is one
  `Prototype` token, text to its closing bracket as toke.c's `scan_str` reads
  it, so `:Foo(1,2)` and `:Regex(^foo$)` need be no Perl. Only a class's
  `:isa(Base 1.2)` keeps its tokens, since it loads `Base`. The lexer tells the
  colon of `my $x :Foo(...)`, `our`, `state` and `field` from a ternary's as
  `PL_in_my` does. The names are not checked: whether a package takes an
  attribute is its `MODIFY_*_ATTRIBUTES` handler's to say.
  **Known limit.** Pod between the colon and the name is skipped, as
  `internal/lexer` skips it anywhere, where perl refuses the file.
- **Version tokens after `package`, `use` and `no`.** `grammar/versions.go`
  gives pvm's number or v-string the class toke.c forces it into, by its
  shape, strict or lax. It is the same `BAREWORD` a term can be, so a statement
  can be left with both readings, and resolve keeps one. After
  `1` or `v1.2`, `%a`, `&a` and `<<A` are read as an operator and its operand
  only, where perl has the version and then a term; `<a>`, `/2/`
  and `.5` there are refused, and perl takes them. After the
  one-part `v1` the lexer expects a term, so all six read as perl has them.
  `use Foo v1 *{"g"};` and `use Foo 007.5;` are read as a list alone, where
  perl has the version `v1`, and `007`, and then a term. `use Foo v1 x $y;` is
  refused, and so is `x` with an argument there after a declared `sub x`; perl
  calls `x`.
  A list that opens with
  a v-string, `use Foo 1.2.3, 2;` or `use Foo 1.2.3."a";`, is
  refused too. The lexer makes a
  v-string after a package or class name only of a strict one, as
  `force_strict_version` does.
- **The repetition operator `x`.** `x` is the operator exactly where a token
  that completes a term precedes it (a class marked `Completes`), and a word
  elsewhere; after a statement-start token it takes every reading a plain
  word gets there.
- **Subs and phasers, signatures, classes, methods and fields.** `sub` and
  `method` are their named or anonymous terminal by whether a name follows.
  Each `sub` is both the signature and the traditional terminal of its pair,
  and resolve keeps one by the signatures feature in force.
- **Formats.** A format's body is one `FormatBody` token, which the fitted
  rule takes as a whole. A statement starts after it, so a `BEGIN` there is
  the phaser alone (`stateStarts`).
- **Quote-likes and heredocs.** The lexer reads the code of an `s///e` for the
  heredocs it opens, and no further: the code is not parsed. A quote-like and its interior are one token
  where toke.c sublexes it, so the fitted rules take it as `THING`, `FUNC`,
  `PMFUNC` or `QWLIST`, as toke.c's `S_sublex_start` gives it. A constant
  `"…"`, heredoc or readline admits `THING` only. Heredoc bodies are trivia
  on their opener.
- **Subscripts.** A word alone in a subscript's braces is a string, as toke.c
  forces it; `TokenClass.Lone` states where.
- **Indirect objects** are ported as written: a bareword, scalar, block or
  `PRIVATEREF` after a list operator, a method word or `&`.
- **Slices, glob elements, postfix dereference and sigil casts.** A cast's
  sigil maps to its `CAST_*` terminal, and a postfix dereference to the
  terminal its text after `->` names.
- **Scope-decided words.** A word the neighbours leave undecided is every
  terminal it could be (`BAREWORD`, `NOAMP`, `FUNC0SUB`, `UNIOPSUB`,
  `LSTOPSUB` before a `{`, `METHCALL0` where the indirect objects put it), and
  resolve decides. Feature-gated keywords read as words as well as keywords,
  and resolve keeps one by the feature in force.
- **Library operators.** An infix operator a library declares reads as the
  `PLUGIN_*` terminal toke.c's `tokentype_for_plugop` gives its level, from
  the end of the statement whose `use` brings it in to the end of the
  lexical scope enclosing that `use`, as perl's `%^H` is lexical: a block's
  `}` (a bare block, a sub body, a `package NAME { }` block or a control
  block's), or the end of the file; a string `eval`'s `use` is not read, so
  nothing it brings reaches past the `eval`. A `no` naming the module
  switches it off from the end of its own statement, to the end of the scope
  enclosing the `no`, and a later `use` brings it back
  (`TestLibraryOperatorScopeEnds`). `forest.Narrow` keeps that reading only
  where such an operator is in scope, so the recognizer never sees it
  elsewhere. `testdata/libops/declarations/` holds the `.tpm` libraries the
  tests import.
- **Declared keywords.** A word a module's `.tpm` declares a keyword is one
  from the end of the statement whose `use` or `import` brings it in to the
  end of the enclosing block, or to a `no` naming the module; `use M ()` and
  `no M ()` change nothing (`TestDeclaredKeywordScope`). The loader hands the
  words to `lex.Map` as hints (`lex.Hint.Keywords`), each by its kind, so no
  Go names a word and another module needs its `.tpm` alone
  (`TestDeclaredKeywordsOfAnotherModule`):

  | declared | read as |
  |---|---|
  | `:keyword(TERMEXPR)` | `term: PLUGEXPR term` at the level of `=`, so its operand is all that binds tighter than a comma: `await $f + 1, 2` is `(await($f + 1), 2)`. Right before a `(` it is `FUNC1`, whose operand is the parentheses alone: `await($f) + 1` is `(await($f)) + 1` (`TestDeclaredKeywordGrouping`, against perl's own ops) |
  | `:statement(ANONSUB)` | `barestmt: PLUGSTMT startanonsub subbody`, a statement ending at its block |
  | `:sublike(PREFIX)` | no token: the sub after it is the sub the file would declare without it, but that its parentheses are a signature whatever the feature. `Stream.Declared` tells a reader of the sub that a prefix stands before it. Before anything else the word has no terminal, so the file is refused there |

  Where nothing declares the word before it and `indirect` is on, a declared
  keyword is the class of an indirect object, as any word is: `foo async sub
  { 1 };` is `'async'->foo(sub { 1 })`. `lex.Map` cannot see what is declared,
  so a prefix keyword there is a point the fix-up decides (`Point.Prefix`), and
  the token map gives it its token once it is a class
  (`TestDeclaredKeywordVerdicts`).

  A word of any other kind stays a plain word (`load`'s `keywordKind`). So
  does a declared word where toke.c forces a name or finds a string: after
  `->`, `&`, `sub`, `sort` or a loop exit, before `=>` on its line, and alone
  in a subscript's braces. perl tries a keyword before any sub of its name,
  so a declared word is never a call. What the module's own code refuses
  (`await` outside an async sub, or in a `map`'s block) is accepted: no
  declaration says it.

### Cross-checks against perlop and perly.y

- `TestLevelDifferences` compares each precedence level with the level
  table of `docs/specs/perl-parser/04-expressions.md`, and holds each
  difference to `grammar/testdata/level-differences.txt`.
- `TestCORESyncWithPerly` and `TestCORESyncWithPerl` report each operator
  whose `perly.y` terminal or level differs from `CORE.tpm`'s derivation, and
  each expression perl 5.42.0 groups otherwise than `CORE.tpm`'s order
  predicts, against `grammar/testdata/sync-differences.txt`. Their `perly.y`
  side is test data (`grammar/testdata/perly/precedence.txt`,
  `operator-terminals.txt`), not the committed grammar.

`docs/specs/perl-parser/04-expressions.md` is read,
never changed. Neither side of a difference list is edited to shorten it.

## The precedence constraint

Recognition judges precedence: `recognize.New` refuses `$a <=> $b <=> $c;`,
`1 .. 2 .. 3;` and `print $fh [];` in the chart, where
`recognize.NewNoPrecedence` accepts them. `forest/precedence.go` keeps the same
judgement as a pass over a built forest, `Constrain`, and the reference by
parser state, `ConstrainReference`; the differentials hold production's
forest to them.

- **The parser states are bison's**: the LALR(1) lookaheads propagated over
  the LR(0) automaton to a fixed point, which equal bison's report on every
  toy.
- **The perly.y referee.** `offline/referee/` builds two bison parsers of
  the pinned `perly.y`, with and without precedence, and generates one
  sentence per bison (rule, token) resolution, kept where they disagree.
  `TestPrecedenceReferee` judges each committed sentence
  (`testdata/precedence/sentences.txt`) and holds the chart's verdict and
  grouping to bison's.
- **The toy referees.** `offline/referee/toys/` builds the toy grammars,
  whose fixtures are `testdata/precedence/toys/`.
- **The forest-equality differential.** `TestForestEqualityPerlGit` and its
  in-tree kin compare production's forest with the reference pipeline's as a
  superset: a missing or reordered reference node, or a differing verdict,
  fails; an extra alternative is a cost, counted in `readings-total`.

The refused rules leave the tables' FIRST sets and nullability as they are,
which is exact because each of the four begins with its own left-hand side.

`TestFeasibility*` and the set-1626 observers check the assumptions the judged
recognizer rests on: `prectab.Feasible`'s counters read 0 on `perly.y`, and no
input reaches set 1626 (`{HASHBRACK PERLY_BRACE_OPEN}`) after a completed
`indirob ::= scalar` (`cmd/ratchet/testdata/set1626-inputs.txt` holds the
constructed inputs), on linear lattices and on branching ones. At a fork the
lookahead is the union of the sets leaving the node, and a branched `{`'s
union is set 1626's terminals: the plain lex's set 1626 beside the block
reading's `{PERLY_BRACE_OPEN}`. `TestSet1626UnreachedOnBranchingLattices`
observes every T1 file with a branch point, the constructed inputs and
branched `{`s, and `make chart-precedence-reference` every perl.git file with
one. Reaching set 1626 is a design §7 stop that goes to perigrin.

## The generated tables

`make chart-tables` runs `grammar/cmd/gen`, which builds the tables of the
grammar generated from `CORE.tpm` and writes them to
`grammar/testdata/tables/`:

- **The committed derivation**, `derivation.json`: perly's token classes
  before the rest are derived from them, its levels, each rule's `%prec` and
  the rules refused by precedence, keyed by terminal or rule name, never by
  symbol id. `grammar.Committed` is `perly.go`'s rules with it, and so is the
  `.tpm` reader's grammar, so reading a `.tpm` file never runs the generator.
  `TestCommittedDerivationFixedPoint` holds it to `tpm.FixedPoint`. A
  `CORE.tpm` edit the committed derivation cannot read needs what it reads
  regenerated first.
- **The embedded tables**: `tables.gob`, `judged.gob`, `tpm-tables.gob` and
  `tpm-judged.gob`, each `encoding/gob`, deflated, under the SHA-256 of what
  follows it. A missing, truncated or corrupt file fails its load naming the
  file, and nothing is built in its place. `TestEmbeddedTablesMatchBuild` and
  its kin hold each to a fresh build, so a change to `CORE.tpm` or to the
  grammar needs `make chart-tables` or `make test` fails.
- **The shipped `.tpm` files' facts**: `tpm-facts.gob`, sealed the same way and
  written by the same command. `tpm.DeclaredFacts` takes a file's facts from it
  where the SHA-256 of the file's text is there, so start-up reads no `.tpm`
  and loads no `.tpm` grammar; another text, a project's own `.tpm` or an
  edited one, is read by `tpm.ReadFacts`. Each file's facts are unsealed when
  asked for. `TestEmbeddedCoreMatchesTpm` holds them to a
  fresh reading of every shipped file.
- **The text tables**, which the ratchet's `tables-drift` reads, and
  `TestGeneratedTablesMatchCommitted` holds byte for byte to the generator,
  apart from the lines `grammar/testdata/generated-differences.txt` lists.
  The output depends only on the grammar's rule order, so regenerating it is
  byte-identical.

The generator refuses an inconsistent grammar (`grammar/refuse.go`): it prints
every offence to stderr, writes no table and exits 1. The offences are a rule
without a citation or with one outside the reference list; a class literal the
lexer does not lex to the class's kind and text; a class naming a terminal no
rule uses, or a nonterminal; a terminal no class admits, but the `GRAM*`
selectors; an unreachable or unproductive
nonterminal; and a precedence token nothing uses.

The tables are the split LR(0) automaton with nullable closure, Aycock and
Horspool's ε-DFA:

- A sequence rule is expanded first: `X ::= Y*` becomes `X ::=` and
  `X ::= X Y`, and `X ::= Y+` becomes `X ::= Y` and `X ::= X Y`.
- A **kernel** state holds the items a transition reached. A **predicted**
  state holds the items a kernel state predicts. Both are closed under dot
  advancement past nullable symbols.
- An Earley item's origin is its kernel's origin in a kernel state, and the
  current position in a predicted state.
- **The start state is state 0**, the start symbol's predicted state. The
  grammar has no augmented start rule, so the recognizer **accepts** when the
  last Earley set holds a complete item of one of the start symbol's rules
  whose origin is 0, meaning the item's rule appears in the reduce list of a
  state in that set.

Every line is space-separated numbers and names:

- **`symbols.txt`**: `<id> <kind> <name>`, where kind is `terminal`,
  `nonterminal` or `nullable` (a nonterminal that derives the empty string).
  The nonterminals come first, in order of their first rule, then the
  terminals in name order.
- **`rules.txt`**: `<id> <LHS> ::= <RHS>`, with sequences expanded. An empty
  RHS is an empty alternative.
- **`items.txt`**: `<id> <rule> <dot>`, the integer core items, rule by rule
  and dot by dot.
- **`states.txt`**: `start <symbol>`, then one line per state:
  `<id> kernel|predicted <ε-state> items <item ids> reduce <rule ids>`. The
  ε-state is a kernel state's predicted state, or `-1`. The reduce list holds
  the rules of the state's complete items.
- **`transitions.txt`**: one line per state, `<id> <symbol>:<target> ...`,
  in symbol order. The target is always a kernel state.
- **`expected.txt`**: one line per state, `<id> <terminal ids>`, the
  terminals after a dot in the state's items, in symbol order.
- **`leo.txt`**: one line per Leo item, `<id> <item>`. A Leo item is a
  state's one item awaiting some nonterminal B, with B its rule's last
  symbol and deriving the rule's own LHS at its right edge (`S ::= A . S`).
  Other items in the state do not matter, so `S ::= A . S` is a Leo item
  beside `S ::= A .`. The right edge reaches past trailing nullables, but an
  item with anything after B is not a Leo item: what follows B could still
  read a token, and the memo skips the item that would read it. This is
  necessary, not sufficient: the recognizer also requires the whole Earley
  set to hold one item awaiting B.
- **`tokens.txt`**: the compiled token table (`TokenTable.Text`). First
  `set <id> <terminal ids>`, one line per terminal set, set 0 the empty set;
  then the table's nodes, children before parents, each shared node once:
  `node <n> leaf set <id>`, or `node <n> part <part> otherwise <n>` followed
  by one `  <value> -> <n>` line per value that leads elsewhere. A part is
  0 kind, 1 text, 2 `OpensBlock`, 3 `TermFollows`, 4 prefix, 5–7 the
  classes of the second and first previous and the next token, 8 whether a
  sub's name follows, 9 `Global`, 10 `LineColon` and 11 `Blanks`; a text is
  printed quoted and a neighbour class as its fields. Last, `root <n>`.

These are separate files so that `states.txt` stays under the
check-added-large-files limit.

## The corpora

- **In-tree:** `testdata/std5k.pl`, `internal/psc/testdata/latency/edit5k.pl`
  and the Guacamole corpus, `testdata/guacamole/`: every `parses` and
  `parsent` argument of Guacamole's own suite, one case per unique text, each
  `preamble.pl` followed by Guacamole's bytes unchanged. `stubs/` supplies the
  modules the cases `use`; `extract.pl` regenerates the directory from a
  Guacamole checkout and `PROVENANCE` names the revision and command.
- **T1:** `testdata/perlonjava/unit` at the repository root
  (`testdata/perlonjava/README.md`); `T1_CORPUS` overrides it.
- **perl.git `t/`:** every `.t` file under `$PERL5_CORPUS/t` (default
  `/opt/corpora/perl5`), which must be clean and at the pinned commit. Files
  are named `perlgit/<path under t/>`.

Which files perl accepts is read from the committed labels, never by running
perl.

The ratchet's corpus roots are each corpus's invocation `@INC` as perl had it
when the labels and oracle facts were recorded (`offline/label.sh`,
`offline/oracle-facts.sh`, the pinned perl 5.45.0 at 94e50866), in perl's
order, and the chart's loader searches nothing else: no `-I`; then
`PERL5LIB` as each facts file's header names it, `testdata/guacamole/stubs`
for in-tree files (against the repository root, their working directory) and
nothing for T1 or perl.git `t/`; then that perl's default, its built-in
directories, which the loader does not know (perigrin, 2026-12-14: "We
shouldn't depend on Perl being installed … but should replicate it's
behavior"), so a module missed there is a loader gap until a file replaces
`@INC`. Neither a file's own directory nor a project `lib` is a root. A
corpus whose recording invocation the ratchet does not know fails it, naming
the corpus.

## Running it

| Command | What it does |
|---|---|
| `make test` | the whole suite, then `make chart-absence-reference` |
| `make chart-ratchet` | the ratchet; exits non-zero on a regression or an error |
| `go run ./internal/chart/cmd/ratchet skip-tdt` | the ratchet without the five `tdt-*` keys, as CI runs it |
| `go run ./internal/chart/cmd/ratchet oracle` | the per-site grading alone, one line per subject and corpus |
| `make chart-tables` | regenerates `grammar/testdata/tables/` |
| `make chart-absence-reference` | the tdt absence claims, each judged with a table of its own over every corpus file |
| `make chart-precedence-reference` | the precedence and forest-equality checks over perl.git `t/` |
| `make fuzz-chart-recognize` | the recognizer's fuzz target; `FUZZTIME=10000x` for a short run |
| `sh internal/chart/offline/g7.sh` | start-up and one module's parse, timed from exec by `cmd/g7/` |
| `sh internal/chart/offline/chalk-accept.sh` | G1's count of chalk's `lib/` and `script/` files the chart accepts, from chalk's root with `-Ilib`, by `cmd/chalkaccept/` |

Tests that rewrite a committed file take a flag:
`-chart.update-convergence-edits` (writes a convergence-edit list for the
first time only; a committed list is never redrawn),
`-chart.update-rendering`, `-chart.update-std5k`, `-grammar.update-golden`,
`-recognize.update-set-digest`, `-forest.update-forest-digest` and
`-forest.update-resolved-digest`. `-forest.readings-rate` logs each corpus's
collapsed statements.

## The `make chart-ratchet` output contract

`make chart-ratchet` runs `cmd/ratchet`, which reads the working tree, the
aligned `-DT` pairs (`TDT_FIXTURES`, default `/var/tmp/pvm-chart-tdt`) and
perl.git `t/` (`PERL5_CORPUS`). It reads no commit, no chain and no network.

- **Line form.** `make -s chart-ratchet` prints one line per key on stdout,
  `chart-ratchet: <key> <value>`, every key once, in the order of the table
  below, and nothing else there. Diagnostics go to stderr.
- **`na`.** A key nothing measures prints `na`. A key whose baseline is `na`
  and that prints a number fails with "baseline still na; take a baseline",
  and a number may not become `na`.
- **Exit rule.** It exits 1 on a regression against
  `testdata/ratchet/baseline.txt`, naming the key, the baseline and the value
  on stderr, and 2 on an error: a measurement that cannot be taken, a missing
  corpus, label, fixture or facts file, a generator refusal, a perl.git tree
  that is missing, not clean or not at the pinned commit, or a baseline that
  is malformed, names a key the ratchet does not print, or omits one. Through
  `make` both read as `make`'s exit 2, so only the stderr text tells them
  apart. `TestCommittedBaselineMatchesKeys` holds the baseline to exactly the
  keys the ratchet prints.
- **Taking a baseline** after an intended change:
  `go run ./internal/chart/cmd/ratchet > /tmp/baseline.txt`, move it over
  `internal/chart/testdata/ratchet/baseline.txt` and review the diff.
- **Mainline.** `make test` never runs the ratchet. Its CI job,
  `.github/workflows/chart-ratchet.yml`, runs on changes under
  `internal/chart/**`, `internal/lexer/**` and the workflow, is advisory, and
  runs `skip-tdt`, since CI has no `-DT` fixtures: the `tdt-*` keys print
  `na` and are left out of the comparison. Without `skip-tdt`, missing
  fixtures are an error.
- **Cost.** A run is long; corpus-wide sweeps and benchmarks
  belong here, never in `make test`. After every key it runs the benchmark
  bodies (`BenchLex`, `BenchRecognize`, `BenchExpected`, `BenchForest`),
  printing one stderr line each; they are not keys.

### The rules

- **May not rise:** `tables-drift`, `leo-disagree`, `ledger-gaps`,
  `perl-accepted-chart-refused`, `chart-accepted-syntax-refused`, `lex-unmapped`,
  `oracle-wrong`, `precedence-disagree`, `precedence-uncovered-unlisted`,
  `collapse-over-limit`.
- **May not fall:** `tdt-aligned`, `precedence-covered`.
- **From the port's completion**, read from the same run's `ledger-gaps`
  being 0: `tdt-mismatch`, `tdt-unseen-unlisted` and `tdt-unaligned-unlisted`
  must be 0; `terminals-per-token` and `tdt-unseen` may not rise; and the
  files `lex-unmapped` counts must equal `testdata/lex-unmapped-known.txt` as
  `(path, first unmapped byte)` pairs.
- **Timing** keys (`lex-overhead*`, `speed-over-goparser-*`, `speed-stage-*`,
  `alloc-per-token-*`, `gc-cpu-share-*`) are never compared with the
  baseline. `lex-overhead` fails absolutely when it prints a number above
  1.3.
- **Reported** only: every other key.

The chart's verdict is the whole pipeline's: a file is accepted when
`forest.Parse` accepts it under the scope its loader builds, so a precedence or
scope refusal is the chart's refusal. The verdict keys read perl's committed labels; a corpus file
with no label is an error. Refusal counts leave out the files on both lexer
lists (below).

| Key | Meaning | Rule |
|---|---|---|
| `tables-drift` | committed tables differing from what `make chart-tables` writes | may not rise |
| `leo-disagree` | files where Leo on and off differ in acceptance or `Expected` at any position | may not rise |
| `ledger-gaps` | reference alternatives with no ledger mark, plus grammar citations not in the ledger | may not rise |
| `perl-accepted-chart-refused` | files of the perl-accepted population the chart refuses | may not rise |
| `chart-accepted-syntax-refused` | files perl refuses in the categories grammar, precedence and scope that the chart accepts | may not rise |
| `lex-unmapped` | files with a token the chart's table leaves unmapped | may not rise; known list from completion |
| `tdt-aligned` | tokens aligned with perl's `-DT` | may not fall |
| `tdt-mismatch` | aligned tokens whose terminal set misses perl's | 0 from completion |
| `tdt-unseen` | table pairs perl's `-DT` never shows | may not rise from completion |
| `terminals-per-token` | terminals per mapped token, over the un-narrowed tokens' committed sets | may not rise from completion |
| `tdt-unseen-unlisted` | `tdt-unseen` pairs not on the reviewed list | 0 from completion |
| `tdt-unaligned-unlisted` | unaligned tokens outside a reviewed fitting family | 0 from completion |
| `lex-overhead` | chart/lex time over `lex.Tokenize` time (`lexer.Tokenize` on a file with no byte order mark), long-lived, the larger of the `std5k.pl` and `edit5k.pl` figures, each pass lexing its buffer 25 times | timing; ≤ 1.3 absolutely |
| `lex-overhead-std5k` | the same on `std5k.pl` alone | timing |
| `lex-overhead-aggregate` | the same over the aggregate | timing |
| `lex-overhead-ondemand` | the lexing `forest.Parse` runs (`lex.LexChoices`, then `Path` with nothing decided) over `lex.Tokenize`, over the aggregate | timing |
| `speed-over-goparser-std5k-longlived` | the chart's pipeline on `std5k.pl`, 25 times a pass, long-lived, over Go's own parser on its fixed file ("The speed protocol") | timing |
| `speed-over-goparser-aggregate-longlived` | the same over the aggregate | timing |
| `speed-over-goparser-aggregate-perfile` | the same with a fresh recognizer per file, over tables already loaded | timing |
| `speed-stage-lex-over-goparser-aggregate-longlived` | the lexing `forest.Parse` runs (as `lex-overhead-ondemand`'s) and narrowing alone over Go's parser, over the aggregate | timing |
| `speed-stage-recognize-over-goparser-aggregate-longlived` | recognition alone, on lattices prepared outside the timed span | timing |
| `speed-stage-forest-over-goparser-aggregate-longlived` | `forest.Build` alone, from charts prepared outside the span | timing |
| `speed-stage-resolve-over-goparser-aggregate-longlived` | `forest.Resolve` alone, on a fresh copy per pass of each file's forest | timing |
| `speed-stage-readings-over-goparser-aggregate-longlived` | the readings count alone, on a fresh copy per pass of each resolved forest | timing |
| `alloc-per-token-chart` | the pipeline's heap allocations per lexer token, cold, over the aggregate | timing |
| `alloc-per-token-recognize` | the same for recognition alone, one long-lived pass | timing |
| `alloc-per-token-forest` | the same for `forest.Build` alone | timing |
| `gc-cpu-share-chart` | the collector's share of CPU time around one long-lived pass of lex, recognition and `forest.Build`; 0 to 1 | timing |
| `items-per-token` | Earley items per token, over files recognition accepts | reported |
| `set-reuse` | share of positions whose Earley set was already interned, a fresh recognizer per file | reported |
| `ledger-excluded` | ledger alternatives marked excluded | reported |
| `perl-accepted-population` | files perl accepts, less both lexer lists | reported |
| `perl-accepted-recognized` | share of that population the chart accepts | reported |
| `chart-accepted-perl-refused` | files the chart accepts and perl refuses | reported |
| `loader-refused-unlisted` | modules the loader refuses that `refused-modules.txt` does not list | reported |
| `oracle-wrong` | the chart's WRONG sites over every oracle-graded file, under its own scope | may not rise |
| `oracle-exact-chart` | the chart's EXACT sites over the same | reported |
| `precedence-disagree` | kept referee sentences whose chart verdict or grouping differs from bison's | may not rise |
| `precedence-covered` | bison (rule, token) resolutions a kept sentence covers | may not fall |
| `precedence-uncovered-unlisted` | resolutions no kept sentence covers and no reviewed list holds | may not rise |
| `readings-collapsed` | statements above 2^10 readings, over every corpus | reported |
| `readings-total` | each statement's readings, a collapsed one counted once, saturating | reported |
| `collapse-over-limit` | corpora where more than 1%, and at least 5, of the statements collapse | may not rise |
| `perl-accepted-population-perlgit` | perl.git `t/` files in the perl-accepted population | reported |

### The speed protocol

Every timing ratio comes from one protocol in `cmd/ratchet/speed.go`, code
over injected sides, a clock and a collector, so it is tested on fake
timings.

- **Alternation.** The chart side and the reference side are timed in alternating passes in one
  process. Each pass covers every file of its set once. A GC is forced before
  each pass, outside the timed span.
- **The reference** is a clock: a slow machine slows both sides, so the ratio
  holds. The `lex-overhead*` keys, which ask what the chart adds to the lexer,
  divide by `lex.Tokenize` on the same files. The `speed-*` keys divide by Go's
  own parser, `go/parser`, reading `net/http/server.go` of the Go toolchain
  that runs the ratchet, 100 times a pass, because no change of ours moves it.
  It reads another language, so a figure only means something beside an
  earlier one. A new Go version can change that parser or that file: retake
  the baseline with it.
- **A measurement** is 2 warm-up pairs then 9 timed pairs; its ratio is the
  median of the 9 per-pair ratios, with min and max on stderr. A figure is
  the median of three measurements.
- **Lifetimes.** Long-lived: one recognizer per pass, reused across its files.
  Per-file: a fresh one per file. The lexer holds no state between files, so its
  two coincide, and so do those of Go's parser.
- **A quiet machine only.** Before `lex-overhead` is measured the ratchet
  reads the 1-minute load average from `/proc/loadavg`; above the CPU count
  it measures nothing and exits 2 with `machine too busy to measure`. An
  unreadable load is an error, so off Linux the ratchet fails here.
- **The chart side is the pipeline**, `forest.ParseWith`, each file under
  scope facts obtained before any timed span, so neither side is charged for
  loading modules. Each stage key times its own stage against Go's parser on inputs
  prepared outside the span; resolve and the readings count get a fresh
  forest copy per pass through `Protocol.Prepare`.
- **The aggregate** is the timed set less `std5k.pl`, `edit5k.pl`, T1's
  `code_too_large.t` (whose share is near the limit that follows) and any
  file whose lexing alone is more than 10% of the lexer's time over the whole
  population. Each excluded file is printed on stderr.

## Grading against perl: `forest/facts.go` and `cmd/ratchet/oracle.go`

`forest.SubjectFacts` answers `parseoracle`'s subject questions from the
forest `forest.Parse` leaves: `ok`, the prototypes resolve saw and one call
site per decision at an oracle marker. A site every reading holds is decided;
one only some readings hold is `Unresolved`, never a guess.

A site stands at a byte, the start of its token's span in the forest
(`Forest.Spans`), never at a token index. The facts are read from the path
`Parse` decides, so a decision that lexes more or fewer tokens than the plain
lex moves no site after it.

`gradeOracle` grades the chart per site against perl's committed facts
(`testdata/oracle/`), over `in-tree.txt`, `t1.txt` and `perlgit.txt`:

- **EXACT**: the subject decided the marker in the site's statement.
- **WIDER**: it marked the statement `Unresolved` for that marker instead.
- **WRONG**: it committed to the statement with no such site and no hedge.
- **no-answer**: it refused the file, or reported no site of the marker's
  kind anywhere in it.

A site is pooled at its top-level statement. The chart is graded under its own
scope. `go run
./internal/chart/cmd/ratchet oracle` prints
`oracle-grade: <subject> <corpus> exact <n> wider <n> wrong <n> no-answer <n>`
lines, the same per marker, and each WRONG site on stderr.

## Branch points

A branch point is a user word where the readings toke.c can give it, by what
the word is declared as, lex the bytes after it differently.
`go run ./internal/chart/offline/census` counts them over T1, perl.git `t/` and
chalk (`$CHALK_DIR`, default `/home/user/perigrin/chalk`, at the commit
`testdata/m1a/g7-module.txt` records). It lexes each file with
`internal/lexer`'s opt-in branching mode, which reads one word at a time as a
value, as a list or unary operator, as a block-taking sub or as an indirect
object's method, and follows each reading until it rejoins the plain lex with
the lexer's state and the tokens its scanners read behind the cursor equal.
For each point it asks perl 5.42.0, at the start of the statement holding
the point, which declaration is in force, and it times recognition of the linear lattice against the branched
one. Its data lives under `testdata/branching/`: `constructs.txt`, perl's
reading of each construct after a word under each declaration, a row
`branched` only where its readings lex its minimal case to different tokens
and `same segmentation` where they lex it alike, which
`TestBranchConstructDispositionsLex` holds; `census.txt`,
the counts, branch lengths, nesting, the words inside a reading that lex
otherwise on demand (`in-reading`), unrejoined branches and cost; and
`points/`, one file per corpus listing each point with perl's segmentation
beside it.

Every declaration in `internal/chart` that reads a stream, a lattice or a
forest's spans as linear (it names `*lex.Stream`, calls `lex.Linear`, calls or
holds a `lex` function that makes a stream, indexes, slices, ranges over or
takes `len` of `.Tokens`, indexes `.Raw`, indexes by a node's `.From` or
`.To`, or reads `.Spans`) is listed in
`testdata/branching/linear-readers.txt` with the test that pins it on a
branching lattice, or `unreachable:` and why no branching lattice reaches it.
`TestLinearReadersListed` holds the list to the code both ways: a reader not
listed, a listed one that no longer reads linearly, and a named test that does
not exist each fail it. The scan finds where a stream or a position enters a
declaration, not every declaration it is passed on to. Each reader is
pinned, or gives a reason of its own, such as lexing a file itself into one
stream. The loader's readers (`load/`) read the
decided path, one linear stream, by token index, so no branching lattice
reaches them. No reason may rest on `forest.Parse` lexing linearly: a line
marked `unreachable(linear-parse):` fails
`TestLinearParseReasonsWhileParseLinear` while `forest.Parse` or the loader
decides a branch point away from the plain lex, and both do; the test holds
its probe to tell by `ParseWithOptions` with `Linear` on, which does not.

G7's start-up is measured with the decision on, the default `cmd/g7` passes
and reports as `branching=on`. G7's module has no candidate word and is
lexed in plain mode, at the plain lex's cost; a file with a candidate word
pays the pre-check and the on-demand lex, and a file with points a parse of
the file for each decision that changes its path (`TestFixupDenseFileCost`).

## The lexer lists

Two lists name the files a lexer defect takes out of the refusal counts:
`testdata/lex-unmapped-known.txt`, for a token the chart's table leaves
unmapped, and `testdata/lexer-defects.txt`, for a token that is mapped but
wrong. `testdata/tdt/lexer-rooted.txt` skips single tokens from the width
check instead, so a file the chart recognizes keeps its place in the
population. Each non-blank line is `<path> <byte> <issue ref>`:

- **path** names a corpus file: repository-relative for an in-tree file,
  `T1/<name>.t` for a T1 file, `perlgit/<path under t/>` for a perl.git one.
- **byte** is a decimal offset inside that file: the first unmapped byte, or
  the first byte of the wrong token.
- **issue ref** is a prefix of the lexer issue's git-zhi uuid of at least two
  whole segments, long enough to name one issue.

`TestLexerLists` checks each entry's form, that its path is a corpus file and
that its byte lies inside it. It never calls `git zhi`. A lexer defect is listed here,
never worked around in the chart.

`testdata/m1a/lexer-hand-kept-tables.txt` lists where five of
`internal/lexer`'s hand-kept tables (`niladic`, `unidor`, `xterm`,
`blockTaking`, `handleTakers`) differ from the facts `CORE.tpm` states, and
`TestLexerHandKeptTablesAgainstCORE` holds it to both.

## Test data

Under `testdata/`:

- `t1corpus.pin`: the PerlOnJava revision T1 is copied from.
- `perl-verdicts.txt`: sources perl 5.42.0 judged, with the operator sites and
  grouping it read, and where the chart differs.
- `labels/`: the pinned perl's `perl -c` verdict on every corpus file, with a
  reviewed category for each refusal (`offline/label.sh`).
- `oracle/`: the pinned perl's parse facts over the oracle-graded corpora
  (`offline/oracle-facts.sh`).
- `guacamole/`: the Guacamole corpus (above).
- `std5k.pl`: the 5,000-line latency buffer.
- `convergence-edits.jsonl`, `convergence-edits-guacamole.jsonl`: fixed
  single-statement edits to `std5k.pl` and to Guacamole's multi-statement
  cases, each `offset`, `removed`, `inserted` and the statement span it lies
  in. A list is never redrawn once committed.
- `port/`: each family's accepted and refused snippets, the feature-gated
  forms, and `refused-where.txt`.
- `refusals/<line>/`: for each `perly.y` alternative the chart has no rule
  for, a form it refuses and a nearby form it accepts.
- `precedence/`: the perly.y referee's fixtures: bison's conflicts and
  resolutions, the kept sentences, their rendering to source
  (`rendering.txt`), the reviewed non-round-tripping and uncovered lists, and
  the toy fixtures under `toys/`.
- `libops/declarations/`: the `.tpm` libraries the library-operator tests
  import.
- `tdt/`: `sample.tdt`, an aligned `-DT` sample; `unseen-reviewed.txt`, each
  table pair toke.c never produces over the corpora, under its reason;
  `fitting-families.txt`; `lexer-rooted.txt`; `overrides.txt`, a builtin a
  file overrides, which toke.c resolves as the sub; and
  `perlgit-uncaptured.txt`.
- `lex-unmapped-known.txt`, `lexer-defects.txt`: the lexer lists.
- `ratchet/`: `baseline.txt`, the committed baseline, and `checkpoint3.txt`,
  recorded ratchet runs, each under its commit, load and core count.
- `m1a/`: the loader's records: `testdata/m1a/refused-modules.txt`,
  `testdata/m1a/skipped-begin.txt`, `testdata/m1a/lexer-hand-kept-tables.txt`,
  and the timing of `cmd/g7/`: its module, closure rule and timings
  (`testdata/m1a/g7-module.txt`, `testdata/m1a/g7-closure.pl`,
  `testdata/m1a/g7-timings.txt`).
- `branching/`: the branch-point census and the linear-readers list (above).
- `criteria-lint/`: the criteria lint's fixtures.
- `defect-yield/`, `defect-yield.txt`: Perl sources recorded by filed parser
  defects, one file each, and the list indexing them.

Beside the packages:

- `grammar/testdata/`: the tables, the `perly.y` reference list, ledger and
  oracle under `perly/`, the golden toy tables under `golden/`, `perl-levels.txt`
  and the reviewed difference lists.
- `recognize/testdata/`: the set-identity goldens and the fuzz seeds.
- `forest/testdata/`: the forest-identity goldens and the oracle subject's
  samples under `subject/`.
- `tpm/testdata/refused.txt`: the `.tpm` inputs the reader refuses.
- `cmd/ratchet/testdata/`: the set-1626 observer's inputs and the grading
  tests' samples under `oracle/`.
- `offline/testdata/`, `offline/referee/testdata/`: the `-DT` capture's
  samples and the referee's cases.
