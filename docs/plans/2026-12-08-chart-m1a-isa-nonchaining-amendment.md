# M1a amendment: `isa` does not chain

**Status:** accepted, 2026-12-08, at revision 1 (`98fffed4`), the fixed point of crochet:assess round 1 (`docs/assessments/chart-m1a-isa-amendment.md`).

**Amends:** `2026-12-06-chart-m1a-declarations-design.md`, accepted at `64420d21` and amended by `2026-12-08-chart-m1a-tpm-grammar-amendment.md`. It changes §5.3 only, in the sentence that lists what `CORE.tpm` does not say enough about. The replacement is in §2. Nothing else changes.

**Ruling:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under "After A4 and A5's gates, before the generator and RFC 0001 issues" (on perigrin/pvm#738 until it merges). Asked how the generator should treat `isa`, which perl does not chain, perigrin chose "Amend: per-operator nonassoc (Recommended)": `CORE.tpm` states `isa :assoc(nonassoc)`, and the generator gives a nonassoc operator its own non-chaining terminal even on a chaining level, as perly.y does with `NCRELOP`.

## 1. Why

perly.y puts `isa` in `NCRELOP`, at the relational level beside `CHRELOP` (`%left CHRELOP NCRELOP`, perly.y:167). On perl 5.42.0 with `use v5.36`:
- `$::x isa A isa B` is a syntax error;
- `$::a isa A < $::b` and `$::a < $::b isa C` are syntax errors;
- `$::a < $::b < $::c` compiles.

This is the same relation `<=>` has to `==` one level looser (`NCEQOP` beside `CHEQOP`), which §5.3 already names.

`CORE.tpm` gives `isa` `:infix(ISA) :equiv(<)`, so `isa` takes `<`'s `chained`. A generator reading that derives a chaining terminal, and the chart would read `$x isa A isa B`, which perl refuses.

A4 (01a24d84-bca2) built the exception through which `<=>`, `cmp` and `~~` state `nonassoc` inside `==`'s `chain_na` level. RD's `chainNA` (`internal/parse/operators.go`) and the chart's `tpm.Levels` hold it in the same form. That exception admits `nonassoc` only in a `chain_na` level, so `isa :assoc(nonassoc)` inside `<`'s `chained` level is refused as two associativities stated in one level. RFC 0001's "A level states it once" says the same.

## 2. What is decided

### 2.1 §5.3's list of what `CORE.tpm` lacks (amended)

The parenthesis in §5.3, "(`~~` and `<=>` are non-chaining in perl, `NCEQOP`, while `CORE.tpm` gives `EQUALITY` and `:equiv(==)` with `chain_na`; …)", now also covers `isa`. `isa` is non-chaining in perl (`NCRELOP`), while `CORE.tpm` gives `ISA` and `:equiv(<)` with `chained`. `CORE.tpm` gains `isa :assoc(nonassoc)`, under the same ruling ("Add the facts to CORE.tpm (Recommended)") and the same rule that RD's verdicts stay the same or change only where perl agrees.

### 2.2 The exception widens from `chain_na` to `chained`

A level that chains, whether `chained` or `chain_na`, may hold operators that state `nonassoc`. Each such operator:
- does not chain with itself;
- does not chain with the level's chaining operators, on either side;
- stays at the level's precedence.

This is perly.y's pairing of a chaining and a non-chaining terminal at one level, for both pairs it has: `CHEQOP` and `NCEQOP`, `CHRELOP` and `NCRELOP`. The generator derives the non-chaining terminal from `nonassoc` stated on an operator, and its chaining partner from the level's associativity. It never derives a terminal from the operator's spelling (§5.3: "No spelling-keyed map survives in the generator").

Any other pair of associativities stated in one level stays an error, as it is today.

RD and the chart's `.tpm` reader apply the widened exception in the same form, as they apply the present one.

### 2.3 RFC 0001

RFC 0001's "A level states it once" gains its exception: an operator in a chaining level may state `nonassoc`, and it then chains with nothing at that level. The RFC 0001 issue already amends that RFC, so this line goes there.

## 3. The chain

What this changes in the chain is refinement's to edit:
- the generator issue's non-chaining criterion and test cover `isa` as well as `<=>` and `~~`;
- the `CORE.tpm` edit and RD's exception go with the generator issue or ahead of it, as refinement places them;
- the RFC 0001 issue carries §2.3.

## 4. Anti-goals

- A non-chaining terminal derived from an operator's spelling.
- Admitting any pair of associativities in one level other than a chaining level with `nonassoc` operators.
- Changing `isa`'s precedence level.
