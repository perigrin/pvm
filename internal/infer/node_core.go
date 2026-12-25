// ABOUTME: The CORE.tpm tables AnalyzeNode types builtins and operators from, as tpm.CORE reads them.
// ABOUTME: Indexed once per process by name and fixity; nothing here states a type CORE.tpm does not.

package infer

import (
	"slices"
	"strings"
	"sync"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/types"
)

// coreTypes is CORE.tpm's package indexed for the walk: each builtin's candidates by name, and each operator's by
// spelling and fixity, with the class CORE.tpm puts it in.
type coreTypes struct {
	builtins map[string][]types.Signature
	// protos are each builtin's prototype in parentheses, "" for one CORE.tpm gives none.
	protos map[string]string
	ops    map[[2]string][]types.Signature
	class  map[[2]string]string
	// failureUndef are the builtins CORE.tpm writes a Maybe[T] return for: their Undef is only a failed call's.
	failureUndef map[string]bool
	// uncounted are the builtins CORE.tpm writes a Maybe[T] parameter for: an aggregate there is not its count.
	uncounted map[string]bool
	// extraArgs are the builtins CORE.tpm marks `:extra_args`.
	extraArgs map[string]bool
	// elements is what CORE.tpm says, `:elements(...)`, the elements of the list a builtin gives are.
	elements map[string]string
	// writes is the slots each builtin puts something in, from CORE.tpm's `:writes(...)`.
	writes map[string][]int
}

// coreTables is tpm.CORE's package indexed, once per process.
var coreTables = sync.OnceValues(func() (*coreTypes, error) {
	core, err := tpm.CORE()
	if err != nil {
		return nil, err
	}
	c := &coreTypes{builtins: core.Signatures, protos: core.Protos, ops: map[[2]string][]types.Signature{}, class: map[[2]string]string{},
		failureUndef: core.FailureUndef, uncounted: core.Uncounted, extraArgs: core.ExtraArgs, elements: core.Elements, writes: core.Writes}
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

// accepts is whether the builtin name takes n arguments: whether one of its candidates does, or its prototype where
// CORE.tpm declares no more, `lock`. known is false of a name it says neither of.
func (c *coreTypes) accepts(name string, n int) (ok, known bool) {
	if sigs := c.builtin(name); len(sigs) > 0 {
		return types.Accepts(sigs, n), true
	}
	proto := c.protos[name]
	if proto == "" {
		return false, false
	}
	least, most := protoArity(proto)
	return n >= least && (most < 0 || n <= most), true
}

// blockFirst is whether the first slot of the builtin name takes a block, as map's, grep's and sort's do; orExpr is
// whether it takes an expression in its place, as map's and grep's do.
func (c *coreTypes) blockFirst(name string) (block, orExpr bool) {
	for _, s := range c.builtin(name) {
		if len(s.Params) > 0 {
			block = block || s.Params[0].Type == types.Code
			orExpr = orExpr || s.Params[0].Sigil == '$' && len(s.Params) > 1 && s.Params[1].Slurpy()
		}
	}
	return block, block && orExpr
}

// fills is the first argument of the builtin name that it puts in the array its first argument is, 1 for push and 3 for
// splice: the list that follows an array taken by reference. 0 where it puts none.
func (c *coreTypes) fills(name string) int {
	for _, s := range c.builtin(name) {
		if len(s.Params) > 0 && s.Params[0].Alias && s.Params[0].Sigil == '@' {
			return max(0, slices.IndexFunc(s.Params, types.Param.Slurpy))
		}
	}
	return 0
}

// widest is the most arguments the builtin name's candidates name, or the fewest its prototype needs: one that takes no
// count up to that takes none beyond it.
func (c *coreTypes) widest(name string) int {
	most, _ := protoArity(c.protos[name])
	for _, s := range c.builtin(name) {
		most = max(most, len(s.Params))
	}
	return most
}

// takesExtra is whether perl 5.42.0 compiles a call of the builtin name with more arguments than it takes, `close($x,
// $x)`: one CORE.tpm marks `:extra_args`, or whose only slot is a handle, `*`, or a reference to what it is given,
// `\[$@%*]` (TestBuiltinArityIsPerls).
func (c *coreTypes) takesExtra(name string) bool {
	if c.extraArgs[name] {
		return true
	}
	proto := strings.Trim(c.protos[name], "()")
	return proto == "*" || proto == ";*" || strings.HasPrefix(proto, `\[`) && strings.IndexByte(proto, ']') == len(proto)-1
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
