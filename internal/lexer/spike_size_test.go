package lexer

import (
	"testing"
	"unsafe"
)

func TestSpikeSizes(t *testing.T) {
	t.Logf("lexer %d B, Token %d B, State fixed (lexer minus src, toks) %d B, bracket %d, lexSub %d, pendingHeredoc %d",
		unsafe.Sizeof(lexer{}), unsafe.Sizeof(Token{}), unsafe.Sizeof(lexer{})-unsafe.Sizeof([]Token{})-unsafe.Sizeof([]byte{}),
		unsafe.Sizeof(bracket(0)), unsafe.Sizeof(lexSub{}), unsafe.Sizeof(pendingHeredoc{}))
}
