// ABOUTME: Exposes AnalyzeNode's rule tables to the infer_test package's tests.
// ABOUTME: It is compiled only with the tests, so the package's API does not grow.

package infer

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
