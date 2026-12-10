// ABOUTME: A library operator's level to the PLUGIN_* terminal toke.c's tokentype_for_plugop gives it (ruling A).
// ABOUTME: Perl's buckets: from its declared class where that is one of perl's, else by perl's <= thresholds over the order that placed it.

package grammar

// plugopLevels are perl.h's INFIX_PREC_* levels in order (perl.h:6117-6127 at 94e50866), each with the terminal
// tokentype_for_plugop gives a precedence at or below it and above the one before (toke.c:9264-9288). class is the
// level's name, which :infix(CLASS) gives it; anchor the core operator perl.h places it as, whose level in the order
// that placed the library operator stands for the threshold (none for LOW, below every core infix, or HIGH, above).
var plugopLevels = []struct{ class, anchor, terminal string }{
	{"LOW", "", "PLUGIN_LOW_OP"},                            // 10
	{"LOGICAL_OR_LOW", "or", "PLUGIN_LOGICAL_OR_LOW_OP"},    // 30, as or
	{"LOGICAL_AND_LOW", "and", "PLUGIN_LOGICAL_AND_LOW_OP"}, // 40, as and
	{"ASSIGN", "=", "PLUGIN_ASSIGN_OP"},                     // 50, as =
	{"LOGICAL_OR", "||", "PLUGIN_LOGICAL_OR_OP"},            // 70, as ||
	{"LOGICAL_AND", "&&", "PLUGIN_LOGICAL_AND_OP"},          // 80, as &&
	{"REL", "==", "PLUGIN_REL_OP"},                          // 90, just below ==
	{"ADD", "+", "PLUGIN_ADD_OP"},                           // 110, as +
	{"MUL", "*", "PLUGIN_MUL_OP"},                           // 130, as *
	{"POW", "**", "PLUGIN_POW_OP"},                          // 150, as **
	{"HIGH", "", "PLUGIN_HIGH_OP"},                          // 170
}

// LibraryLevel is a library operator's level as LibraryTerminal reads it: Class, its :infix(CLASS) ("" when placed by
// relation), Level its level in the order that placed it, and Anchors the level of each core operator PlugopAnchors
// names in that same order, by spelling, a tighter level being a greater number. The chart's loader takes the order
// from tpm.LibraryLevels.
type LibraryLevel struct {
	Class   string
	Level   int
	Anchors map[string]int
}

// PlugopAnchors are the core operators whose levels perl.h's buckets stand at, loosest first.
func PlugopAnchors() []string {
	var out []string
	for _, l := range plugopLevels {
		if l.anchor != "" {
			out = append(out, l.anchor)
		}
	}
	return out
}

// LibraryTerminal is the terminal perl reads op as: its class's where that is one of perl's, otherwise the first level
// whose anchor op's order places at or above op, by tokentype_for_plugop's <=, and HIGH above them all. An operator
// placed strictly between two anchors takes the upper one's bucket: the parity limit.
// shortcut: a class XS::Parse::Infix names but perl.h does not (EQUALITY, RELATION, ...) is placed by its level too,
// which puts RELATION, ISA and MATCHRE above REL; upgrade if perl is shown to read one at REL.
func LibraryTerminal(op LibraryLevel) string {
	for _, l := range plugopLevels {
		if op.Class == l.class {
			return l.terminal
		}
	}
	for _, l := range plugopLevels {
		if a, ok := op.Anchors[l.anchor]; ok && l.anchor != "" && op.Level <= a {
			return l.terminal
		}
	}
	return "PLUGIN_HIGH_OP"
}
