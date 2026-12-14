// ABOUTME: SCRATCH PROTOTYPE, never merged: two-way "maybe" and the loader's hint tags, for A's start measurements.
// ABOUTME: CHART_PROTO selects: "" today's lexer, "maybe2" two-way maybe alone, "tags" maybe settled by the loader's tags.

package lex

import (
	"os"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

// ProtoMode is CHART_PROTO, read once.
var ProtoMode = os.Getenv("CHART_PROTO")

// Tag is what one use's import (or one BEGIN block) does to the caller's features, as the loader tagged it: turned
// on, turned off, or may turn either way (a hint call the loader found but cannot place on every path).
type Tag struct{ On, Off, Maybe Feature }

// FeatureAll is every feature the chart reads.
const FeatureAll = featureAll

// LexHints is Lex with the loader's hint tags, keyed by the byte of the use or BEGIN token they belong to.
func LexHints(src []byte, tt *grammar.TokenTable, hints map[int]Tag) (*Stream, int) {
	return mapTokensH(src, lexer.Tokenize(src), tt, nil, false, hints)
}

// isImport is whether the use at raw[i] calls a module's import that the lexer does not read natively.
func isImport(raw []lexer.Token, i int, text string) bool {
	if text[raw[i].Start] != 'u' {
		return false
	}
	j := i + 1
	for j < len(raw) && lexer.IsTrivia(raw[j].Kind) {
		j++
	}
	if j == len(raw) || raw[j].Kind != lexer.Word {
		return false
	}
	w := text[raw[j].Start:raw[j].End]
	return w != "feature" && w != "experimental" && !quietPragmas[w]
}

func (on Features) apply(t Tag) Features {
	on.On = (on.On | t.On) &^ t.Off
	on.Maybe = (on.Maybe | t.Maybe) &^ ((t.On | t.Off) &^ t.Maybe)
	return on
}

func protoAfter(raw []lexer.Token, i int, text string, on Features, hints map[int]Tag) Features {
	if ProtoMode == "" || !isImport(raw, i, text) {
		return featuresAfter(raw, i, text, on)
	}
	return protoTag(raw[i].Start, on, hints)
}

func protoBegin(at int, on Features, hints map[int]Tag) Features {
	if ProtoMode == "" {
		return on.mayBeOn()
	}
	return protoTag(at, on, hints)
}

// protoTag is two-way maybe (every feature may turn either way), or, under tags, the loader's tag at the byte, and
// nothing where the loader has none: "Build it as if Unread brings nothing".
func protoTag(at int, on Features, hints map[int]Tag) Features {
	if ProtoMode == "maybe2" {
		on.Maybe = featureAll
		return on
	}
	if t, ok := hints[at]; ok {
		return on.apply(t)
	}
	return on
}

// FeaturesNamed is the features a feature.pm or experimental.pm name turns, a bundle's included; ok is false for a
// name the chart does not read.
func FeaturesNamed(name string) (Feature, bool) {
	if strings.HasPrefix(name, ":5.") {
		return bundle(version("v" + name[1:])), true
	}
	f, ok := featureNames[name]
	return f, ok
}

// QuotedNames are the names a quote-like or qw holds.
func QuotedNames(tok string) []string { return strings.FieldsFunc(quoted(tok), notName) }

// QuietPragma is whether the lexer reads module's import as turning no feature on.
func QuietPragma(module string) bool { return quietPragmas[module] }
