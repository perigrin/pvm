// ABOUTME: The CORE.tpm tables AnalyzeNode types builtins and operators from, as tpm.CORE reads them.
// ABOUTME: Indexed once per process by name and fixity; nothing here states a type CORE.tpm does not.

package infer

import (
	"strings"
	"sync"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/types"
)

// coreTypes is CORE.tpm's package indexed for the walk: each builtin's candidates by name, and each operator's by
// spelling and fixity, with the class CORE.tpm puts it in.
type coreTypes struct {
	builtins map[string][]types.Signature
	ops      map[[2]string][]types.Signature
	class    map[[2]string]string
	// failureUndef are the builtins CORE.tpm writes a Maybe[T] return for: their Undef is only a failed call's.
	failureUndef map[string]bool
	// uncounted are the builtins CORE.tpm writes a Maybe[T] parameter for: an aggregate there is not its count.
	uncounted map[string]bool
}

// coreTables is tpm.CORE's package indexed, once per process.
var coreTables = sync.OnceValues(func() (*coreTypes, error) {
	core, err := tpm.CORE()
	if err != nil {
		return nil, err
	}
	c := &coreTypes{builtins: core.Signatures, ops: map[[2]string][]types.Signature{}, class: map[[2]string]string{},
		failureUndef: core.FailureUndef, uncounted: core.Uncounted}
	for _, op := range core.Operators {
		key := [2]string{op.Name, op.Fixity}
		c.ops[key] = append(c.ops[key], op.Sig)
		c.class[key] = op.Class
	}
	return c, nil
})

// builtin is the candidates of the builtin name, `CORE::name` too, and nil for a name CORE.tpm does not declare.
func (c *coreTypes) builtin(name string) []types.Signature {
	return c.builtins[strings.TrimPrefix(name, "CORE::")]
}

// operator is the candidates of the operator spelled op of the given fixity, "infix" or "prefix".
func (c *coreTypes) operator(op, fixity string) []types.Signature {
	return c.ops[[2]string{op, fixity}]
}

// yieldsOperand reports whether the infix operator op yields one of its operands rather than a value of its own:
// CORE.tpm puts it in a logical class and declares it to return Any, as `&&`, `||`, `//`, `and` and `or`; `xor`,
// which is a Boolean, is not one.
func (c *coreTypes) yieldsOperand(op string) bool {
	return strings.HasPrefix(c.class[[2]string{op, "infix"}], "LOGICAL_") && builtinReturns(c.operator(op, "infix"), types.UnknownCtx) == types.Any
}

// testsDefined reports whether the infix operator op yields its right operand only where its left is false: its
// class is a LOGICAL_OR one, `||`, `//` and `or`, so its left gives no Undef to what it yields.
func (c *coreTypes) testsDefined(op string) bool {
	return strings.HasPrefix(c.class[[2]string{op, "infix"}], "LOGICAL_OR")
}

// candidates is shapedOperatorCandidates over CORE.tpm as tpm.CORE reads it: op's candidates of the given fixity that
// take operands of the given shapes in context ctx, or in any context when ctx is UnknownCtx.
func (c *coreTypes) candidates(op, fixity, shapes string, ctx types.Context) []types.Signature {
	ctxs := []types.Context{ctx}
	if ctx == types.UnknownCtx {
		ctxs = []types.Context{types.ScalarCtx, types.ListCtx, types.VoidCtx}
	}
	cands := c.operator(op, fixity)
	taken := map[int]bool{}
	for _, x := range ctxs {
		for _, i := range types.Taking(cands, make([]types.Type, len(shapes)), shapes, x) {
			taken[i] = true
		}
	}
	var takes []types.Signature
	for i, s := range cands {
		if taken[i] {
			takes = append(takes, s)
		}
	}
	return takes
}
