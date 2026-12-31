F=/tmp/claude-0/s/688227450205/scratchpad/fu
ADD="internal/flow internal/declarations internal/infer internal/chart/grammar/testdata/tables/tpm-facts.gob internal/chart/tpm/tpm_test.go" bash $F/commit-calls.sh "fix(flow): declare what perl gives for the modules' subs" "The declarations of 10 modules left out values: a False, an undef, and the empty list that
a sub returns on failure. A pair of multi subs says that one for list context. All of it was
measured on perl 5.42 and 5.44, and TestDeclaredAgainstPerl calls each declared sub.

The type of a declared call no longer hangs on the order in which its argument gets known, and
a list, a sub or a declaration that is made another's name by a refalias has any value. So has
a word that no sub is declared for yet, and a tied handle's builtin with an AUTOLOAD about."
