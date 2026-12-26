// ABOUTME: Exposes AnalyzeNode's rule tables and judgements to the infer_test package's tests.
// ABOUTME: It is compiled only with the tests, so the package's API does not grow.

package infer

import "tamarou.com/pvm/internal/chart/cst"

// NodeRuleKinds is each rule nodeRules types, and NodeUnported each it leaves out with why.
var (
	NodeRuleKinds = func() map[string]bool {
		out := map[string]bool{}
		for rule := range nodeRules {
			out[rule] = true
		}
		return out
	}()
	NodeUnported = nodeUnported
)

// The judgements of a type that the walk's rules share.
var (
	Finite          = finite
	SpaceshipResult = spaceshipResult
	Numified        = numified
)

// NodeText is what the walk reads of n in src.
func NodeText[N cst.Node[N]](src []byte, n N) string { return (&nodeWalk[N]{src: src}).text(n) }

// NodeIndexAnalysed is every path idx analysed, in the order analysed.
func NodeIndexAnalysed(idx *NodeProjectIndex) []string { return idx.analysed }

// NodeEach is each node the walk's each passes under n, in order.
func NodeEach[N cst.Node[N]](n N) (ids []cst.ID) {
	(&nodeWalk[N]{}).each(n, func(c N) { ids = append(ids, c.ID()) })
	return ids
}
