// ABOUTME: The "psc parse" command parses a Perl file and displays its concrete syntax tree.
// ABOUTME: --format picks tree (default) or sexpr.

package psc

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

func newParseCommand() *cobra.Command {
	var format, tree string
	var include []string

	cmd := &cobra.Command{
		Use:   "parse <file>",
		Short: "Parse a Perl file and display its syntax tree",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filename := args[0]
			if tree != "cst" {
				return fmt.Errorf("--tree %q: want cst", tree)
			}
			sexpr := strings.ToLower(format) == "sexpr"
			if !sexpr && strings.ToLower(format) != "tree" {
				return fmt.Errorf("--format %q: want tree or sexpr", format)
			}

			// Analysed as psc check analyses it, so this is the tree check
			// read.
			source, err := load.ReadSource(filename)
			if err != nil {
				return fmt.Errorf("read %s: %w", filename, err)
			}
			c, _ := newChartChecker(filename, include, infer.Options{})
			res, err := c.analyze(filename, source)
			if err != nil {
				return refusalError(cmd.ErrOrStderr(), filename, source, err)
			}
			root, err := res.CST(res.SPPF)
			if err != nil {
				return fmt.Errorf("%s: %w", filename, err)
			}
			w := cmd.OutOrStdout()
			if sexpr {
				fmt.Fprintln(w, cstSexpr(root.Root(), source))
			} else {
				printCST(w, root.Root(), source, 0)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&format, "format", "tree", "output format: tree or sexpr")
	cmd.Flags().StringVar(&tree, "tree", "cst", "which tree: cst")

	includeFlag(cmd, &include)
	return cmd
}

// printCST prints n and its subtree as an outline, two spaces a level.
func printCST(w io.Writer, n cst.CSTNode, src []byte, depth int) {
	fmt.Fprintf(w, "%s%s\n", strings.Repeat("  ", depth), cstLabel(n, src))
	for _, c := range cstChildren(n) {
		printCST(w, c, src, depth+1)
	}
}

// cstSexpr renders n and its subtree on one line, as printCST does.
func cstSexpr(n cst.CSTNode, src []byte) string {
	var b strings.Builder
	b.WriteString("(" + cstLabel(n, src))
	for _, c := range cstChildren(n) {
		b.WriteString(" " + cstSexpr(c, src))
	}
	b.WriteString(")")
	return b.String()
}

// cstChildren are the children of n's one reading, none where it has none.
func cstChildren(n cst.CSTNode) []cst.CSTNode {
	if n.Readings() == 0 {
		return nil
	}
	var out []cst.CSTNode
	for i := range n.Children(0) {
		out = append(out, n.Child(0, i))
	}
	return out
}

// cstLabel is a node's symbol, a token's text, and "unsettled" where several readings are left and none was picked.
func cstLabel(n cst.CSTNode, src []byte) string {
	sp := n.Span()
	switch {
	case n.Marks()&cst.Unsettled != 0:
		return fmt.Sprintf("%s unsettled %q", n.Symbol(), src[sp.Start:sp.End])
	case n.Readings() == 0 && sp.End > sp.Start:
		return fmt.Sprintf("%s %q", n.Symbol(), src[sp.Start:sp.End])
	}
	return n.Symbol()
}
