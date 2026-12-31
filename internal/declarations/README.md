# Declaration files

Each `.tpm` file here declares one Perl module's subs and their types. psc
reads it in place of the module's own source. The path follows the package
name: `Moose::Role` is `Moose/Role.tpm`. `CORE.tpm` is the builtin table, and
the source of the chart parser's generated tables: its builtin and operator
classes and its precedence (`make chart-tables`).

The files are embedded in the binary (`declarations.go`), so adding one
here ships it.

## The syntax

A `.tpm` file is written in **typed Perl**: Perl whose declarations carry
types. Typed Perl is accepted only in `.tpm` files.

```perl
package Carp;

sub croak :export (List[Str|Boolean|DualVar|Ref] @message) None;
sub carp  :export (List[Str|Boolean|DualVar|Ref] @message) Boolean;
```

- `:export` or `:export_ok` marks what a `use` imports.
- `:hint('feature say')` on a declared `import` marks a hint call that
  `import` makes on its caller's compiling scope, written as a `use` line's
  module and list: `:hint('no strict refs')` turns one off, and
  `:hint('-signatures => feature signatures')` is made only when the use
  list carries `-signatures`. The pragmas tagged are `feature`, `strict`
  and `warnings`; another core hint pragma is a loader gap. `:hint(none)`
  says the `import` sets none. Where an `import` declared here has no `:hint`,
  a `use` that calls it records a loader gap for its
  hints rather than reading them as none (perigrin's ruling "Hints a shipped
  `.tpm` cannot yet carry", 2026-12-14); a file declaring no `import` keeps
  Exporter's, which sets none.
- `:writes(none)` says that a sub leaves each argument as it was, and keeps
  no name for one. Without it, a call may write what it is given. Put it only
  on a sub whose source you read; `TestDeclaredAgainstPerl` compares each
  argument before and after a call.
- `:may_exit` says that a call may end the program, or leave the caller's code
  for good, as its arguments say. It is no type: the code after the call is
  reached. Put it only on a sub that you saw do so on perl, not on one that dies
  of a bad argument. A sub that returns `None` cannot have it.
- `:fills_package` says that a call may give subs to the package that one of its
  arguments names, or to its caller's, as `struct` does and `XSLoader::load`.
- `:prototype(...)` gives the prototype perl reports.
- The signature gives each parameter's type, and the type after it is the
  return type. `None` means the sub never returns.
- `;` stands where a definition would have its body.

The shipped files stay within the declarations subset: `sub`, `multi sub`,
`package` and `our` statements, with typed signatures, returns and
attributes. The chart (`internal/chart/tpm`) reads them with perly's grammar
extended with the declaration forms, and its fact reader refuses a file
holding any other statement whole.

[RFC 0001](../../docs/rfcs/0001-type-libraries.md) is the reference for
the syntax. Its Design sections cover:

- **Declared syntax** and **Typed Perl, in `.tpm` only**: the form of a
  declaration.
- **Type names**: the types a declaration can name, from `internal/types`.
- **What a parameter type means**: the type perl coerces the argument to.
- **Multi declarations** and **Context selects by return type**: one sub
  with several candidates.
- **Operator declarations** and **Precedence**: operators a module adds.
- **CORE.tpm: the builtin table**.
- **Core-module libraries**: how the core-module files here were ranked,
  written and held.

## Held to perl

Each core-module file states what perl 5.42 was measured to do, in comments
beside the declarations. Tests hold every file to that, running perl (psc
itself never does):

- **Prototypes:** each declared prototype equals `prototype()` for that sub
  (`Test*Prototypes` in `../chart/load/heldtoperl_test.go`).
- **Exports:** the `:export` and `:export_ok` marks equal the module's
  `@EXPORT`, `@EXPORT_OK` and `%EXPORT_TAGS` (`Test*Exports` in the same
  file).
- **Return types:** the call cases in
  [`internal/infer/testdata/oracle/`](../infer/testdata/oracle/README.md)
  are run under perl, and each observed type must be declared
  (`Test*ReturnTypes`).
- **Parameter types:** each case's arguments must fit the declared
  parameters (`TestOracleCasesFitDeclaredParameters`).
- **Every file reads cleanly:** `TestEmbeddedCoreMatchesTpm`. Each file
  also holds only declarations (`sub`, `multi sub`, `package` and `our`),
  which the chart reads with perly's grammar extended with the declaration
  forms and refuses any other statement in (`TestTPMRecognisesShippedFiles`,
  `TestTPMFactReaderRefusesNonDeclaration`, `go test ./internal/chart/tpm`).

To change a declaration, measure the behaviour with `perl -w` first, then
record the measurement in a comment beside the line.
