# M1b measurement: chart readings and multi-reading sites

Worktree: origin/pu @ 31a74534 (detached, removed afterwards). Program: a throwaway `internal/chart/cmd/m1bmeasure` (had to live inside the module to import `internal/`); its source was deleted with the worktree, only the built binary `m1b` is kept here. Per-input rows:
`per_input.tsv`; raw JSONL: `out_*.jsonl`; aggregation: `agg.py`.

## Method (all of it measured, none inferred)

* Parse: `forest.Parse(tab, src, scope)` with `tab = recognize.Embedded()`; scope from `load.Load(src, dirs...)`
  converted exactly as `internal/chart/cmd/ratchet/scope.go` `chartScope` does (the chart's scope, not RD's).
  `dirs` = the input's own directory, plus `chalk/lib` for chalk. psc's own `PERL5LIB` roots were not replicated
  (inline/privlib/T1 inputs therefore see only the embedded declarations, which can raise the BAREWORD/FUNC0SUB
  counts below for files that `use` modules).
* Refused outright = `forest.Parse` returned a Refusal (reason shown: grammar / scope / precedence / lex-unmapped).
* Readings: `Forest.Readings` (the ratchet's `readings-total` basis, summed per accepted file; a statement above 2^10 collapses to 1) is
  `stmt_total` in `per_input.tsv`. I also computed `readings_root`, the derivation count of the whole file
  (product over independent sites, saturating uint64). Over all 3285 accepted inputs,
  `sites > 0` iff `readings_root > 1` held with 0 exceptions, so the two views agree.
* Site: the forest has no notion of "smallest span where readings differ". I used the packed node: a node (symbol node or
  rule-position node) reachable from the root through live alternatives (count > 0) that has at least two live
  alternatives. Its span is [From,To) in tokens; nested ambiguities are separate sites; co-located
  ones (e.g. `sub f` is both a `subname` site and, for some subs, a `barestmt` site) are counted separately.
  A node whose only multiplicity comes from a child is not a site. Chosen because it is the local branch point,
  independent of how many readings multiply out above it.
* `lower` refusing "every site where the forest holds more than one reading" is therefore: files with sites >= 1.

## Inputs (where they came from)

| source | how found | count |
|---|---|--:|
| `conformance/mdtest/*.md` (67 topic files; the 14 `conformance/NN_tier/` dirs hold only a README) | `conformance.AllCases` source extraction; 267 expect `parses`, 3 expect `parsent` | 270 cases |
| `internal/psc/testdata/**/*.pl,*.pm` (28 .pl + 1 .pm, incl. `latency/edit5k.pl`) | files on disk | 29 |
| `test/e2e/testdata/check/*.pl` (psc_check_test.go) | files on disk | 11 |
| Perl strings reaching `lower.Lower` while running `go test ./internal/lower ./internal/psc` (both pass) | temporary hook in `lower.Lower` writing the root's source, deduped by sha1 | 3,260 unique (3,231 not already one of the files/cases above); see split below |
| T1 files named in `internal/psc/testdata/t1compiled.txt` | read by `diagcorpus_test.go` only when `PERL5_CORPUS` is set; measured from `testdata/perlonjava/unit` | 917 |
| chalk `lib/` | `/home/user/perigrin/chalk/lib`, all 224 `.pm` | 224 |

The inline capture is dynamic, so it is exactly what the tests feed `Lower`, including (a) 1,454 files of perl 5.42.0's privlib
that `TestPSCCheckLibBaseline` walks (this machine's perl, so host-dependent), and (b) ~1,700 "other psc" strings,
most of them mid-edit variants of a few base sources made by the incremental/didchange/repair tests (hence the 1,374 grammar refusals: they are deliberately broken buffers, e.g. `my $e = (;`). The count of distinct *fixtures* is much smaller than 3,260; I did not cluster them.
Not captured: strings psc tests parse but never lower, and `test/e2e` beyond the 11 files (those tests were not run).
`make test` was not run.

## Summary table

| population | inputs | 0 sites | >=1 site | refused outright | total sites |
|---|--:|--:|--:|--:|--:|
| conformance corpus (270 cases: 267 parses + 3 parsent) | 270 | 215 | 52 | 3 | 110 |
| psc testdata files | 29 | 10 | 19 | 0 | 543 |
| e2e check files | 11 | 8 | 3 | 0 | 5 |
| **static subtotal** | 310 | 233 | 74 | 3 | 658 |
| inline: internal/lower tests | 55 | 16 | 10 | 29 | 46 |
| inline: psc privlib walk (host perl 5.42.0) | 1454 | 772 | 668 | 14 | 21970 |
| inline: other internal/psc tests | 1722 | 243 | 105 | 1374 | 26135 |
| **inline subtotal** | 3231 | 1031 | 783 | 1417 | 48151 |
| T1 (conditional on PERL5_CORPUS) | 917 | 291 | 620 | 6 | 4729 |
| **chalk lib/** | 224 | 61 | 163 | 0 | 2275 |

Refusals by reason: conformance 2 precedence + 1 scope (all three are the `parsent` cases, i.e. perl refuses them too); psc testdata 0; e2e 0;
inline lower 28 grammar + 1 lex-unmapped; privlib 8 grammar + 5 scope + 1 lex-unmapped; other psc 1,341 grammar + 18 lex-unmapped + 15 scope;
T1 1 grammar + 4 scope + 1 lex-unmapped; chalk 0.

Fraction of accepted inputs with >=1 site: static 74/307 (24%), privlib 668/1,440 (46%), T1 620/911 (68%), chalk 163/224 (73%).
Statements: chalk 24,112 statements, `readings-total` contribution 74,749 (111 statements collapsed); static 5,306 statements, 5,997 readings.

The dominant kind is a token-level choice (BAREWORD vs PRIVATEREF as a sub name; FUNC0SUB vs BAREWORD for an unknown word),
not a grammatical one. Excluding only the sub-declaration kinds (`subname`, and `barestmt` sub_signature/sub_traditional),
accepted inputs that still have another site: static 39/307, privlib 455/1,440, other-psc 71/348, lower 6/26, T1 475/911, chalk 95/224.

## Top 10 kinds, psc side (conformance + psc/testdata + e2e + all inline, unique)

| # | sites | files | kind (alternatives at the site) | example (file:line) |
|--:|--:|--:|---|---|
| 1 | 35151 | 826 | `subname: subname ::= BAREWORD \| subname ::= PRIVATEREF` | `slot` (007.pl:32) |
| 2 | 7267 | 487 | `barestmt: barestmt ::= bare_statement_sub_signature \| barestmt ::= bare_statement_sub_traditional` | `sub shout { return "HELLO" }` (012.pl:10) |
| 3 | 1770 | 306 | `term: term ::= BAREWORD \| term ::= FUNC0SUB \| term ::= NOAMP optlistexpr \| term ::= UNIOPSUB` | `Fixture::Block69` (edit5k.pl:5046) |
| 4 | 1617 | 245 | `indirob: indirob ::= BAREWORD \| indirob ::= PRIVATEREF` | `answer` (007.pl:25) |
| 5 | 1302 | 101 | `term: term ::= BAREWORD \| term ::= FUNC0SUB` | `TAG` (012.pl:21) |
| 6 | 776 | 152 | `anonymous: anonymous ::= KW_SUB_anon startanonsub proto subattrlist subbody \| anonymous ::= KW_SUB_anon_sig startanonsub subattrlist sigsubbody` | `sub { $_[0]->{$name} }` (01c235a42172cc:27) |
| 7 | 488 | 177 | `listop: listop ::= LSTOP indirob listexpr \| listop ::= LSTOP optlistexpr` | `print slot(), "\n"` (007.pl:34) |
| 8 | 75 | 22 | `term: term ::= NOAMP optlistexpr \| term ::= UNIOPSUB term` | `_charnames::carp "charnames::string_vianame() expects one name argument"` (0cb7d4e80d879e:70) |
| 9 | 74 | 33 | `term: term ::= listop \| term ::= termbinop` | `print +(1+2)*3` (257.pl:3) |
| 10 | 71 | 13 | `term: term ::= UNIOP term \| term ::= termbinop` | `undef *gzopen` (14ebbad8cdfd88:408) |

## Top 10 kinds, static psc inputs only (conformance + psc/testdata + e2e check; only 7 kinds exist)

| # | sites | files | kind (alternatives at the site) | example (file:line) |
|--:|--:|--:|---|---|
| 1 | 597 | 64 | `subname: subname ::= BAREWORD \| subname ::= PRIVATEREF` | `slot` (007.pl:32) |
| 2 | 45 | 34 | `listop: listop ::= LSTOP indirob listexpr \| listop ::= LSTOP optlistexpr` | `print slot(), "\n"` (007.pl:34) |
| 3 | 8 | 5 | `indirob: indirob ::= BAREWORD \| indirob ::= PRIVATEREF` | `answer` (007.pl:25) |
| 4 | 4 | 2 | `barestmt: barestmt ::= bare_statement_sub_signature \| barestmt ::= bare_statement_sub_traditional` | `sub shout { return "HELLO" }` (012.pl:10) |
| 5 | 2 | 2 | `term: term ::= BAREWORD \| term ::= FUNC0SUB` | `TAG` (012.pl:21) |
| 6 | 1 | 1 | `term: term ::= listop \| term ::= termbinop` | `print +(1+2)*3` (257.pl:3) |
| 7 | 1 | 1 | `term: term ::= BAREWORD \| term ::= FUNC0SUB \| term ::= NOAMP optlistexpr \| term ::= UNIOPSUB` | `Fixture::Block69` (edit5k.pl:5046) |

## Top kinds, T1

| # | sites | files | kind (alternatives at the site) | example (file:line) |
|--:|--:|--:|---|---|
| 1 | 1359 | 405 | `subname: subname ::= BAREWORD \| subname ::= PRIVATEREF` | `named` (anonymous_code:16) |
| 2 | 1074 | 361 | `barestmt: barestmt ::= bare_statement_sub_signature \| barestmt ::= bare_statement_sub_traditional` | `sub TIEHANDLE { $_[1] }` (anonymous_glob:17) |
| 3 | 1052 | 269 | `anonymous: anonymous ::= KW_SUB_anon startanonsub proto subattrlist subbody \| anonymous ::= KW_SUB_anon_sig startanonsub subattrlist sigsubbody` | `sub { return "This option does not take effect\n"; }` (app_cpan_failu:39) |
| 4 | 518 | 157 | `term: term ::= BAREWORD \| term ::= FUNC0SUB \| term ::= NOAMP optlistexpr \| term ::= UNIOPSUB` | `B::Deparse` (attribute_meth:11) |
| 5 | 317 | 37 | `term: term ::= BAREWORD \| term ::= FUNC0SUB` | `SEEK_END` (borrowed_fileh:31) |
| 6 | 226 | 88 | `indirob: indirob ::= BAREWORD \| indirob ::= PRIVATEREF` | `AttributeOrder::named` (anonymous_code:23) |
| 7 | 68 | 15 | `listexpr: listexpr ::= listexpr PERLY_COMMA term \| listexpr ::= term` | `is_deeply Convert::Bencode_XS::bdecode('d1:ali1e1:xe1:bi2ee'), { a => [1, 'x'], b => 2 }, ...` (convert_bencod:21) |
| 8 | 46 | 30 | `listop: listop ::= LSTOP indirob listexpr \| listop ::= LSTOP optlistexpr` | `print printable("Warning: ", @_)` (carp.t:14) |
| 9 | 21 | 10 | `term: term ::= UNIOP term \| term ::= termbinop` | `undef *named_sub` (coderef_surviv:8) |
| 10 | 14 | 5 | `term: term ::= NOAMP optlistexpr \| term ::= listop` | `is_deeply Convert::Bencode_XS::bdecode('d1:ali1e1:xe1:bi2ee'), { a => [1, 'x'], b => 2 }, ...` (convert_bencod:21) |

## Top kinds, chalk lib/ (only 8 kinds exist)

| # | sites | files | kind (alternatives at the site) | example (file:line) |
|--:|--:|--:|---|---|
| 1 | 812 | 40 | `term: term ::= BAREWORD \| term ::= FUNC0SUB \| term ::= NOAMP optlistexpr \| term ::= UNIOPSUB` | `Chalk::Bootstrap::LR0DFA` (C.pm:115) |
| 2 | 689 | 124 | `subname: subname ::= BAREWORD \| subname ::= PRIVATEREF` | `_normalize_rule` (C.pm:50) |
| 3 | 613 | 57 | `term: term ::= BAREWORD \| term ::= FUNC0SUB` | `true` (Bindings.pm:155) |
| 4 | 138 | 32 | `listop: listop ::= LSTOP indirob listexpr \| listop ::= LSTOP optlistexpr` | `return _make_var_const($factory, $1)` (Actions.pm:4146) |
| 5 | 13 | 5 | `term: term ::= UNIOP term \| term ::= termbinop` | `keys +($wants{$m} // {})->%*` (Analysis.pm:1106) |
| 6 | 5 | 3 | `term: term ::= listop \| term ::= termbinop` | `sort +($cd->{unloaded} // [])->@*` (Analysis.pm:3050) |
| 7 | 4 | 2 | `split of term ::= term ARROW CAST_STAR` | `$input_ref->$*` (Earley.pm:1636) |
| 8 | 1 | 1 | `listexpr: listexpr ::= listexpr PERLY_COMMA term \| listexpr ::= term` | `push +($_chart_rd_list[$pos][$core_id] //= [])->@*, $rd` (Earley.pm:479) |

## What is measured vs inferred

Measured: every count above (inputs, refusals, sites, readings) by running the chart over each input at 31a74534, one run each;
the inline set is what the two named test packages actually passed to `lower.Lower` in this run, on this machine's perl 5.42.0.
Inferred / not measured:
* that "lower refuses every site" equals "files with >=1 site": it follows from my site definition, not from any lower code.
* that the site definition matches the intended "smallest span where readings differ". Sites that are really the same ambiguity viewed at two nodes (e.g. an alt split plus a rule split) would be double counted; I did not check for that beyond the root_count/site cross-check.
* that a site is something `lower` could not resolve by other means (many BAREWORD/PRIVATEREF sites are probably settled by later phases or by scope psc would have had from PERL5LIB roots). Not examined.
* the number of distinct fixtures behind the 3,260 inline strings, and whether other tests (parse_command, e2e UI) would add inputs.
