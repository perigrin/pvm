// ABOUTME: The rules of AnalyzeNode, by the committed grammar's rules: what each rule's reading is typed by.
// ABOUTME: nodeRules names each rule's kind; nodeUnported lists the rules it does not type, with why.

package infer

// nodeRule is what a grammar rule's reading is typed by.
type nodeRule int

const (
	// rUnported walks the reading's children and leaves it untyped: the rules nodeUnported names type it.
	rUnported nodeRule = iota
	// rEmpty is an empty rule: nothing to type.
	rEmpty
	// rStmts walks the children; a statement is typed Any.
	rStmts
	// rBlock walks a block in a scope of its own.
	rBlock
	// rPass gives its one nonterminal child's type: expr ::= listexpr, term ::= scalar.
	rPass
	// rParens is a term in parentheses: its inside's type, and the Parens fact.
	rParens
	// rList is a comma list: its items walked, typed as nothing a list's own type says.
	rList
	// rThing is a literal: a number, or a string that interpolates nothing.
	rThing
	// rWord is a bare word or a qw list: a name, or a list whose value is context's.
	rWord
	// rVariable is `$x`, `@a` or `%h`.
	rVariable
	// rArylen is `$#a`, an Int.
	rArylen
	// rGlob is `*name`.
	rGlob
	// rCast is a dereference: `@$r`, `$r->@*`, `%{...}`.
	rCast
	// rSubscript is an element: `$a[0]`, `$h{k}`, `$r->[0]`.
	rSubscript
	// rSlice is a slice: `@a[0, 1]`, `%h{...}`.
	rSlice
	// rMy is `my`, `our` or `state`: the variables it declares.
	rMy
	// rLocal is `local`.
	rLocal
	// rAssign is `=` and the compound assignments.
	rAssign
	// rBinop is an infix operator, typed from CORE.tpm.
	rBinop
	// rPrefix is a prefix operator, typed from CORE.tpm.
	rPrefix
	// rIncDec is `++` and `--`.
	rIncDec
	// rTernary is `?:`.
	rTernary
	// rRefgen is `\EXPR`.
	rRefgen
	// rAnonArray, rAnonHash and rAnonSub are `[...]`, `{...}` and `sub {...}`, or the block of a statement keyword a
	// module's declaration adds.
	rAnonArray
	rAnonHash
	rAnonSub
	// rDo is `do BLOCK` and `do EXPR`.
	rDo
	// rBuiltin is a call of a named operator perl's grammar knows by its token: a builtin, typed from CORE.tpm, or a term
	// keyword a module's declaration adds, which is not typed.
	rBuiltin
	// rPattern is a match, substitution, transliteration or qr//.
	rPattern
	// rLoopex is `last`, `next`, `redo`, `goto` and `dump`.
	rLoopex
	// rIf is `if` and `unless` with their elsif and else.
	rIf
	// rWhile is `while` and `until`.
	rWhile
	// rFor is the C-style for and foreach.
	rFor
	// rModifier is a statement modifier: `X if C`, `X for L`.
	rModifier
	// rCall is a call of a sub by name, or through a code reference.
	rCall
	// rMethod is a method call.
	rMethod
	// rSub is a named sub, a lexical sub, a method or a phaser.
	rSub
	// rSigVar is a signature's element: the variable it declares.
	rSigVar
	// rPackage is a package or class statement.
	rPackage
	// rField is a class's field.
	rField
	// rUse is `use` and `no`.
	rUse
)

// The reasons a rule is in nodeUnported.
const (
	reasonEntry = "a start symbol only perl 5.42.0's own sub-parses use (parse_fullexpr, parse_block); a file parses from grammar ::= remember stmtseq"
)

// nodeRules is the kind of each rule of the committed grammar that AnalyzeNode types, by its text.
var nodeRules = map[string]nodeRule{
	"grammar ::= remember stmtseq":                         rStmts,
	"bare_statement_block ::= block cont":                  rStmts,
	"bare_statement_default ::= KW_DEFAULT block":          rStmts,
	"bare_statement_defer ::= KW_DEFER mblock":             rStmts,
	"bare_statement_expression ::= sideff PERLY_SEMICOLON": rStmts,
	"bare_statement_for ::= KW_FOR PERLY_PAREN_OPEN remember mnexpr PERLY_SEMICOLON texpr PERLY_SEMICOLON mintro mnexpr PERLY_PAREN_CLOSE mblock":              rFor,
	"bare_statement_for ::= KW_FOR KW_MY remember my_scalar PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont":                                              rFor,
	"bare_statement_for ::= KW_FOR KW_MY remember PERLY_PAREN_OPEN my_list_of_itervars PERLY_PAREN_CLOSE PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont": rFor,
	"bare_statement_for ::= KW_FOR scalar PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont":                                                       rFor,
	"bare_statement_for ::= KW_FOR my_refgen remember my_var PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont":                                             rFor,
	"bare_statement_for ::= KW_FOR REFGEN refgen_topic PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont":                                          rFor,
	"bare_statement_for ::= KW_FOR PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont":                                                              rFor,
	"bare_statement_format ::= KW_FORMAT startformsub formname formblock":                                                                                      rStmts,
	"bare_statement_given ::= KW_GIVEN PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock":                                                               rStmts,
	"bare_statement_if ::= KW_IF PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock else":                                                                rIf,
	"bare_statement_null ::= PERLY_SEMICOLON":                                                                rStmts,
	"bare_statement_try_catch ::= KW_TRY mblock KW_CATCH remember catch_paren mblock finally":                rStmts,
	"bare_statement_unless ::= KW_UNLESS PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock else":      rIf,
	"bare_statement_until ::= KW_UNTIL PERLY_PAREN_OPEN remember iexpr PERLY_PAREN_CLOSE mintro mblock cont": rWhile,
	"bare_statement_when ::= KW_WHEN PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock":               rStmts,
	"bare_statement_while ::= KW_WHILE PERLY_PAREN_OPEN remember texpr PERLY_PAREN_CLOSE mintro mblock cont": rWhile,
	"bare_statement_yadayada ::= YADAYADA PERLY_SEMICOLON":                                                   rStmts,
	"block ::= PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE":                                          rBlock,
	"empty ::=": rEmpty,
	"formblock ::= PERLY_EQUAL_SIGN remember FORMRBRACK": rStmts,
	"remember ::=": rEmpty,
	"mblock ::= PERLY_BRACE_OPEN mremember stmtseq PERLY_BRACE_CLOSE": rBlock,
	"mremember ::=": rEmpty,
	"catch_paren ::= PERLY_PAREN_OPEN scalar PERLY_PAREN_CLOSE": rStmts,
	"stmtseq ::= empty":                                                       rStmts,
	"stmtseq ::= stmtseq fullstmt":                                            rStmts,
	"fullstmt ::= barestmt":                                                   rStmts,
	"fullstmt ::= labfullstmt":                                                rStmts,
	"labfullstmt ::= LABEL PERLY_COLON barestmt":                              rStmts,
	"labfullstmt ::= LABEL PERLY_COLON labfullstmt":                           rStmts,
	"barestmt ::= bare_statement_block":                                       rStmts,
	"barestmt ::= bare_statement_class_declaration":                           rStmts,
	"barestmt ::= bare_statement_class_definition":                            rStmts,
	"barestmt ::= bare_statement_default":                                     rStmts,
	"barestmt ::= bare_statement_defer":                                       rStmts,
	"barestmt ::= bare_statement_expression":                                  rStmts,
	"barestmt ::= bare_statement_field_declaration":                           rStmts,
	"barestmt ::= bare_statement_for":                                         rStmts,
	"barestmt ::= bare_statement_format":                                      rStmts,
	"barestmt ::= bare_statement_given":                                       rStmts,
	"barestmt ::= bare_statement_if":                                          rStmts,
	"barestmt ::= bare_statement_null":                                        rStmts,
	"barestmt ::= bare_statement_package_declaration":                         rStmts,
	"barestmt ::= bare_statement_package_definition":                          rStmts,
	"barestmt ::= bare_statement_phaser":                                      rStmts,
	"barestmt ::= bare_statement_sub_signature":                               rStmts,
	"barestmt ::= PLUGSTMT startanonsub subbody":                              rAnonSub,
	"barestmt ::= bare_statement_sub_traditional":                             rStmts,
	"barestmt ::= bare_statement_try_catch":                                   rStmts,
	"barestmt ::= bare_statement_unless":                                      rStmts,
	"barestmt ::= bare_statement_until":                                       rStmts,
	"barestmt ::= bare_statement_utilize":                                     rStmts,
	"barestmt ::= bare_statement_when":                                        rStmts,
	"barestmt ::= bare_statement_while":                                       rStmts,
	"barestmt ::= bare_statement_yadayada":                                    rStmts,
	"condition ::= expr":                                                      rPass,
	"sideff ::= expr":                                                         rPass,
	"sideff ::= expr KW_IF condition":                                         rModifier,
	"sideff ::= expr KW_UNLESS condition":                                     rModifier,
	"sideff ::= expr KW_WHILE condition":                                      rModifier,
	"sideff ::= expr KW_UNTIL iexpr":                                          rModifier,
	"sideff ::= expr KW_FOR condition":                                        rModifier,
	"sideff ::= expr KW_WHEN condition":                                       rModifier,
	"else ::= empty":                                                          rStmts,
	"else ::= KW_ELSE mblock":                                                 rStmts,
	"else ::= KW_ELSIF PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock else":  rStmts,
	"cont ::= empty":                                                          rStmts,
	"cont ::= KW_CONTINUE block":                                              rStmts,
	"finally ::=":                                                             rEmpty,
	"finally ::= KW_FINALLY block":                                            rStmts,
	"mintro ::=":                                                              rEmpty,
	"nexpr ::= empty":                                                         rPass,
	"nexpr ::= sideff":                                                        rPass,
	"texpr ::=":                                                               rEmpty,
	"texpr ::= expr":                                                          rPass,
	"iexpr ::= expr":                                                          rPass,
	"mexpr ::= expr":                                                          rPass,
	"mnexpr ::= nexpr":                                                        rPass,
	"formname ::= BAREWORD":                                                   rStmts,
	"formname ::= empty":                                                      rStmts,
	"startsub ::=":                                                            rEmpty,
	"startanonsub ::=":                                                        rEmpty,
	"startanonmethod ::=":                                                     rEmpty,
	"startformsub ::=":                                                        rEmpty,
	"sigvar ::=":                                                              rEmpty,
	"optcolon ::=":                                                            rEmpty,
	"optsigscalardefault ::=":                                                 rEmpty,
	"expr ::= expr ANDOP expr":                                                rBinop,
	"expr ::= expr PLUGIN_LOGICAL_AND_LOW_OP expr":                            rBinop,
	"expr ::= expr OROP expr":                                                 rBinop,
	"expr ::= expr PLUGIN_LOGICAL_OR_LOW_OP expr":                             rBinop,
	"expr ::= listexpr":                                                       rPass,
	"listexpr ::= listexpr PERLY_COMMA":                                       rList,
	"listexpr ::= listexpr PERLY_COMMA term":                                  rList,
	"listexpr ::= term":                                                       rPass,
	"listop ::= LSTOP indirob listexpr":                                       rBuiltin,
	"listop ::= BLKLSTOP block listexpr":                                      rBuiltin,
	"listop ::= FUNC PERLY_PAREN_OPEN indirob expr PERLY_PAREN_CLOSE":         rBuiltin,
	"listop ::= LSTOP optlistexpr":                                            rBuiltin,
	"listop ::= FUNC PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE":              rBuiltin,
	"listop ::= FUNC":                                                         rBuiltin,
	"subscripted ::= gelem PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE":           rSubscript,
	"subscripted ::= scalar PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE":      rSubscript,
	"subscripted ::= term ARROW PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE":  rSubscript,
	"subscripted ::= subscripted PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE": rSubscript,
	"subscripted ::= scalar PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE":          rSubscript,
	"subscripted ::= term ARROW PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE":      rSubscript,
	"subscripted ::= subscripted PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE":     rSubscript,
	"subscripted ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE": rSubscript,
	"subscripted ::= QWLIST PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE":                                  rSubscript,
	"subscripted ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE":      rSubscript,
	"termbinop ::= term PLUGIN_HIGH_OP term":                                                              rBinop,
	"termbinop ::= term ASSIGNOP term":                                                                    rAssign,
	"termbinop ::= term PLUGIN_ASSIGN_OP term":                                                            rBinop,
	"termbinop ::= term POWOP term":                                                                       rBinop,
	"termbinop ::= term PLUGIN_POW_OP term":                                                               rBinop,
	"termbinop ::= term MULOP term":                                                                       rBinop,
	"termbinop ::= term PLUGIN_MUL_OP term":                                                               rBinop,
	"termbinop ::= term ADDOP term":                                                                       rBinop,
	"termbinop ::= term PLUGIN_ADD_OP term":                                                               rBinop,
	"termbinop ::= term SHIFTOP term":                                                                     rBinop,
	"termbinop ::= termrelop":                                                                             rPass,
	"termbinop ::= termeqop":                                                                              rPass,
	"termbinop ::= term BITANDOP term":                                                                    rBinop,
	"termbinop ::= term BITOROP term":                                                                     rBinop,
	"termbinop ::= term DOTDOT term":                                                                      rBinop,
	"termbinop ::= term ANDAND term":                                                                      rBinop,
	"termbinop ::= term PLUGIN_LOGICAL_AND_OP term":                                                       rBinop,
	"termbinop ::= term OROR term":                                                                        rBinop,
	"termbinop ::= term PLUGIN_LOGICAL_OR_OP term":                                                        rBinop,
	"termbinop ::= term DORDOR term":                                                                      rBinop,
	"termbinop ::= term MATCHOP term":                                                                     rBinop,
	"termbinop ::= term PLUGIN_LOW_OP term":                                                               rBinop,
	"termrelop ::= relopchain":                                                                            rPass,
	"termrelop ::= term NCRELOP term":                                                                     rBinop,
	"termrelop ::= term PLUGIN_REL_OP term":                                                               rBinop,
	"relopchain ::= term CHRELOP term":                                                                    rBinop,
	"relopchain ::= relopchain CHRELOP term":                                                              rBinop,
	"termeqop ::= eqopchain":                                                                              rPass,
	"termeqop ::= term NCEQOP term":                                                                       rBinop,
	"eqopchain ::= term CHEQOP term":                                                                      rBinop,
	"eqopchain ::= eqopchain CHEQOP term":                                                                 rBinop,
	"termunop ::= PERLY_MINUS term":                                                                       rPrefix,
	"termunop ::= PERLY_PLUS term":                                                                        rPass, // unary plus is its operand, `keys +%h`
	"termunop ::= PERLY_EXCLAMATION_MARK term":                                                            rPrefix,
	"termunop ::= PERLY_TILDE term":                                                                       rPrefix,
	"termunop ::= term POSTINC":                                                                           rIncDec,
	"termunop ::= term POSTDEC":                                                                           rIncDec,
	"termunop ::= PREINC term":                                                                            rIncDec,
	"termunop ::= PREDEC term":                                                                            rIncDec,
	"anonymous ::= PERLY_BRACKET_OPEN optexpr PERLY_BRACKET_CLOSE":                                        rAnonArray,
	"anonymous ::= HASHBRACK optexpr PERLY_BRACE_CLOSE":                                                   rAnonHash,
	"anonymous ::= KW_SUB_anon startanonsub proto subattrlist subbody":                                    rAnonSub,
	"termdo ::= KW_DO term":                                                                               rDo,
	"termdo ::= KW_DO block":                                                                              rDo,
	"term ::= termbinop":                                                                                  rPass,
	"term ::= termunop":                                                                                   rPass,
	"term ::= anonymous":                                                                                  rPass,
	"term ::= termdo":                                                                                     rPass,
	"term ::= term PERLY_QUESTION_MARK term PERLY_COLON term":                                             rTernary,
	"term ::= REFGEN term":                                                                                rRefgen,
	"term ::= myattrterm":                                                                                 rPass,
	"term ::= KW_LOCAL term":                                                                              rLocal,
	"term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":                                                    rParens,
	"term ::= QWLIST":                                                                                     rWord,
	"term ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                                                         rParens,
	"term ::= scalar":                                                                                     rPass,
	"term ::= star":                                                                                       rPass,
	"term ::= hsh":                                                                                        rPass,
	"term ::= ary":                                                                                        rPass,
	"term ::= arylen":                                                                                     rPass,
	"term ::= subscripted":                                                                                rPass,
	"term ::= sliceme PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE":                                        rSlice,
	"term ::= kvslice PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE":                                        rSlice,
	"term ::= sliceme PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE":                                            rSlice,
	"term ::= kvslice PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE":                                            rSlice,
	"term ::= THING":                                                                                      rThing,
	"term ::= term ARROW CAST_STAR":                                                                       rCast,
	"term ::= term ARROW CAST_SNAIL":                                                                      rCast,
	"term ::= term ARROW CAST_PERCENT_SIGN":                                                               rCast,
	"term ::= term ARROW PERLY_AMPERSAND":                                                                 rCast,
	"term ::= LOOPEX":                                                                                     rLoopex,
	"term ::= LOOPEX term":                                                                                rLoopex,
	"term ::= NOTOP listexpr":                                                                             rPrefix,
	"term ::= UNIOP":                                                                                      rBuiltin,
	"term ::= UNIOP block":                                                                                rBuiltin,
	"term ::= PLUGEXPR term":                                                                              rBuiltin,
	"term ::= UNIOP term":                                                                                 rBuiltin,
	"term ::= KW_REQUIRE":                                                                                 rBuiltin,
	"term ::= KW_REQUIRE term":                                                                            rBuiltin,
	"term ::= FUNC0":                                                                                      rBuiltin,
	"term ::= FUNC0 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                                                   rBuiltin,
	"term ::= FUNC0OP":                                                                                    rBuiltin,
	"term ::= FUNC0OP PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                                                 rBuiltin,
	"term ::= FUNC1 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                                                   rBuiltin,
	"term ::= FUNC1 PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":                                              rBuiltin,
	"term ::= PMFUNC":                                                                                     rPattern,
	"term ::= BAREWORD":                                                                                   rWord,
	"term ::= listop":                                                                                     rPass,
	"myattrterm ::= KW_MY myterm attrlist":                                                                rMy,
	"myattrterm ::= KW_MY myterm":                                                                         rMy,
	"myattrterm ::= KW_MY REFGEN myterm attrlist":                                                         rMy,
	"myattrterm ::= KW_MY REFGEN term":                                                                    rMy,
	"myterm ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":                                                  rParens,
	"myterm ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                                                       rParens,
	"myterm ::= scalar":                                                                                   rPass,
	"myterm ::= hsh":                                                                                      rPass,
	"myterm ::= ary":                                                                                      rPass,
	"optlistexpr ::= empty":                                                                               rPass,
	"optlistexpr ::= listexpr":                                                                            rPass,
	"optexpr ::= empty":                                                                                   rPass,
	"optexpr ::= expr":                                                                                    rPass,
	"my_scalar ::= scalar":                                                                                rStmts,
	"list_of_itervars ::= list_of_itervars PERLY_COMMA":                                                   rStmts,
	"list_of_itervars ::= list_of_itervars PERLY_COMMA scalar":                                            rStmts,
	"list_of_itervars ::= list_of_itervars PERLY_COMMA REFGEN my_var":                                     rStmts,
	"list_of_itervars ::= scalar":                                                                         rStmts,
	"list_of_itervars ::= REFGEN my_var":                                                                  rStmts,
	"my_list_of_itervars ::= list_of_itervars":                                                            rStmts,
	"my_var ::= scalar":                                                                                   rStmts,
	"my_var ::= ary":                                                                                      rStmts,
	"my_var ::= hsh":                                                                                      rStmts,
	"refgen_topic ::= my_var":                                                                             rStmts,
	"refgen_topic ::= amper":                                                                              rStmts,
	"my_refgen ::= KW_MY REFGEN":                                                                          rStmts,
	"my_refgen ::= REFGEN KW_MY":                                                                          rStmts,
	"scalar ::= PERLY_DOLLAR":                                                                             rVariable,
	"scalar ::= CAST_DOLLAR indirob":                                                                      rVariable,
	"ary ::= PERLY_SNAIL":                                                                                 rVariable,
	"ary ::= CAST_SNAIL indirob":                                                                          rVariable,
	"hsh ::= PERLY_PERCENT_SIGN":                                                                          rVariable,
	"hsh ::= CAST_PERCENT_SIGN indirob":                                                                   rVariable,
	"arylen ::= DOLSHARP":                                                                                 rArylen,
	"arylen ::= CAST_DOLSHARP indirob":                                                                    rArylen,
	"arylen ::= term ARROW DOLSHARP":                                                                      rArylen,
	"star ::= PERLY_STAR indirob":                                                                         rGlob,
	"sliceme ::= ary":                                                                                     rPass,
	"sliceme ::= term ARROW PERLY_SNAIL":                                                                  rCast,
	"kvslice ::= hsh":                                                                                     rPass,
	"kvslice ::= term ARROW PERLY_PERCENT_SIGN":                                                           rCast,
	"gelem ::= star":                                                                                      rPass,
	"gelem ::= term ARROW PERLY_STAR":                                                                     rCast,
	"indirob ::= BAREWORD":                                                                                rWord,
	"indirob ::= scalar":                                                                                  rPass,
	"indirob ::= block":                                                                                   rPass,
	"indirob ::= PRIVATEREF":                                                                              rWord,
	"bare_statement_class_declaration ::= KW_CLASS BAREWORD optattrlist PERLY_SEMICOLON":                                             rPackage,
	"bare_statement_class_declaration ::= KW_CLASS BAREWORD BAREWORD optattrlist PERLY_SEMICOLON":                                    rPackage,
	"bare_statement_class_definition ::= KW_CLASS BAREWORD optattrlist PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE":          rPackage,
	"bare_statement_class_definition ::= KW_CLASS BAREWORD BAREWORD optattrlist PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE": rPackage,
	"bare_statement_field_declaration ::= fielddecl PERLY_SEMICOLON":                                                                 rStmts,
	"bare_statement_package_declaration ::= KW_PACKAGE BAREWORD PERLY_SEMICOLON":                                                     rPackage,
	"bare_statement_package_declaration ::= KW_PACKAGE BAREWORD BAREWORD PERLY_SEMICOLON":                                            rPackage,
	"bare_statement_package_definition ::= KW_PACKAGE BAREWORD PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE":                  rPackage,
	"bare_statement_package_definition ::= KW_PACKAGE BAREWORD BAREWORD PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE":         rPackage,
	"bare_statement_phaser ::= PHASER startsub optsubbody":                                                                           rSub,
	"bare_statement_sub_signature ::= sigsub_or_method_named subname startsub subattrlist optsigsubbody":                             rSub,
	"bare_statement_sub_traditional ::= KW_SUB_named subname startsub proto subattrlist optsubbody":                                  rSub,
	"bare_statement_sub_traditional ::= KW_SUB_named startsub proto subattrlist optsubbody":                                          rSub,
	"bare_statement_sub_traditional ::= KW_MY KW_SUB_named subname startsub proto subattrlist optsubbody":                            rSub,
	"bare_statement_utilize ::= KW_USE_or_NO startsub BAREWORD optlistexpr PERLY_SEMICOLON":                                          rUse,
	"bare_statement_utilize ::= KW_USE_or_NO startsub BAREWORD BAREWORD optlistexpr PERLY_SEMICOLON":                                 rUse,
	"sigsub_or_method_named ::= KW_SUB_named_sig":                                                                                    rEmpty,
	"sigsub_or_method_named ::= KW_MY KW_SUB_named_sig":                                                                              rEmpty,
	"sigsub_or_method_named ::= KW_METHOD_named":                                                                                     rEmpty,
	"sigsub_or_method_named ::= KW_MY KW_METHOD_named":                                                                               rEmpty,
	"subname ::= BAREWORD":                                                   rWord,
	"subname ::= PRIVATEREF":                                                 rWord,
	"proto ::= empty":                                                        rEmpty,
	"proto ::= PROTOTYPE":                                                    rEmpty,
	"subattrlist ::= empty":                                                  rEmpty,
	"subattrlist ::= COLONATTR attr attrs":                                   rEmpty,
	"subattrlist ::= COLONATTR attr attrs COLONATTR":                         rEmpty,
	"subattrlist ::= COLONATTR":                                              rEmpty,
	"attrlist ::= COLONATTR attr attrs":                                      rEmpty,
	"attrlist ::= COLONATTR attr attrs COLONATTR":                            rEmpty,
	"attr ::= ATTRLIST":                                                      rEmpty,
	"attr ::= ATTRLIST PROTOTYPE":                                            rEmpty,
	"attr ::= ATTRLIST PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                   rEmpty,
	"attr ::= ATTRLIST PERLY_PAREN_OPEN ATTRLIST PERLY_PAREN_CLOSE":          rEmpty,
	"attr ::= ATTRLIST PERLY_PAREN_OPEN ATTRLIST ATTRLIST PERLY_PAREN_CLOSE": rEmpty,
	"attrs ::= empty":                                                        rEmpty,
	"attrs ::= attrs COLONATTR attr":                                         rEmpty,
	"attrs ::= attrs attr":                                                   rEmpty,
	"attrlist ::= COLONATTR":                                                 rEmpty,
	"optattrlist ::= empty":                                                  rEmpty,
	"optattrlist ::= attrlist":                                               rEmpty,
	"sigslurpsigil ::= PERLY_SNAIL":                                          rEmpty,
	"sigslurpsigil ::= PERLY_PERCENT_SIGN":                                   rEmpty,
	"sigslurpelem ::= sigslurpsigil sigvar":                                  rSigVar,
	"optcolon ::= PERLY_COLON":                                               rEmpty,
	"sigscalarelem ::= optcolon PERLY_DOLLAR sigvar":                         rSigVar,
	"sigscalarelem ::= optcolon PERLY_DOLLAR sigvar ASSIGNOP optsigscalardefault": rSigVar,
	"optsigscalardefault ::= term":                                    rPass,
	"sigelem ::= sigscalarelem":                                       rStmts,
	"sigelem ::= sigslurpelem":                                        rStmts,
	"siglist ::= siglist PERLY_COMMA":                                 rStmts,
	"siglist ::= siglist PERLY_COMMA sigelem":                         rStmts,
	"siglist ::= sigelem":                                             rStmts,
	"optsiglist ::= empty":                                            rStmts,
	"optsiglist ::= siglist":                                          rStmts,
	"optsubsignature ::= empty":                                       rStmts,
	"optsubsignature ::= subsignature":                                rStmts,
	"subsignature ::= PERLY_PAREN_OPEN subsigguts PERLY_PAREN_CLOSE":  rStmts,
	"subsigguts ::= optsiglist":                                       rStmts,
	"optsubbody ::= subbody":                                          rStmts,
	"optsubbody ::= PERLY_SEMICOLON":                                  rStmts,
	"subbody ::= remember PERLY_BRACE_OPEN stmtseq PERLY_BRACE_CLOSE": rStmts,
	"optsigsubbody ::= sigsubbody":                                    rStmts,
	"optsigsubbody ::= PERLY_SEMICOLON":                               rStmts,
	"sigsubbody ::= remember optsubsignature PERLY_BRACE_OPEN stmtseq PERLY_BRACE_CLOSE":       rStmts,
	"listop ::= term ARROW methodname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE":              rMethod,
	"listop ::= term ARROW methodname":                                                         rMethod,
	"listop ::= term ARROW PERLY_AMPERSAND subname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE": rMethod,
	"listop ::= term ARROW PERLY_AMPERSAND subname":                                            rMethod,
	"listop ::= METHCALL0 indirob optlistexpr":                                                 rMethod,
	"listop ::= METHCALL indirob PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE":                   rMethod,
	"listop ::= LSTOPSUB startanonsub block optlistexpr":                                       rCall,
	"methodname ::= METHCALL0":                                                                 rWord,
	"methodname ::= scalar":                                                                    rWord,
	"subscripted ::= term ARROW PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                            rCall,
	"subscripted ::= term ARROW PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":                       rCall,
	"subscripted ::= subscripted PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":                      rCall,
	"subscripted ::= subscripted PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":                           rCall,
	"anonymous ::= KW_SUB_anon_sig startanonsub subattrlist sigsubbody":                        rAnonSub,
	"anonymous ::= KW_METHOD_anon startanonmethod subattrlist sigsubbody":                      rAnonSub,
	"anonymous ::= KW_MY KW_METHOD_anon startanonmethod subattrlist sigsubbody":                rAnonSub,
	"term ::= amper": rCall,
	"term ::= amper PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":         rCall,
	"term ::= amper PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":    rCall,
	"term ::= NOAMP optlistexpr":                                rCall,
	"term ::= UNIOPSUB":                                         rCall,
	"term ::= UNIOPSUB term":                                    rCall,
	"term ::= FUNC0SUB":                                         rCall,
	"fieldvar ::= scalar":                                       rStmts,
	"fieldvar ::= hsh":                                          rStmts,
	"fieldvar ::= ary":                                          rStmts,
	"fielddecl ::= KW_FIELD fieldvar optattrlist":               rField,
	"fielddecl ::= KW_FIELD fieldvar optattrlist ASSIGNOP term": rField,
	"amper ::= PERLY_AMPERSAND indirob":                         rWord,
	"amper ::= PRIVATEREF":                                      rWord,
}

// nodeUnported is each rule of the committed grammar nodeRules leaves out, with why.
var nodeUnported = map[string]string{
	"grammar ::= GRAMEXPR optexpr":            reasonEntry,
	"grammar ::= GRAMBLOCK block":             reasonEntry,
	"grammar ::= GRAMBARESTMT barestmt":       reasonEntry,
	"grammar ::= GRAMFULLSTMT fullstmt":       reasonEntry,
	"grammar ::= GRAMSTMTSEQ stmtseq":         reasonEntry,
	"grammar ::= GRAMSUBSIGNATURE subsigguts": reasonEntry,
}
