// ABOUTME: The chart grammar's data file: perly.y's rules, one per line, each with the alternative it cites.
// ABOUTME: One placeholder per perly.y alternative, in perly.y order; a family replaces its own with the rules.

package grammar

import (
	"reflect"
	"slices"
	"strings"
	"sync"
	"unicode"

	"tamarou.com/pvm/internal/lexer"
)

// perlyRules is `lhs: rhs # perly.y:N` per rule, or `lhs: rhs # perly.y:N, fitted: <what the lexer
// emits instead>`; a rule whose alternative carries a %prec ends its right-hand side with `%prec TOKEN`, as
// perly.y does. A line starting with # is a placeholder for the alternative it names. A blank line
// separates adjacent placeholders and rules (and ledger entries), so two families' neighbouring edits
// merge cleanly; only rules citing the same perly.y:N, one family's slot, may be adjacent.
const perlyRules = `
grammar: remember stmtseq # perly.y:187, fitted: GRAMPROG is a start selector, not a token

grammar: GRAMEXPR optexpr # perly.y:198

grammar: GRAMBLOCK block # perly.y:208

grammar: GRAMBARESTMT barestmt # perly.y:221

grammar: GRAMFULLSTMT fullstmt # perly.y:234

grammar: GRAMSTMTSEQ stmtseq # perly.y:247

grammar: GRAMSUBSIGNATURE subsigguts # perly.y:257

bare_statement_block: block cont # perly.y:270

bare_statement_class_declaration: KW_CLASS BAREWORD optattrlist PERLY_SEMICOLON # perly.y:278, fitted: toke.c forces an empty version token before the name, and pvm emits nothing for it
bare_statement_class_declaration: KW_CLASS BAREWORD BAREWORD optattrlist PERLY_SEMICOLON # perly.y:278, fitted: pvm emits the name and then the version, which toke.c forces as two BAREWORDs in the other order

bare_statement_class_definition: KW_CLASS BAREWORD optattrlist PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE # perly.y:294, fitted: toke.c forces an empty version token before the name, and pvm emits nothing for it
bare_statement_class_definition: KW_CLASS BAREWORD BAREWORD optattrlist PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE # perly.y:294, fitted: pvm emits the name and then the version, which toke.c forces as two BAREWORDs in the other order

bare_statement_default: KW_DEFAULT block # perly.y:317

bare_statement_defer: KW_DEFER mblock # perly.y:325

bare_statement_expression: sideff PERLY_SEMICOLON # perly.y:333

bare_statement_field_declaration: fielddecl PERLY_SEMICOLON # perly.y:340

bare_statement_for: KW_FOR PERLY_PAREN_OPEN remember mnexpr PERLY_SEMICOLON texpr PERLY_SEMICOLON mintro mnexpr PERLY_PAREN_CLOSE mblock # perly.y:348

bare_statement_for: KW_FOR KW_MY remember my_scalar PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont # perly.y:379

bare_statement_for: KW_FOR KW_MY remember PERLY_PAREN_OPEN my_list_of_itervars PERLY_PAREN_CLOSE PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont # perly.y:392

bare_statement_for: KW_FOR scalar PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont # perly.y:411

bare_statement_for: KW_FOR my_refgen remember my_var PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont # perly.y:423

bare_statement_for: KW_FOR REFGEN refgen_topic PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont # perly.y:452

bare_statement_for: KW_FOR PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont # perly.y:474

bare_statement_format: KW_FORMAT startformsub formname formblock # perly.y:488

bare_statement_given: KW_GIVEN PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock # perly.y:504

bare_statement_if: KW_IF PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock else # perly.y:517

bare_statement_null: PERLY_SEMICOLON # perly.y:532

bare_statement_package_declaration: KW_PACKAGE BAREWORD PERLY_SEMICOLON # perly.y:540, fitted: toke.c forces an empty version token before the name, and pvm emits nothing for it
bare_statement_package_declaration: KW_PACKAGE BAREWORD BAREWORD PERLY_SEMICOLON # perly.y:540, fitted: pvm emits the name and then the version, which toke.c forces as two BAREWORDs in the other order

bare_statement_package_definition: KW_PACKAGE BAREWORD PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE # perly.y:556, fitted: toke.c forces an empty version token before the name, and pvm emits nothing for it
bare_statement_package_definition: KW_PACKAGE BAREWORD BAREWORD PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE # perly.y:556, fitted: pvm emits the name and then the version, which toke.c forces as two BAREWORDs in the other order

bare_statement_phaser: PHASER startsub optsubbody # perly.y:574

bare_statement_sub_signature: sigsub_or_method_named subname startsub subattrlist optsigsubbody # perly.y:608

bare_statement_sub_traditional: KW_SUB_named subname startsub proto subattrlist optsubbody # perly.y:638, fitted: as written; the ledger marks one line once, and the two rules after it are its fits
bare_statement_sub_traditional: KW_SUB_named startsub proto subattrlist optsubbody # perly.y:638, fitted: pvm emits BEGIN, END and their kin as one word where toke.c (toke.c:8315, really_sub) emits KW_SUB_named and the name
bare_statement_sub_traditional: KW_MY KW_SUB_named subname startsub proto subattrlist optsubbody # perly.y:638, fitted: pvm emits the my, our or state of a lexical sub, which toke.c reads silently (yyl_my calls yyl_sub, toke.c:7577)

bare_statement_try_catch: KW_TRY mblock KW_CATCH remember catch_paren mblock finally # perly.y:662, fitted: catch_paren: empty (perly.y:812) is excluded, so a catch has a variable

bare_statement_unless: KW_UNLESS PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock else # perly.y:684

bare_statement_until: KW_UNTIL PERLY_PAREN_OPEN remember iexpr PERLY_PAREN_CLOSE mintro mblock cont # perly.y:699

bare_statement_utilize: KW_USE_or_NO startsub BAREWORD optlistexpr PERLY_SEMICOLON # perly.y:714, fitted: toke.c forces an empty version token before the module name, and pvm emits nothing for it
bare_statement_utilize: KW_USE_or_NO startsub BAREWORD BAREWORD optlistexpr PERLY_SEMICOLON # perly.y:714, fitted: pvm emits the module and then its version, which toke.c forces first, in the other order, as two BAREWORDs; use VERSION; and no VERSION; are the rule above with the version as its BAREWORD

bare_statement_when: KW_WHEN PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock # perly.y:732

bare_statement_while: KW_WHILE PERLY_PAREN_OPEN remember texpr PERLY_PAREN_CLOSE mintro mblock cont # perly.y:744

bare_statement_yadayada: YADAYADA PERLY_SEMICOLON # perly.y:759

sigsub_or_method_named: KW_SUB_named_sig # perly.y:768, fitted: as written; the ledger marks one line once, and the next rule is its fit
sigsub_or_method_named: KW_MY KW_SUB_named_sig # perly.y:768, fitted: pvm emits the my, our or state of a lexical sub, which toke.c reads silently (yyl_my calls yyl_sub, toke.c:7577)

sigsub_or_method_named: KW_METHOD_named # perly.y:770, fitted: as written; the ledger marks one line once, and the next rule is its fit
sigsub_or_method_named: KW_MY KW_METHOD_named # perly.y:770, fitted: pvm emits the my, our or state of a lexical method, which toke.c replaces by passing KEY_method to yyl_sub (toke.c:7580)

block: PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE # perly.y:775

empty: # perly.y:783

formblock: PERLY_EQUAL_SIGN remember FORMRBRACK # perly.y:787, fitted: pvm emits a format's picture lines, argument lines and closing . as one FormatBody token (toke.c's PERLY_SEMICOLON FORMRBRACK formstmtseq PERLY_SEMICOLON PERLY_DOT), so the token is FORMRBRACK and formstmtseq, formline and formarg are excluded folded-into-token

remember: # perly.y:794

mblock: PERLY_BRACE_OPEN mremember stmtseq PERLY_BRACE_CLOSE # perly.y:799

mremember: # perly.y:806

# perly.y:812 catch_paren: empty

catch_paren: PERLY_PAREN_OPEN scalar PERLY_PAREN_CLOSE # perly.y:815

stmtseq: empty # perly.y:825

stmtseq: stmtseq fullstmt # perly.y:826

# perly.y:836 formstmtseq: empty

# perly.y:837 formstmtseq: formstmtseq formline

fullstmt: barestmt # perly.y:846

fullstmt: labfullstmt # perly.y:850

labfullstmt: LABEL PERLY_COLON barestmt # perly.y:854, fitted: toke.c's LABEL token includes its colon, and pvm emits the colon as a token of its own

labfullstmt: LABEL PERLY_COLON labfullstmt # perly.y:861, fitted: toke.c's LABEL token includes its colon, and pvm emits the colon as a token of its own

barestmt: PLUGSTMT startanonsub subbody # perly.y:878, fitted: perl's plugin parses the block itself (XS::Parse::Keyword's XPK_ANONSUB) and gives the parser its op; the word stands for PLUGSTMT

barestmt: bare_statement_block # perly.y:879

barestmt: bare_statement_class_declaration # perly.y:880

barestmt: bare_statement_class_definition # perly.y:881

barestmt: bare_statement_default # perly.y:882

barestmt: bare_statement_defer # perly.y:883

barestmt: bare_statement_expression # perly.y:884

barestmt: bare_statement_field_declaration # perly.y:885

barestmt: bare_statement_for # perly.y:886

barestmt: bare_statement_format # perly.y:887

barestmt: bare_statement_given # perly.y:888

barestmt: bare_statement_if # perly.y:889

barestmt: bare_statement_null # perly.y:890

barestmt: bare_statement_package_declaration # perly.y:891

barestmt: bare_statement_package_definition # perly.y:892

barestmt: bare_statement_phaser # perly.y:893

barestmt: bare_statement_sub_signature # perly.y:894

barestmt: bare_statement_sub_traditional # perly.y:895

barestmt: bare_statement_try_catch # perly.y:896

barestmt: bare_statement_unless # perly.y:897

barestmt: bare_statement_until # perly.y:898

barestmt: bare_statement_utilize # perly.y:899

barestmt: bare_statement_when # perly.y:900

barestmt: bare_statement_while # perly.y:901

barestmt: bare_statement_yadayada # perly.y:902

# perly.y:906 formline: THING formarg

# perly.y:924 formarg: empty

# perly.y:925 formarg: FORMLBRACK stmtseq FORMRBRACK

condition: expr # perly.y:929

# perly.y:933 sideff: error

sideff: expr # perly.y:935

sideff: expr KW_IF condition # perly.y:937

sideff: expr KW_UNLESS condition # perly.y:940

sideff: expr KW_WHILE condition # perly.y:943

sideff: expr KW_UNTIL iexpr # perly.y:945

sideff: expr KW_FOR condition # perly.y:947

sideff: expr KW_WHEN condition # perly.y:950

else: empty # perly.y:956

else: KW_ELSE mblock # perly.y:957

else: KW_ELSIF PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock else # perly.y:962

cont: empty # perly.y:973

cont: KW_CONTINUE block # perly.y:974

finally: # perly.y:979

finally: KW_FINALLY block # perly.y:981

mintro: # perly.y:986

nexpr: empty # perly.y:993

nexpr: sideff # perly.y:994

texpr: # perly.y:998

texpr: expr # perly.y:1002

iexpr: expr # perly.y:1006

mexpr: expr # perly.y:1011

mnexpr: nexpr # perly.y:1015

formname: BAREWORD # perly.y:1019

formname: empty # perly.y:1020

startsub: # perly.y:1023

startanonsub: # perly.y:1029

startanonmethod: # perly.y:1034

startformsub: # perly.y:1039

subname: BAREWORD # perly.y:1045

subname: PRIVATEREF # perly.y:1046

proto: empty # perly.y:1051

proto: PROTOTYPE # perly.y:1052

subattrlist: empty # perly.y:1057

subattrlist: COLONATTR attr attrs # perly.y:1058, fitted: the attrlist fit (perly.y:1070): each attribute is a word with its argument, if any, in parentheses
subattrlist: COLONATTR attr attrs COLONATTR # perly.y:1058, fitted: the attrlist fit (perly.y:1070): perl accepts one colon after the attributes, which toke.c leaves out of its ATTRLIST

subattrlist: COLONATTR # perly.y:1065

attrlist: COLONATTR attr attrs # perly.y:1070, fitted: pvm emits each attribute as a word after its colon with its argument, if any, inside parentheses, where toke.c delivers one ATTRLIST; one token of argument
attrlist: COLONATTR attr attrs COLONATTR # perly.y:1070, fitted: perl accepts one colon after the attributes, which toke.c leaves out of its ATTRLIST
attr: ATTRLIST # perly.y:1070, fitted: the attribute words and their arguments, which toke.c delivers as one ATTRLIST
attr: ATTRLIST PROTOTYPE # perly.y:1070, fitted: pvm emits the argument of the prototype attribute as one Prototype token, as toke.c's opaque argument
attr: ATTRLIST PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1070, fitted: the attribute words and their arguments, which toke.c delivers as one ATTRLIST
attr: ATTRLIST PERLY_PAREN_OPEN ATTRLIST PERLY_PAREN_CLOSE # perly.y:1070, fitted: the attribute words and their arguments, which toke.c delivers as one ATTRLIST
attr: ATTRLIST PERLY_PAREN_OPEN ATTRLIST ATTRLIST PERLY_PAREN_CLOSE # perly.y:1070, fitted: a class and its version, isa(Base 1.2), in the argument toke.c delivers as one ATTRLIST
attrs: empty # perly.y:1070, fitted: the attribute words and their arguments, which toke.c delivers as one ATTRLIST
attrs: attrs COLONATTR attr # perly.y:1070, fitted: the attribute words and their arguments, which toke.c delivers as one ATTRLIST
attrs: attrs attr # perly.y:1070, fitted: the attribute words and their arguments, which toke.c delivers as one ATTRLIST

attrlist: COLONATTR # perly.y:1072

optattrlist: empty # perly.y:1077

optattrlist: attrlist # perly.y:1078

sigvar: # perly.y:1087

# perly.y:1089 sigvar: PRIVATEREF

sigslurpsigil: PERLY_SNAIL # perly.y:1094

sigslurpsigil: PERLY_PERCENT_SIGN # perly.y:1096

sigslurpelem: sigslurpsigil sigvar # perly.y:1100

# perly.y:1105 sigslurpelem: sigslurpsigil sigvar ASSIGNOP

# perly.y:1109 sigslurpelem: sigslurpsigil sigvar ASSIGNOP term

optcolon: # perly.y:1115

optcolon: PERLY_COLON # perly.y:1117

sigscalarelem: optcolon PERLY_DOLLAR sigvar # perly.y:1123

sigscalarelem: optcolon PERLY_DOLLAR sigvar ASSIGNOP optsigscalardefault # perly.y:1133

optsigscalardefault: # perly.y:1146

optsigscalardefault: term # perly.y:1148

sigelem: sigscalarelem # perly.y:1153

sigelem: sigslurpelem # perly.y:1155

siglist: siglist PERLY_COMMA # perly.y:1163

siglist: siglist PERLY_COMMA sigelem # perly.y:1164

siglist: sigelem %prec PREC_LOW # perly.y:1165

optsiglist: empty # perly.y:1170

optsiglist: siglist # perly.y:1171

optsubsignature: empty # perly.y:1176

optsubsignature: subsignature # perly.y:1177

subsignature: PERLY_PAREN_OPEN subsigguts PERLY_PAREN_CLOSE # perly.y:1181

subsigguts: optsiglist # perly.y:1185

optsubbody: subbody # perly.y:1218

optsubbody: PERLY_SEMICOLON # perly.y:1219

subbody: remember PERLY_BRACE_OPEN stmtseq PERLY_BRACE_CLOSE # perly.y:1224

optsigsubbody: sigsubbody # perly.y:1236

optsigsubbody: PERLY_SEMICOLON # perly.y:1237

sigsubbody: remember optsubsignature PERLY_BRACE_OPEN stmtseq PERLY_BRACE_CLOSE # perly.y:1241

expr: expr ANDOP expr # perly.y:1254

expr: expr PLUGIN_LOGICAL_AND_LOW_OP expr # perly.y:1256

expr: expr OROP expr # perly.y:1258

expr: expr PLUGIN_LOGICAL_OR_LOW_OP expr # perly.y:1260

expr: listexpr %prec PREC_LOW # perly.y:1262

listexpr: listexpr PERLY_COMMA # perly.y:1266

listexpr: listexpr PERLY_COMMA term # perly.y:1268

listexpr: term %prec PREC_LOW # perly.y:1273

listop: LSTOP indirob listexpr # perly.y:1277

listop: BLKLSTOP block listexpr # perly.y:1281

listop: FUNC PERLY_PAREN_OPEN indirob expr PERLY_PAREN_CLOSE # perly.y:1285

listop: term ARROW methodname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE # perly.y:1289

listop: term ARROW methodname # perly.y:1295

listop: term ARROW PERLY_AMPERSAND subname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE # perly.y:1300

listop: term ARROW PERLY_AMPERSAND subname # perly.y:1306

listop: METHCALL0 indirob optlistexpr # perly.y:1312

listop: METHCALL indirob PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE # perly.y:1318

listop: LSTOP optlistexpr # perly.y:1324

listop: FUNC PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE # perly.y:1326

listop: FUNC # perly.y:1328, fitted: pvm emits a string, command, heredoc opener or readline and its interior as one Quote, HeredocOpen or Readline token (toke.c's FUNC SUBLEXSTART optexpr SUBLEXEND), which stands for them all as FUNC

listop: LSTOPSUB startanonsub block optlistexpr %prec LSTOP # perly.y:1330

methodname: METHCALL0 # perly.y:1344

methodname: scalar # perly.y:1345

subscripted: gelem PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE # perly.y:1349, fitted: the ; before } is toke.c's, not the source's

subscripted: scalar PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1353

subscripted: term ARROW PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1356

subscripted: subscripted PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1361

subscripted: scalar PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE # perly.y:1366, fitted: the ; before } is toke.c's, not the source's

subscripted: term ARROW PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE # perly.y:1369, fitted: the ; before } is toke.c's, not the source's

subscripted: subscripted PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE # perly.y:1373, fitted: the ; before } is toke.c's, not the source's

subscripted: term ARROW PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1377

subscripted: term ARROW PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE # perly.y:1383

subscripted: subscripted PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE # perly.y:1391

subscripted: subscripted PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1398

subscripted: PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1404

subscripted: QWLIST PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1406

subscripted: PERLY_PAREN_OPEN PERLY_PAREN_CLOSE PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1408

termbinop: term PLUGIN_HIGH_OP term # perly.y:1413

termbinop: term ASSIGNOP term # perly.y:1415

termbinop: term PLUGIN_ASSIGN_OP term # perly.y:1417

termbinop: term POWOP term # perly.y:1419

termbinop: term PLUGIN_POW_OP term # perly.y:1421

termbinop: term MULOP term # perly.y:1423

termbinop: term PLUGIN_MUL_OP term # perly.y:1428

termbinop: term ADDOP term # perly.y:1430

termbinop: term PLUGIN_ADD_OP term # perly.y:1432

termbinop: term SHIFTOP term # perly.y:1434

termbinop: termrelop %prec PREC_LOW # perly.y:1436

termbinop: termeqop %prec PREC_LOW # perly.y:1438

termbinop: term BITANDOP term # perly.y:1440

termbinop: term BITOROP term # perly.y:1442

termbinop: term DOTDOT term # perly.y:1444

termbinop: term ANDAND term # perly.y:1446

termbinop: term PLUGIN_LOGICAL_AND_OP term # perly.y:1448

termbinop: term OROR term # perly.y:1450

termbinop: term PLUGIN_LOGICAL_OR_OP term # perly.y:1452

termbinop: term DORDOR term # perly.y:1454

termbinop: term MATCHOP term # perly.y:1456

termbinop: term PLUGIN_LOW_OP term # perly.y:1458

termrelop: relopchain %prec PREC_LOW # perly.y:1462

termrelop: term NCRELOP term # perly.y:1464

# perly.y:1466 termrelop: termrelop NCRELOP

# perly.y:1468 termrelop: termrelop CHRELOP

termrelop: term PLUGIN_REL_OP term # perly.y:1470

relopchain: term CHRELOP term # perly.y:1474

relopchain: relopchain CHRELOP term # perly.y:1476

termeqop: eqopchain %prec PREC_LOW # perly.y:1480

termeqop: term NCEQOP term # perly.y:1482

# perly.y:1484 termeqop: termeqop NCEQOP

# perly.y:1486 termeqop: termeqop CHEQOP

eqopchain: term CHEQOP term # perly.y:1490

eqopchain: eqopchain CHEQOP term # perly.y:1492

termunop: PERLY_MINUS term %prec UMINUS # perly.y:1497

termunop: PERLY_PLUS term %prec UMINUS # perly.y:1499

termunop: PERLY_EXCLAMATION_MARK term # perly.y:1502

termunop: PERLY_TILDE term # perly.y:1504

termunop: term POSTINC # perly.y:1506

termunop: term POSTDEC # perly.y:1509

# perly.y:1512 termunop: term POSTJOIN

termunop: PREINC term # perly.y:1523

termunop: PREDEC term # perly.y:1526

anonymous: PERLY_BRACKET_OPEN optexpr PERLY_BRACKET_CLOSE # perly.y:1534

anonymous: HASHBRACK optexpr PERLY_BRACE_CLOSE %prec PERLY_PAREN_OPEN # perly.y:1536, fitted: the ; before } is toke.c's, not the source's

anonymous: KW_SUB_anon startanonsub proto subattrlist subbody %prec PERLY_PAREN_OPEN # perly.y:1538

# perly.y:1541 anonymous: KW_SUB_anon startanonsub proto subattrlist

anonymous: KW_SUB_anon_sig startanonsub subattrlist sigsubbody %prec PERLY_PAREN_OPEN # perly.y:1543

# perly.y:1546 anonymous: KW_SUB_anon_sig startanonsub subattrlist

anonymous: KW_METHOD_anon startanonmethod subattrlist sigsubbody %prec PERLY_PAREN_OPEN # perly.y:1548, fitted: as written; the ledger marks one line once, and the next rule is its fit
anonymous: KW_MY KW_METHOD_anon startanonmethod subattrlist sigsubbody %prec PERLY_PAREN_OPEN # perly.y:1548, fitted: pvm emits the my, our or state of a lexical method, which toke.c replaces by passing KEY_method to yyl_sub (toke.c:7580)

# perly.y:1553 anonymous: KW_METHOD_anon startanonmethod subattrlist

termdo: KW_DO term %prec UNIOP # perly.y:1558

termdo: KW_DO block %prec PERLY_PAREN_OPEN # perly.y:1560

term: termbinop # perly.y:1564

term: termunop # perly.y:1565

term: anonymous # perly.y:1566

term: termdo # perly.y:1567

term: term PERLY_QUESTION_MARK term PERLY_COLON term # perly.y:1568

term: REFGEN term # perly.y:1570

term: myattrterm %prec UNIOP # perly.y:1572

term: KW_LOCAL term %prec UNIOP # perly.y:1574

term: PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE # perly.y:1576

term: QWLIST # perly.y:1578

term: PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1580

term: scalar %prec PERLY_PAREN_OPEN # perly.y:1582

term: star %prec PERLY_PAREN_OPEN # perly.y:1584

term: hsh %prec PERLY_PAREN_OPEN # perly.y:1586

term: ary %prec PERLY_PAREN_OPEN # perly.y:1588

term: arylen %prec PERLY_PAREN_OPEN # perly.y:1590

term: subscripted # perly.y:1592

term: sliceme PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1594

term: kvslice PERLY_BRACKET_OPEN expr PERLY_BRACKET_CLOSE # perly.y:1604

term: sliceme PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE # perly.y:1614, fitted: the ; before } is toke.c's, not the source's

term: kvslice PERLY_BRACE_OPEN expr PERLY_BRACE_CLOSE # perly.y:1624, fitted: the ; before } is toke.c's, not the source's

term: THING %prec PERLY_PAREN_OPEN # perly.y:1634

term: amper # perly.y:1636

term: amper PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1638

term: amper PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE # perly.y:1641

term: NOAMP optlistexpr # perly.y:1646, fitted: toke.c emits a zero-width NOAMP and then the word as subname (toke.c:7980-7987); pvm emits the word alone, which stands for both as NOAMP

term: term ARROW CAST_STAR # perly.y:1650, fitted: pvm emits $* after -> as one Variable token, the cast terminal its star

term: term ARROW CAST_SNAIL # perly.y:1652, fitted: pvm emits @* after -> as one Variable token, the cast terminal its sigil

term: term ARROW CAST_PERCENT_SIGN # perly.y:1654, fitted: pvm emits %* after -> as one Variable token, the cast terminal its sigil

term: term ARROW PERLY_AMPERSAND # perly.y:1656, fitted: pvm emits &* after -> as one Variable token

term: term ARROW CAST_STAR %prec PERLY_PAREN_OPEN # perly.y:1659, fitted: pvm emits ** after -> as one Variable token, the cast terminal its first star

term: LOOPEX # perly.y:1661

term: LOOPEX term # perly.y:1664

term: NOTOP listexpr # perly.y:1666

term: UNIOP # perly.y:1668

term: UNIOP block # perly.y:1670

term: UNIOP term # perly.y:1672

term: KW_REQUIRE # perly.y:1674

term: KW_REQUIRE term # perly.y:1676

term: UNIOPSUB # perly.y:1678

term: UNIOPSUB term # perly.y:1680

term: FUNC0 # perly.y:1683

term: FUNC0 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1685

term: FUNC0OP # perly.y:1687

term: FUNC0OP PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1689

term: FUNC0SUB # perly.y:1691

term: FUNC1 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1693

term: FUNC1 PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE # perly.y:1697

term: PMFUNC # perly.y:1699, fitted: pvm emits a pattern, substitution or transliteration and its interior, replacement included, as one Quote token (toke.c's PMFUNC SUBLEXSTART listexpr optrepl SUBLEXEND), which stands for them all as PMFUNC, so optrepl is excluded folded-into-token

term: BAREWORD # perly.y:1712

term: listop # perly.y:1713

term: PLUGEXPR term %prec ASSIGNOP # perly.y:1714, fitted: perl's plugin parses the operand itself (XS::Parse::Keyword's XPK_TERMEXPR, all that binds tighter than a comma) and gives the parser its op; the word stands for PLUGEXPR

myattrterm: KW_MY myterm attrlist # perly.y:1719

myattrterm: KW_MY myterm # perly.y:1721

myattrterm: KW_MY REFGEN myterm attrlist # perly.y:1723

myattrterm: KW_MY REFGEN term # perly.y:1725

myterm: PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE # perly.y:1730

myterm: PERLY_PAREN_OPEN PERLY_PAREN_CLOSE # perly.y:1732

myterm: scalar %prec PERLY_PAREN_OPEN # perly.y:1735

myterm: hsh %prec PERLY_PAREN_OPEN # perly.y:1737

myterm: ary %prec PERLY_PAREN_OPEN # perly.y:1739

fieldvar: scalar %prec PERLY_PAREN_OPEN # perly.y:1744

fieldvar: hsh %prec PERLY_PAREN_OPEN # perly.y:1749

fieldvar: ary %prec PERLY_PAREN_OPEN # perly.y:1754

fielddecl: KW_FIELD fieldvar optattrlist # perly.y:1762

fielddecl: KW_FIELD fieldvar optattrlist ASSIGNOP term # perly.y:1769

optlistexpr: empty %prec PREC_LOW # perly.y:1787

optlistexpr: listexpr %prec PREC_LOW # perly.y:1788

optexpr: empty # perly.y:1792

optexpr: expr # perly.y:1793

# perly.y:1797 optrepl: empty

# perly.y:1798 optrepl: PERLY_SLASH expr

my_scalar: scalar # perly.y:1803

list_of_itervars: list_of_itervars PERLY_COMMA # perly.y:1808

list_of_itervars: list_of_itervars PERLY_COMMA scalar # perly.y:1810

list_of_itervars: list_of_itervars PERLY_COMMA REFGEN my_var # perly.y:1814

list_of_itervars: scalar %prec PREC_LOW # perly.y:1818

list_of_itervars: REFGEN my_var %prec PREC_LOW # perly.y:1819

my_list_of_itervars: list_of_itervars # perly.y:1825

my_var: scalar # perly.y:1829

my_var: ary # perly.y:1830

my_var: hsh # perly.y:1831

refgen_topic: my_var # perly.y:1834

refgen_topic: amper # perly.y:1835

my_refgen: KW_MY REFGEN # perly.y:1838

my_refgen: REFGEN KW_MY # perly.y:1839

amper: PERLY_AMPERSAND indirob # perly.y:1842, fitted: as written; the ledger marks one line once, and the next rule is its fit
amper: PRIVATEREF # perly.y:1842, fitted: toke.c emits a zero-width PERLY_AMPERSAND and then the word as BAREWORD or PRIVATEREF before a ( (toke.c:8195-8211); pvm emits the word alone, which stands for both as PRIVATEREF, a terminal no word ending in :: carries

scalar: PERLY_DOLLAR # perly.y:1846, fitted: pvm emits the sigil and the name as one Variable token
scalar: CAST_DOLLAR indirob # perly.y:1846, fitted: pvm emits a cast's sigil as its own DerefSigil token, mapped to the cast terminal

ary: PERLY_SNAIL # perly.y:1850, fitted: pvm emits the sigil and the name as one Variable token
ary: CAST_SNAIL indirob # perly.y:1850, fitted: pvm emits a cast's sigil as its own DerefSigil token, mapped to the cast terminal

hsh: PERLY_PERCENT_SIGN # perly.y:1856, fitted: pvm emits the sigil and the name as one Variable token
hsh: CAST_PERCENT_SIGN indirob # perly.y:1856, fitted: pvm emits a cast's sigil as its own DerefSigil token, mapped to the cast terminal

arylen: DOLSHARP # perly.y:1862, fitted: pvm emits the sigil and the name as one Variable token, $# its sigil
arylen: CAST_DOLSHARP indirob # perly.y:1862, fitted: pvm emits $# before a block as its own DerefSigil token, mapped to the cast terminal

arylen: term ARROW DOLSHARP # perly.y:1864, fitted: pvm emits $#* after -> as one Variable token

star: PERLY_STAR indirob # perly.y:1868

sliceme: ary # perly.y:1872

sliceme: term ARROW PERLY_SNAIL # perly.y:1873

kvslice: hsh # perly.y:1877

kvslice: term ARROW PERLY_PERCENT_SIGN # perly.y:1878

gelem: star # perly.y:1882

gelem: term ARROW PERLY_STAR # perly.y:1883

indirob: BAREWORD # perly.y:1888

indirob: scalar %prec PREC_LOW # perly.y:1890

indirob: block # perly.y:1892

indirob: PRIVATEREF # perly.y:1895
`

// parenOpen and blockOpen are the next tokens that tell toke.c's FUNC1 from UNIOP and KW_CONTINUE from FUNC0;
// fatComma turns a word before it into a bareword (yyl_keylookup checks for => before any keyword).
var (
	fatComma   = Neighbour{Kind: lexer.Operator, Text: "=>"}
	parenOpen  = Neighbour{Kind: lexer.Operator, Text: "("}
	blockOpen  = Neighbour{Kind: lexer.Operator, Text: "{", OpensBlock: true, Brace: BraceBlock}
	blockClose = Neighbour{Kind: lexer.CloseBracket, Text: "}", OpensBlock: true}
	// hashOpen is a { the lexer took for an anonymous hash's.
	hashOpen = Neighbour{Kind: lexer.Operator, Text: "{", Brace: BraceHash}

	// The NotNext lists that name one of them.
	nextNotParen, nextNotBlock = []Neighbour{parenOpen}, []Neighbour{blockOpen}

	// declarators are the words after which a variable is declared and a : may start its attributes.
	declarators = []Neighbour{{Kind: lexer.Word, Text: "my"}, {Kind: lexer.Word, Text: "our"}, {Kind: lexer.Word, Text: "state"}}

	forWords = []Neighbour{{Kind: lexer.Word, Text: "for"}, {Kind: lexer.Word, Text: "foreach"}}

	// otherWord is a word no class names, as the next token: a keyword is never intuit_method's class name.
	otherWord = Neighbour{Kind: lexer.Word, Text: OtherWord}

	// sortParen is the ( right after sort, which toke.c reads as sort's own.
	sortParen = Neighbour{Kind: lexer.Operator, Text: "(", SortParen: true}

	// sortIndirob are the tokens after which toke.c reads a bareword as the sort sub's name and leaves PL_expect at
	// XTERM, a declared sub or not (yyl_just_a_word, toke.c:8158-8167, "indir obj regardless for sort"): sort, and the (
	// after it. After the other list operators that take a filehandle the bareword is one only when no sub of that
	// name is declared (`!c.cv`), which scope decides, so there it completes a term as any bareword may.
	sortIndirob = []Neighbour{{Kind: lexer.Word, Text: "sort"}, sortParen}

	// forcedName are require and the loop exits, after which toke.c forces the word to BAREWORD unless it is a keyword
	// (force_word's CHECK_KEYWORD, toke.c:7407 and LOOPX), so x there is still a word toke.c lexes itself.
	forcedName = []Neighbour{{Kind: lexer.Word, Text: "require"}, {Kind: lexer.Word, Text: "next"}, {Kind: lexer.Word, Text: "last"},
		{Kind: lexer.Word, Text: "redo"}, {Kind: lexer.Word, Text: "dump"}, {Kind: lexer.Word, Text: "goto"}}

	// doWord is do, after which toke.c forces the word to a name only before a ( and unless it is a keyword or CORE
	// (yyl_do, toke.c:7515-7528), so `do foo;` and `do foo 1;` stay scope's and `do x(1)` is a call.
	doWord = Neighbour{Kind: lexer.Word, Text: "do"}

	// forcedWord are the tokens after which toke.c makes the word that follows a name, never a call: forcedName, sort
	// and -> (force_word, toke.c:9042, 6296), & (pending_ident, toke.c:6949), a glob's * (yyl_star), and sub, method, package,
	// class, use, no and format (yyl_sub, toke.c:8859, 8379, tokenize_use, KEY_format). The scope-decided readings of a word leave them out.
	forcedWord = append(append(slices.Clone(sortIndirob), forcedName...), namedWord...)

	// namedWord are the tokens of forcedWord after which even a keyword is a name: sort's and forcedName's are not.
	namedWord = []Neighbour{{Kind: lexer.Operator, Text: "->"}, {Kind: lexer.FuncSigil}, {Kind: lexer.Operator, Text: "*", Glob: true},
		{Kind: lexer.Word, Text: "sub"}, {Kind: lexer.Word, Text: "package"}, {Kind: lexer.Word, Text: "class"}, {Kind: lexer.Word, Text: "method"}, {Kind: lexer.Word, Text: "use"}, {Kind: lexer.Word, Text: "no"},
		{Kind: lexer.Word, Text: "format"}}

	// xForced are the tokens after which x before a ( is no call: forcedWord but forcedName, which leaves a keyword alone.
	xForced = append(slices.Clone(sortIndirob), namedWord...)

	// nextUndecided are the next tokens that decide a word whatever is declared: => makes it BAREWORD (toke.c:8176)
	// and ( the zero-width & and its name (toke.c:8195-8211), so a scope-decided reading follows neither.
	nextUndecided = []Neighbour{fatComma, parenOpen}

	// callForced are the tokens after which a word before a ( is no call: forcedWord and do.
	callForced = append(slices.Clone(forcedWord), doWord)

	// keywordsAndCORE are the words yyl_do does not force before a (.
	keywordsAndCORE = append(lexer.Keywords(), "CORE")

	// keywordsButX are the keywords other than x, which toke.c's KEY_x makes a word when no operator is expected.
	keywordsButX = slices.DeleteFunc(slices.Clone(lexer.Keywords()), func(s string) bool { return s == "x" })

	// stateStarts are the tokens after which toke.c has PL_expect at XSTATE: a file's start, a `;`, a block's
	// `{`, a block's `}`, a format's picture and a label's colon (the neighbour flags that colon, since a bare one may be an
	// attribute list's: `my $y : for our ($x);` is legal).
	// shortcut: a do, eval or anonymous-sub block's `}` reads as a statement start because the lexer does not mark
	// what a `}` closes (01a1a422-9176-7153-8625-6535b483a4b4); upgrade when it does.
	stateStarts = []Neighbour{Boundary, {Kind: lexer.Semicolon}, blockOpen, blockClose,
		{Kind: lexer.Operator, Text: ":", Label: true}, {Kind: lexer.FormatBody}}

	// subscriptBrace and notHashBrace mirror ClassOf's brace decision, and the three change together: after a
	// variable, a closing bracket or `->` a `{` the lexer did not open as a block is a subscript's, and after a
	// deref sigil a block's, never an anonymous hash's. ClassOf's `)` and term-following-variable cases are not
	// listed: the lexer opens every `{` after them as a block, so no key reaches them here; nor is its name case,
	// since a neighbour cannot name every word (the subscript's { past a glob's name has its own class).
	// notHashBrace also lists a sub's `&` and a glob's `*`, after which a `{` is a block's too (yyl_ampersand's and
	// yyl_star's PREREF); ClassOf leaves those Hash, which no key reads, since only a word's Next tells the two apart.
	subscriptBrace = []Neighbour{
		{Kind: lexer.Variable}, {Kind: lexer.Operator, Text: "->"},
		{Kind: lexer.CloseBracket, Text: "]"}, {Kind: lexer.CloseBracket, Text: "}"},
		{Kind: lexer.Variable, Array: true},
	}
	notHashBrace = append(slices.Clone(subscriptBrace), derefSigil, funcSigil, globStar)

	// A word alone in a subscript's braces, after a minus or not (toke.c:6656-6679), is the Lone class's key.
	subscriptOpen  = Neighbour{Kind: lexer.Operator, Text: "{", Brace: BraceSubscript}
	subscriptClose = Neighbour{Kind: lexer.CloseBracket, Text: "}"}
	minus          = Neighbour{Kind: lexer.Operator, Text: "-"}

	// After ->, toke.c's XPOSTDEREF reads a sigil and a star as a postfix dereference (`->@*`, S_postderef), which pvm
	// emits as one Variable token; a bare sigil there opens a slice. So a variable's head classes leave -> out, and
	// classes keyed on its text after -> take it.
	arrow      = Neighbour{Kind: lexer.Operator, Text: "->"}
	afterArrow = []Neighbour{arrow}
	// globStar is a * toke.c's yyl_star reads as a glob's sigil, after which a { opens a block (PREREF, PL_expect XREF),
	// and two tokens after which, past the glob's name, a subscript's (TERM, PL_expect XOPERATOR).
	globStar = Neighbour{Kind: lexer.Operator, Text: "*", Glob: true}
	// derefSigil is the sigil of a cast and funcSigil a sub's &, a { after either of which opens a block (`${ $x }`, `&{ $c }`).
	derefSigil = Neighbour{Kind: lexer.DerefSigil}
	funcSigil  = Neighbour{Kind: lexer.FuncSigil}
	// nextNotClose is a `{` with its `}` right after it, which yyl_leftcurly reads as HASHBRACK after a sigil.
	nextNotClose = []Neighbour{subscriptClose}
)

// CastTerminals are the fitted terminals perly.y does not declare, each with the perly.y sigil it stands for: perigrin's
// ruling "Fitted cast terminal", an extension of spec §7 (see CAST_DOLLAR below). No other terminal is fitted.
var CastTerminals = map[string]string{
	"CAST_DOLLAR": "PERLY_DOLLAR", "CAST_DOLSHARP": "DOLSHARP", "CAST_PERCENT_SIGN": "PERLY_PERCENT_SIGN", "CAST_SNAIL": "PERLY_SNAIL",
	"CAST_STAR": "PERLY_STAR",
}

// boundTerminals are the generator's only facts keyed by spelling, 13 names. perly.y's terminals that differ from their
// level-mates only in the op perl builds are each bound by name to the CORE.tpm operator it stands for: perigrin, "Bind
// by name in perly.go (Recommended)". The class, fixity, associativity and chaining DeriveCORE reads reach every other
// operator's terminal. ~. is ~'s string form, which toke.c reads as PERLY_TILDE too. Two builtin facts CORE.tpm cannot
// state are bound to their sub, which then takes that terminal alone: perigrin, "Bind 5 names in perly.go
// (Recommended)". A sub's shape (deriveBuiltins) reaches every other builtin's terminal.
var boundTerminals = []Binding{
	{"DORDOR", "infix", "//"},                                // perly.y:1454, beside OROR's || and ^^
	{"PREDEC", "prefix", "--"}, {"POSTDEC", "postfix", "--"}, // perly.y:1526 and :1509, beside ++'s
	{"PERLY_MINUS", "prefix", "-"}, {"PERLY_PLUS", "prefix", "+"}, {"PERLY_EXCLAMATION_MARK", "prefix", "!"},
	{"PERLY_TILDE", "prefix", "~"}, {"PERLY_TILDE", "prefix", "~."}, {"REFGEN", "prefix", "\\"}, // perly.y:1497-1504, :1570
	// toke.c's FUN0OP (toke.c:263), perly.y:1687-1689: niladic as __CLASS__'s FUN0, yielding an op
	{"FUNC0OP", "sub", "__FILE__"}, {"FUNC0OP", "sub", "__LINE__"}, {"FUNC0OP", "sub", "__PACKAGE__"}, {"FUNC0OP", "sub", "__SUB__"},
	{"LSTOP", "sub", "return"}, // toke.c's OLDLOP: LSTOP before ( too, so `return (1) + 2` returns 3
}

// undeclaredPrecedence are perly.y's precedence tokens CORE.tpm does not declare, each placed by a CORE.tpm operator
// named here (M1a §5.3), never by a level number, so renumbering the levels moves none. A shape level is named by its
// fixity alone. A library operator's PLUGIN_* terminal joins the level of its class without an anchor (plugopLevels);
// LOW, REL and HIGH, which perl.h places between levels, are anchored. POSTJOIN, beside ++ in perly.y:177, is left out:
// its one rule, perly.y:1512, is excluded interpolation-only.
var undeclaredPrecedence = []Anchor{
	{"infix", "or", "looser", []Level{{Assoc: "nonassoc", Tokens: []string{"PREC_LOW"}, Cite: "perly.y:150"},
		{Assoc: "nonassoc", Tokens: []string{"LOOPEX"}, Cite: "perly.y:151"},
		{Assoc: "nonassoc", Tokens: []string{"PLUGIN_LOW_OP"}, Cite: "perly.y:153"}}},
	{"listop", "", "with", []Level{{Tokens: []string{"LSTOP", "LSTOPSUB", "BLKLSTOP"}, Cite: "perly.y:157"}}},
	{"infix", "=", "tighter", []Level{{Assoc: "right", Tokens: []string{"PERLY_QUESTION_MARK", "PERLY_COLON"}, Cite: "perly.y:160"}}},
	{"infix", "<", "tighter", []Level{{Assoc: "nonassoc", Tokens: []string{"PLUGIN_REL_OP"}, Cite: "perly.y:168"}}},
	{"unary", "", "with", []Level{{Tokens: []string{"UNIOP", "UNIOPSUB"}, Cite: "perly.y:169"}}},
	{"infix", "<<", "looser", []Level{{Assoc: "nonassoc", Tokens: []string{"KW_REQUIRE"}, Cite: "perly.y:170"}}},
	{"prefix", "!", "with", []Level{{Tokens: []string{"UMINUS"}, Cite: "perly.y:175"}}},
	{"prefix", "++", "tighter", []Level{{Assoc: "nonassoc", Tokens: []string{"PLUGIN_HIGH_OP"}, Cite: "perly.y:178"}}},
	{"infix", "->", "tighter", []Level{{Assoc: "nonassoc", Tokens: []string{"PERLY_PAREN_CLOSE"}, Cite: "perly.y:180"},
		{Assoc: "left", Tokens: []string{"PERLY_PAREN_OPEN"}, Cite: "perly.y:181"},
		{Assoc: "left", Tokens: []string{"PERLY_BRACKET_OPEN", "PERLY_BRACE_OPEN"}, Cite: "perly.y:182"}}},
}

// perlyClasses are the token classes, each declared by the terminal it admits and so
// unmoved by a rule added or removed. One placeholder comment per token perly.y
// declares (%token, %left, %right, %nonassoc) that is lexed, in the order it first
// declares it (the GRAM* selectors, PLUGEXPR, PLUGSTMT,
// the PLUGIN_* terminals, whose classes finishClasses derives, and the precedence-only PREC_LOW and UMINUS need none). A
// blank line separates neighbours, so two families' edits merge cleanly. A family
// replaces its terminals' comments with `{"TERMINAL", TokenClass{...}},`: the same
// terminal may be declared more than once, and the classes matching a token union. The builtins and operators CORE.tpm
// declares keep a placeholder here: their classes are derived from it (DeriveFromCORE), never kept here (M1a §5.3).
var perlyClasses = []ClassDecl{
	{"PERLY_AMPERSAND", TokenClass{Kind: ptr(lexer.FuncSigil)}},
	{"PERLY_AMPERSAND", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("&*"), Prev1: &arrow}},

	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(true)}},
	// The { of `sub open {` follows a word that reads a { as a hash, which limitBlockBrace takes off the class above; the sub's
	// name two tokens back makes it a block again (toke.c yyl_sub leaves PL_expect at XATTRBLOCK, toke.c:5874).
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(true), Prev2: &Neighbour{Kind: lexer.Word, Text: "sub"}}},
	// A subscript's { is the one the lexer did not open as a block, after what ClassOf makes a subscript's.
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &subscriptBrace[0], NotPrev2: afterArrow}},
	// After -> the variable may be a cast's lone $ (`->${ … }`), and an empty pair after it is HASHBRACK as after any sigil.
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &subscriptBrace[0], Prev2: &arrow, NotNext: nextNotClose}},
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &subscriptBrace[1]}},
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &subscriptBrace[2]}},
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &subscriptBrace[3]}},
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &subscriptBrace[4]}},

	// After a word no class names toke.c's METHCALL0 leaves PL_expect at XBLOCKTERM (toke.c:8215), so the { is a block
	// whatever the lexer decided; a declared sub's would be a hash, which scope decides, so the hash reading stays.
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &otherWord}},

	// A cast's {, a &'s and a glob's (`${ $x }`, `&{ $c }`, `*{"g"}`) open a block, indirob's; past a glob's name the { is a
	// subscript's.
	// An empty pair after a sigil is toke.c's HASHBRACK (yyl_leftcurly, toke.c:6706-6715), which no rule takes after one, so
	// perl refuses `${}`; the { there admits nothing. Past a glob's name it is an empty subscript, which the grammar refuses.
	// shortcut: the empty pair's { is unmapped rather than HASHBRACK, since perl refuses every file that has one and no -DT
	// capture can see such a class; upgrade if a reviewed tdt-unseen list takes it.
	// shortcut: `${ {} }` (any sigil's, after -> too) reads as a block holding a hash, where toke.c's scan_ident takes
	// `${ {` as the variable `{`; internal/lexer emits a DerefSigil and two `{` (v0.1 01a1a9d4), upgrade when it emits
	// toke.c's token.
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &derefSigil, NotNext: nextNotClose}},
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &funcSigil, NotNext: nextNotClose}},
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev1: &globStar, NotNext: nextNotClose}},
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev2: &globStar}},
	// After a word the * is a glob's sigil where scope makes the word a call, a filehandle or a method's class (toke.c
	// leaves XTERM, yyl_star's PREREF) and a multiplication where it leaves the word a bareword: Intern reads it as the
	// latter, so the { after it is a block's too, and resolve picks (uni/parser.t's `is *{$_[0]}`).
	{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), Prev2: &otherWord, Prev1: &Neighbour{Kind: lexer.Operator, Text: "*"}, NotNext: nextNotClose}},

	{"PERLY_BRACE_CLOSE", TokenClass{Kind: ptr(lexer.CloseBracket), Text: ptr("}"), OpensBlock: ptr(true), Completes: true}},
	{"PERLY_BRACE_CLOSE", TokenClass{Kind: ptr(lexer.CloseBracket), Text: ptr("}"), OpensBlock: ptr(false), Completes: true}},

	{"PERLY_BRACKET_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("[")}},

	{"PERLY_BRACKET_CLOSE", TokenClass{Kind: ptr(lexer.CloseBracket), Text: ptr("]"), Completes: true}},

	// PERLY_COMMA

	// A variable that is no plain name (`$::e`, `$1`, `$^W`, `$'`, `$_`) is not a catch variable: the action of
	// perly.y:815 declares it with my and refuses it, so two tokens after catch it is no scalar.
	{"PERLY_DOLLAR", TokenClass{Kind: ptr(lexer.Variable), Prefix: ptr(byte('$')), Global: ptr(false), NotPrev1: afterArrow, Completes: true}},
	// Two classes, so only `catch (` is excluded: `print catch . $_` and `catch => $_` keep the variable.
	// shortcut: `catch($_)` is refused too, which perl accepts with the try feature off (catch a sub's name); the
	// exclusion is a token's, which cannot see the feature, so upgrade by moving it to resolve, which reads the
	// features (forest/resolve.go); pinned in TestPortScopeDecidedKnownLimits.
	{"PERLY_DOLLAR", TokenClass{Kind: ptr(lexer.Variable), Prefix: ptr(byte('$')), Global: ptr(true), NotPrev1: append(slices.Clone(afterArrow), parenOpen), Completes: true}},
	{"PERLY_DOLLAR", TokenClass{Kind: ptr(lexer.Variable), Prefix: ptr(byte('$')), Global: ptr(true), Prev1: &parenOpen, NotPrev2: []Neighbour{{Kind: lexer.Word, Text: "catch"}}, Completes: true}},
	// After -> a $ variable is a method's name (`$o->$m`), $* the postfix dereference, and a lone $ (pvm's for `->${`) a cast's.
	{"PERLY_DOLLAR", TokenClass{Kind: ptr(lexer.Variable), Prefix: ptr(byte('$')), NotText: []string{"$*", "$"}, Prev1: &arrow, Completes: true}},

	// The fitted cast terminals (perigrin's ruling "Fitted cast terminal", an extension of spec §7): a cast's sigil, which pvm
	// emits as its own DerefSigil token, and the postfix dereference after ->, which it emits as one Variable token, are
	// each perly.y's sigil, but a whole variable is that sigil too, so sharing its terminal would read `$x $z` as a cast.
	{"CAST_DOLLAR", TokenClass{Kind: ptr(lexer.DerefSigil), Text: ptr("$")}},
	{"CAST_DOLLAR", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("$"), Prev1: &arrow}},

	// PERLY_DOT

	{"PERLY_EQUAL_SIGN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("=")}},

	// PERLY_MINUS

	{"PERLY_PERCENT_SIGN", TokenClass{Kind: ptr(lexer.Variable), Prefix: ptr(byte('%')), NotPrev1: afterArrow, Completes: true}},
	{"PERLY_PERCENT_SIGN", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("%"), Prev1: &arrow}},

	{"CAST_PERCENT_SIGN", TokenClass{Kind: ptr(lexer.DerefSigil), Text: ptr("%")}},
	{"CAST_PERCENT_SIGN", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("%*"), Prev1: &arrow}},

	// PERLY_PLUS

	{"PERLY_SEMICOLON", TokenClass{Kind: ptr(lexer.Semicolon)}},

	// PERLY_SLASH

	{"PERLY_SNAIL", TokenClass{Kind: ptr(lexer.Variable), Prefix: ptr(byte('@')), NotPrev1: afterArrow, Completes: true}},
	{"PERLY_SNAIL", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("@"), Prev1: &arrow}},
	// A blank after -> leaves it TERM(ARROW), and a nameless @ then is PREREF(PERLY_SNAIL) (yyl_snail), so `->@ {` is `->@{`.
	{"PERLY_SNAIL", TokenClass{Kind: ptr(lexer.DerefSigil), Text: ptr("@"), Prev1: &arrow}},

	{"CAST_SNAIL", TokenClass{Kind: ptr(lexer.DerefSigil), Text: ptr("@"), NotPrev1: afterArrow}},
	{"CAST_SNAIL", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("@*"), Prev1: &arrow}},

	// shortcut: `$r->* {CODE}` is accepted, where toke.c reads `->` then a blank as TERM(ARROW) and the * as an operator;
	// the key cannot tell `*{` from `* {`, upgrade if a corpus file holds one.
	{"PERLY_STAR", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("*")}},

	// $* after -> is the star's and not the sigil's: CAST_DOLLAR would let `$r->$*{a}` read as a method named by a cast.
	{"CAST_STAR", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("$*"), Prev1: &arrow}},
	{"CAST_STAR", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("**"), Prev1: &arrow}},

	{"KW_FORMAT", TokenClass{Kind: ptr(lexer.Word), Text: ptr("format"), Strong: true}},

	// toke.c KEY_package (8858) is KW_PACKAGE wherever the word is a keyword.
	{"KW_PACKAGE", TokenClass{Kind: ptr(lexer.Word), Text: ptr("package"), Strong: true}},

	// toke.c KEY_class (8376) is KW_CLASS wherever the word is a keyword; the chart does not track the feature.
	{"KW_CLASS", TokenClass{Kind: ptr(lexer.Word), Text: ptr("class")}},

	{"KW_LOCAL", TokenClass{Kind: ptr(lexer.Word), Text: ptr("local"), Strong: true}},

	{"KW_MY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("my"), Strong: true}},
	// toke.c yyl_foreach croaks "Missing $ on loop variable" for `for our (` and `for state (` where
	// PL_expect is XSTATE, so each of our and state is a class unless it follows a for at a statement start.
	{"KW_MY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("our"), NotNext: nextNotParen, Strong: true}},
	{"KW_MY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("our"), NotPrev1: forWords, Strong: true}},
	{"KW_MY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("our"), NotPrev2: stateStarts, Strong: true}},
	{"KW_MY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("state"), NotNext: nextNotParen, Strong: true}},
	{"KW_MY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("state"), NotPrev1: forWords, Strong: true}},
	{"KW_MY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("state"), NotPrev2: stateStarts, Strong: true}},

	// toke.c KEY_field (8537).
	{"KW_FIELD", TokenClass{Kind: ptr(lexer.Word), Text: ptr("field")}},

	{"KW_IF", TokenClass{Kind: ptr(lexer.Word), Text: ptr("if"), Strong: true}},

	{"KW_ELSE", TokenClass{Kind: ptr(lexer.Word), Text: ptr("else"), Strong: true}},

	{"KW_ELSIF", TokenClass{Kind: ptr(lexer.Word), Text: ptr("elsif"), Strong: true}},

	{"KW_UNLESS", TokenClass{Kind: ptr(lexer.Word), Text: ptr("unless"), Strong: true}},

	{"KW_FOR", TokenClass{Kind: ptr(lexer.Word), Text: ptr("for"), Strong: true}},
	{"KW_FOR", TokenClass{Kind: ptr(lexer.Word), Text: ptr("foreach"), Strong: true}},

	{"KW_UNTIL", TokenClass{Kind: ptr(lexer.Word), Text: ptr("until"), Strong: true}},

	{"KW_WHILE", TokenClass{Kind: ptr(lexer.Word), Text: ptr("while"), Strong: true}},

	{"KW_CONTINUE", TokenClass{Kind: ptr(lexer.Word), Text: ptr("continue"), Next: &blockOpen}},

	{"KW_GIVEN", TokenClass{Kind: ptr(lexer.Word), Text: ptr("given"), Strong: true}},

	{"KW_WHEN", TokenClass{Kind: ptr(lexer.Word), Text: ptr("when"), Strong: true}},

	{"KW_DEFAULT", TokenClass{Kind: ptr(lexer.Word), Text: ptr("default"), Strong: true}},

	{"KW_TRY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("try"), Strong: true}},

	{"KW_CATCH", TokenClass{Kind: ptr(lexer.Word), Text: ptr("catch")}},

	{"KW_FINALLY", TokenClass{Kind: ptr(lexer.Word), Text: ptr("finally"), Strong: true}},

	{"KW_DEFER", TokenClass{Kind: ptr(lexer.Word), Text: ptr("defer"), Strong: true}},

	{"KW_REQUIRE", TokenClass{Kind: ptr(lexer.Word), Text: ptr("require"), Strong: true}},

	{"KW_DO", TokenClass{Kind: ptr(lexer.Word), Text: ptr("do")}},

	{"KW_USE_or_NO", TokenClass{Kind: ptr(lexer.Word), Text: ptr("use"), Strong: true}},
	{"KW_USE_or_NO", TokenClass{Kind: ptr(lexer.Word), Text: ptr("no"), Strong: true}},

	// toke.c (yyl_sub, toke.c:5874) names the sub when an identifier, :: or ' follows, and takes it as anonymous
	// otherwise (toke.c:5967, 5975). The seven words that really_sub takes by name when a statement may
	// begin (toke.c:8315) are KW_SUB_named too, and only where no name follows them: pvm emits the word
	// once, and perl refuses `BEGIN foo {}`. The _sig pair is the same word under the signatures feature
	// (toke.c:5965-5975, is_sigsub): the chart does not track the feature, so each `sub` is both of its
	// pair, and the lexer's tokens make the split (a Prototype token after the name, or parentheses).
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("sub"), NextName: true, Strong: true}},
	// shortcut: the seven words take no prototype, as the lexer scans one only after sub NAME (01a1a44e-8f26-706b-96d4-b3e6d7f55c3f), upgrade when it scans one after them.
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("AUTOLOAD"), NotNextName: true}},
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("DESTROY"), NotNextName: true}},
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("BEGIN"), NotNextName: true, Strong: true}},
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("UNITCHECK"), NotNextName: true}},
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("CHECK"), NotNextName: true}},
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("INIT"), NotNextName: true}},
	{"KW_SUB_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("END"), NotNextName: true}},

	{"KW_SUB_named_sig", TokenClass{Kind: ptr(lexer.Word), Text: ptr("sub"), NextName: true, Strong: true}},

	{"KW_SUB_anon", TokenClass{Kind: ptr(lexer.Word), Text: ptr("sub"), NotNextName: true, Strong: true}},

	{"KW_SUB_anon_sig", TokenClass{Kind: ptr(lexer.Word), Text: ptr("sub"), NotNextName: true, Strong: true}},

	// toke.c names the method as it names a sub (yyl_sub, 5874, 5906): the same split on a name that follows.
	{"KW_METHOD_named", TokenClass{Kind: ptr(lexer.Word), Text: ptr("method"), NextName: true}},

	{"KW_METHOD_anon", TokenClass{Kind: ptr(lexer.Word), Text: ptr("method"), NotNextName: true}},

	// Every word that is not a keyword; the one keyword toke.c falls through to a word when no
	// operator is expected, x (KEY_x), is listed below. A keyword is a BAREWORD only where a position
	// class says so; lt, gt, le, ge, eq, ne and cmp are never words.
	// A word two after `package` is never the BAREWORD toke.c forces for the version (force_strict_version refuses
	// it), and one two after `use` or `no` is a term, which versions.go gives back unless a number or a quote follows.
	// After sort the word is the sort sub's name, which does not complete a term (see sortIndirob).
	// Before a ( a word is the zero-width & and its name (PRIVATEREF below), except a package name (Foo::, toke.c:8098-8111,
	// safebw) and a word toke.c forces after a loop exit, require or do, which stay BAREWORD and which perl refuses there.
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), NotPrev1: sortIndirob, NotPrev2: afterWordSlot, NotNext: nextNotParen, Completes: true}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prefix: ptr(byte(PackageName)), NotPrev1: sortIndirob, NotPrev2: afterWordSlot, Next: &parenOpen, Completes: true}},
	// A word before => is a string, a keyword included (yyl_fatcomma; see cutBeforeFatComma), but not CORE::kw.
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prefix: ptr(byte(0)), Next: &fatComma}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prefix: ptr(byte(PackageName)), Next: &fatComma}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prev1: &forcedName[0], Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prev1: &forcedName[1], Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prev1: &forcedName[2], Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prev1: &forcedName[3], Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prev1: &forcedName[4], Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prev1: &forcedName[5], Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: keywordsAndCORE, Prev1: &doWord, Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Text: ptr("x"), NotPrev1: sortIndirob, NotPrev2: afterWordSlot, Completes: true}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: keywordsButX, Prev1: &sortIndirob[0]}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: keywordsButX, Prev1: &sortIndirob[1]}},
	// The word after a method name: intuit_method forces it to BAREWORD whatever follows it (toke.c:5138-5140), a (
	// included, where the generic BAREWORD leaves a word before ( to the call; scope decides which it is.
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), Prev1: &otherWord, Next: &parenOpen}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Number), Prev1: &Neighbour{Kind: lexer.Word, Text: "require"}}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('v')), Prev1: &Neighbour{Kind: lexer.Word, Text: "require"}}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('5')), Prev1: &Neighbour{Kind: lexer.Word, Text: "require"}}},
	// A glob's name: yyl_star runs scan_ident, then sets PL_expect to XOPERATOR (TERM(PERLY_STAR)), but
	// only for a * that is a glob sigil, which the neighbour class of the * says (Neighbour.Glob).
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Operator, Text: "*", Glob: true}, Completes: true}},
	// scan_ident takes decimal digits as a glob's name too (`local *1 = sub {...}`, perl.git t/op/method.t), where
	// internal/lexer emits a Number: only digits with no leading 0, which chart/lex marks GlobDigits.
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Number), Prefix: ptr(byte(GlobDigits)), Prev1: &globStar, Completes: true}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.FuncSigil}, Completes: true}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "use"}}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "format"}}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "no"}}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "sub"}}}, // yyl_sub: any identifier after sub names it, toke.c:5874
	// toke.c 8858: KEY_package forces the name without a keyword check, as KEY_class does (8379) and yyl_sub does for a method (5874).
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "package"}}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "class"}}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "method"}}},

	// toke.c forces a word that stands alone in a subscript's braces to BAREWORD before it looks the word up
	// (yyl_leftcurly, toke.c:6656-6679), a minus before it included.
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev1: &subscriptOpen, Next: &subscriptClose, Blanks: ptr(true), Lone: true}},
	{"BAREWORD", TokenClass{Kind: ptr(lexer.Word), Prev2: &subscriptOpen, Prev1: &minus, Next: &subscriptClose, Blanks: ptr(true), Lone: true}},

	// toke.c forces the word after -> to METHCALL0, a keyword or a quote-like operator's name included.
	{"METHCALL0", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Operator, Text: "->"}, Completes: true}},
	// A word before a variable or a block (the lexer's hash { too, see PERLY_BRACE_OPEN) is a method called on it
	// (toke.c:8215, unless it is a declared sub, which scope decides). Before another word, intuit_method makes it one
	// too (toke.c:5131-5137), METHCALL when a ( follows that word; that is two tokens on, so the word before a word is
	// both. Neither completes a term: an indirob follows. A package name (Foo::) is neither (safebw, toke.c:8111).
	{"METHCALL0", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), Next: &Neighbour{Kind: lexer.Variable}}},
	// The same where the scalar is marked TermFollows: the fix-up's list reading of an undeclared word lexes what follows
	// its scalar in term position (lexer.ReadList), as toke.c lexes an indirect object's arguments; the scalar
	// is still the invocant (perl 5.42.0: `STDOUT $foo bar();` is `$foo->STDOUT(bar())`).
	{"METHCALL0", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), Next: &Neighbour{Kind: lexer.Variable, TermFollows: true}}},
	{"METHCALL0", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), Next: &blockOpen}},
	{"METHCALL0", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), Next: &hashOpen}},
	{"METHCALL0", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), Next: &otherWord}},

	{"METHCALL", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), Next: &otherWord}},

	// An attribute's name follows its colon, the attribute before it or its argument. Only a class's :isa(Base) has
	// its argument as tokens; the word in it follows the parenthesis.
	// shortcut: a colonless attribute after a word some class names (`:method lvalue`) has no reading, though
	// internal/lexer marks it AttrName; upgrade with the attrlist work (01a19fb5) by keying these classes on
	// Token.AttrName.
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Operator, Text: ":"}}},
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: OtherWord}}},
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.CloseBracket, Text: ")"}}},
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Prototype}}},
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Operator, Text: "("}}},
	// shortcut: this reads `:isa($x)`, which perl refuses; drop it when the set digests are next allowed to change.
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Variable), Prev1: &Neighbour{Kind: lexer.Operator, Text: "("}}},
	// A version after the argument's word, `:isa(Base 1.2)`.
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Number), Prev1: &Neighbour{Kind: lexer.Word, Text: OtherWord}, Prev2: &Neighbour{Kind: lexer.Operator, Text: "("}}},
	{"ATTRLIST", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('v')), Prev1: &Neighbour{Kind: lexer.Word, Text: OtherWord}, Prev2: &Neighbour{Kind: lexer.Operator, Text: "("}}},

	// A number that toke.c reads as a version (a delimited one, see lex.versionShape) after `use MODULE` is
	// that version and no term, so it is not a THING there.
	{"THING", TokenClass{Kind: ptr(lexer.Number), Prefix: ptr(byte(0)), Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Number), Prefix: ptr(byte(GlobDigits)), Completes: true}}, // `2*3`'s 3
	{"THING", TokenClass{Kind: ptr(lexer.Number), Prefix: ptr(byte(VersionStrict)), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Number), Prefix: ptr(byte(VersionLax)), NotPrev2: afterUse, Completes: true}},
	// After => toke.c expects a term, so a number there is one even two after a use or no that => quoted (yyl_fatcomma).
	// Not marked Completes: x after a number already follows the classes above, and Completes on a Prev1 class names a word.
	{"THING", TokenClass{Kind: ptr(lexer.Number), Prev1: &fatComma}},
	// S_sublex_start returns THING for a constant: '…' and q (yyl_sglquote; KEY_q), a "…" holding no $, @, \ or non-ASCII
	// byte (yyl_dblquote), a heredoc whose tag is quoted with ' or \ (S_scan_heredoc's OP_CONST) and a readline
	// (S_scan_inputsymbol's OP_NULL). chart/lex gives a "…", heredoc opener or readline of these ConstantString, '…''s own
	// prefix, and every other one is FUNC (below), so each such token has one class.
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte(ConstantString)), Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('q')), Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.HeredocOpen), Prefix: ptr(byte(ConstantString)), Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Readline), Prefix: ptr(byte(ConstantString)), Completes: true}},
	// A v-string is a constant term: toke.c scans `v1.2` (toke.c:9879-9887) and a number with a second dot (scan_num,
	// toke.c:13135-13137) and returns THING. pvm emits it as a Quote opening with v or a digit; after use MODULE it is
	// the version (versions.go), as a number is.
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('v')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('0')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('1')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('2')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('3')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('4')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('5')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('6')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('7')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('8')), NotPrev2: afterUse, Completes: true}},
	{"THING", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('9')), NotPrev2: afterUse, Completes: true}},

	// S_sublex_start returns PMFUNC for a quote-like whose op the scan built: m// and // (scan_pat, toke.c:8752, 7085),
	// qr// (toke.c:8885), s/// (scan_subst, toke.c:8944), and tr/// and y/// (scan_trans, toke.c:9101).
	{"PMFUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('/')), Completes: true}},
	{"PMFUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('m')), Completes: true}},
	{"PMFUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('r')), Completes: true}},
	{"PMFUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('s')), Completes: true}},
	{"PMFUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('y')), Completes: true}},

	// A sub's name after &: yyl_ampersand forces it through pending_ident (toke.c:6949), which makes a lexical sub's
	// name PRIVATEREF (toke.c:10397) and a package sub's BAREWORD; scope tells them apart.
	{"PRIVATEREF", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.FuncSigil}, Completes: true}},
	// shortcut: a qualified name after my, our or state sub (`my sub Foo::bar {1}`) is accepted, where toke.c croaks while
	// scanning it (yyl_sub); upgrade when internal/lexer reports the croak (v0.1 01a1aa1e).
	// A sub's name is PRIVATEREF when the pad holds it (force_ident_maybe_lex, toke.c:5969), always so after my, our
	// or state (pending_ident under PL_in_my, toke.c:10363); scope decides the rest.
	{"PRIVATEREF", TokenClass{Kind: ptr(lexer.Word), Prev1: &Neighbour{Kind: lexer.Word, Text: "sub"}}},
	// A word before a ( is a call: toke.c emits a zero-width & and the name, BAREWORD or PRIVATEREF (toke.c:8195-8211),
	// which the word stands for as PRIVATEREF (perly.y:1842's fit), unless it is a package name or forced to a name (callForced). x is
	// one too where it is a word (KEY_x), a keyword force_word and yyl_do leave alone (xForced), as yyl_do leaves CORE.
	// shortcut: `CORE::foo(1)` is a call, where toke.c croaks "CORE::foo is not a keyword"; upgrade when internal/lexer
	// reports the croak (v0.1 01a1aa1e).
	{"PRIVATEREF", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), NotPrev1: callForced, Next: &parenOpen}},
	{"PRIVATEREF", TokenClass{Kind: ptr(lexer.Word), Text: ptr("x"), NotPrev1: xForced, Next: &parenOpen}},
	{"PRIVATEREF", TokenClass{Kind: ptr(lexer.Word), Text: ptr("CORE"), Prev1: &doWord, Next: &parenOpen}},

	{"QWLIST", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('w')), Completes: true}},

	// FUNC0OP

	// A word no neighbour decides may be a declared sub, which resolve decides, so it is each reading
	// yyl_subproto gives one (toke.c:6590-6636) beside BAREWORD and NOAMP: FUNC0SUB for an empty prototype, which
	// completes a term (TERM), UNIOPSUB for a one-argument one, and LSTOPSUB for one opening with & before a {.
	// x carries them where no operator is expected (addWordX).
	// shortcut: a word two after use or no carries none of them, as the version classes own it; upgrade with the version family. After package or class the version slot is a BAREWORD alone, and no rule takes these terminals there.
	{"FUNC0SUB", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), NotPrev1: forcedWord, NotPrev2: afterUse, NotNext: nextUndecided, Completes: true}},

	{"UNIOPSUB", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), NotPrev1: forcedWord, NotPrev2: afterUse, NotNext: nextUndecided}},

	{"LSTOPSUB", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), NotPrev1: forcedWord, NotPrev2: afterUse, Next: &blockOpen}},
	{"LSTOPSUB", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), NotPrev1: forcedWord, NotPrev2: afterUse, Next: &hashOpen}},

	// Any word, a keyword too, at a statement start with a colon after it: yyl_keylookup tests for a label
	// before it looks a keyword up. Where a statement may start is the grammar's to say.
	// The colon is on the word's line, and the word has no package separator (yyl_keylookup scans it
	// without one and reads a line at a time).
	{"LABEL", TokenClass{Kind: ptr(lexer.Word), Global: ptr(false), LineColon: ptr(true)}},

	{"PROTOTYPE", TokenClass{Kind: ptr(lexer.Prototype)}},

	{"LOOPEX", TokenClass{Kind: ptr(lexer.Word), Text: ptr("dump")}},
	{"LOOPEX", TokenClass{Kind: ptr(lexer.Word), Text: ptr("goto")}},
	{"LOOPEX", TokenClass{Kind: ptr(lexer.Word), Text: ptr("last"), Strong: true}},
	{"LOOPEX", TokenClass{Kind: ptr(lexer.Word), Text: ptr("next"), Strong: true}},
	{"LOOPEX", TokenClass{Kind: ptr(lexer.Word), Text: ptr("redo"), Strong: true}},

	// DOTDOT

	// yyl_dot at XSTATE; elsewhere the same three dots are DOTDOT, and where a statement may start is the grammar's to say.
	{"YADAYADA", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("...")}},

	// FUNC0

	// FUNC1

	// FUNC
	// S_sublex_start returns FUNC for an interpolating string: a "…" holding $, @, \ or a non-ASCII byte (yyl_dblquote) and
	// every qq (OP_STRINGIFY, KEY_qq); a command, `…` and qx (OP_BACKTICK, yyl_backtick, KEY_qx); a heredoc whose tag is
	// bare or quoted with " or ` (S_scan_heredoc's OP_SCALAR or OP_BACKTICK); and a glob <*.c> (S_scan_inputsymbol's
	// OP_GLOB). chart/lex gives a heredoc opener or <…> of these the Prefix 0. That FUNC is always followed by
	// SUBLEXSTART, never by a parenthesis, so none of these is the FUNC of a call (perly.y:1326).
	{"FUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('"')), NotNext: nextNotParen, Completes: true}},
	{"FUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('Q')), NotNext: nextNotParen, Completes: true}},
	{"FUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('`')), NotNext: nextNotParen, Completes: true}},
	{"FUNC", TokenClass{Kind: ptr(lexer.Quote), Prefix: ptr(byte('x')), NotNext: nextNotParen, Completes: true}},
	{"FUNC", TokenClass{Kind: ptr(lexer.HeredocOpen), Prefix: ptr(byte(0)), NotNext: nextNotParen, Completes: true}},
	{"FUNC", TokenClass{Kind: ptr(lexer.Readline), Prefix: ptr(byte(0)), NotNext: nextNotParen, Completes: true}},

	// UNIOP

	// LSTOP

	// BLKLSTOP

	// POWOP

	// MULOP

	// ADDOP

	{"DOLSHARP", TokenClass{Kind: ptr(lexer.Variable), Prefix: ptr(byte('#')), NotPrev1: afterArrow, Completes: true}},
	{"DOLSHARP", TokenClass{Kind: ptr(lexer.Variable), Text: ptr("$#*"), Prev1: &arrow}},
	// `$#{ EXPR }`'s $#, toke.c's PREREF(DOLSHARP) before a block: a cast's sigil, so `$#x $z` is no cast.
	{"CAST_DOLSHARP", TokenClass{Kind: ptr(lexer.DerefSigil), Text: ptr("$#")}},

	// A `{` the lexer did not open as a block is an anonymous hash unless it follows what ClassOf makes
	// a subscript's or a block's: a variable, a closing bracket, `->` or a deref sigil.
	{"HASHBRACK", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"), OpensBlock: ptr(false), NotPrev1: notHashBrace}},

	// A declared sub without a prototype yyl_subproto takes: toke.c emits a zero-width NOAMP and forces the word
	// (toke.c:7980-7987), which the word stands for as NOAMP (perly.y:1646's fit). PL_expect is XTERM after it.
	{"NOAMP", TokenClass{Kind: ptr(lexer.Word), NotText: lexer.Keywords(), Prefix: ptr(byte(0)), NotPrev1: forcedWord, NotPrev2: afterUse, NotNext: nextUndecided}},

	{"COLONATTR", TokenClass{Kind: ptr(lexer.Operator), Text: ptr(":")}},

	// FORMLBRACK

	// toke.c has no FormatBody: the picture lines, argument lines and closing . (toke.c:6890, yyl_rightcurly) are
	// FORMRBRACK THING FORMLBRACK … FORMRBRACK PERLY_DOT, and internal/lexer emits them as one token
	// (01a1a5b7-1bcb-7c4c-bbdc-1abedccd7e6b), which stands for all of them as FORMRBRACK.
	// shortcut: the argument lines are not parsed, so a dangling operator there (`$x +`) is accepted where perl refuses it
	// (01a1a5b7-1bcb-7c4c-bbdc-1abedccd7e6b), upgrade when the lexer emits the body's tokens.
	{"FORMRBRACK", TokenClass{Kind: ptr(lexer.FormatBody)}},

	// SUBLEXSTART

	// SUBLEXEND

	{"PHASER", TokenClass{Kind: ptr(lexer.Word), Text: ptr("ADJUST"), Strong: true}}, // PHASERBLOCK(KEY_ADJUST), toke.c:8331

	// OROP

	// ANDOP

	// NOTOP

	// ASSIGNOP

	{"PERLY_QUESTION_MARK", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("?")}},

	// A : is the attribute colon, not the ternary's, when it follows my, our or state and a variable and an
	// identifier character follows it (toke.c:6456 yyl_colon at 94e50866, PL_in_my set by yyl_my, toke.c:7572).
	// The three classes are the union that leaves that case out: not after a variable, after a variable
	// that no declarator precedes, and after one with no identifier next.
	// shortcut: two cases stay accepted that perl refuses. my ($x) : word, since two tokens back a my list's
	// ) is a parenthesised declaration's (my $x) : word, which perl accepts; and the colon that separates
	// attributes ($c ? my $x : shared : 1), since a word and a colon before it look the same in
	// $a ? $b ? 1 : c : d, which perl accepts. Upgrade both when the lexer marks that ) and the separator
	// (v0.1 lexer issue 01a1a314-e3f8-765f-abf2-159425ed764e).
	{"PERLY_COLON", TokenClass{Kind: ptr(lexer.Operator), Text: ptr(":"), NotPrev1: []Neighbour{{Kind: lexer.Variable}, {Kind: lexer.Variable, Array: true}}}},
	{"PERLY_COLON", TokenClass{Kind: ptr(lexer.Operator), Text: ptr(":"), Prev1: &Neighbour{Kind: lexer.Variable}, NotPrev2: declarators}},
	{"PERLY_COLON", TokenClass{Kind: ptr(lexer.Operator), Text: ptr(":"), Prev1: &Neighbour{Kind: lexer.Variable}, NotNextIdent: true}},
	{"PERLY_COLON", TokenClass{Kind: ptr(lexer.Operator), Text: ptr(":"), Prev1: &Neighbour{Kind: lexer.Variable, Array: true}, NotPrev2: declarators}},
	{"PERLY_COLON", TokenClass{Kind: ptr(lexer.Operator), Text: ptr(":"), Prev1: &Neighbour{Kind: lexer.Variable, Array: true}, NotNextIdent: true}},

	// OROR

	// DORDOR

	// ANDAND

	// BITOROP

	// BITANDOP

	// CHEQOP

	// NCEQOP

	// CHRELOP

	// NCRELOP

	// SHIFTOP

	// MATCHOP

	// PERLY_EXCLAMATION_MARK

	// PERLY_TILDE

	// REFGEN

	// PREINC

	// PREDEC

	// POSTINC

	// POSTDEC

	// POSTJOIN

	// ARROW

	{"PERLY_PAREN_CLOSE", TokenClass{Kind: ptr(lexer.CloseBracket), Text: ptr(")"), Completes: true}},

	{"PERLY_PAREN_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("(")}},
}

// notIdent is whether r cannot be in a Perl identifier.
func notIdent(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }

// xrefListOperators are the list operators toke.c's lop() calls with XREF, the ones a block can follow.
var xrefListOperators = []string{"print", "printf", "say", "sort", "map", "grep", "exec", "system"}

// finishClasses is classes with what is derived from them: the statement words, x's classes and a library operator's,
// limitBlockBrace's and cutBeforeFatComma's cuts and the version classes. A derivation's Grammar applies it.
//
// x's classes: toke.c's KEY_x (toke.c:9209-9219 at 94e50866) makes x the repetition operator exactly when PL_expect is
// XOPERATOR, and a word otherwise (BAREWORD, which no neighbour limits). PL_expect is XOPERATOR right after a token that
// completes a term, so MULOP x follows each class marked Completes, as the neighbour of that class: a variable (toke.c's
// scan_ident callers), a number or string (scan_num, scan_str), a closing bracket (yyl_rightparen, yyl_rightcurly), a
// postfix ++ or -- (the `case '+'` and `case '-'` arms), a FUNC0 or FUNC0OP word (FUN0, FUN0OP), a bareword
// (yyl_just_a_word), a method name (force_word after ->) and a name called with & or after * (the same, and yyl_star's
// scan_ident), whatever they spell. The named, list and filetest operators wait for a term, so x after them is a word,
// as after a comma or an operator.
func finishClasses(classes []ClassDecl) []ClassDecl {
	// toke.c's KEY_x reads the word x as the repetition operator only where an operator is expected (toke.c:9209-9219),
	// which the x classes below say neighbour by neighbour. So the bare class of the word x, the one its operator
	// declaration gives (CORE.tpm's `x :infix(MUL)`), gives way to them, and they take its terminal.
	bareX := TokenClass{Kind: ptr(lexer.Word), Text: ptr("x")}
	var xTerminals []string
	classes = slices.DeleteFunc(slices.Clone(classes), func(d ClassDecl) bool {
		if !reflect.DeepEqual(d.Key, bareX) {
			return false
		}
		if !slices.Contains(xTerminals, d.Terminal) {
			xTerminals = append(xTerminals, d.Terminal)
		}
		return true
	})
	classes = addStatementWords(classes) // before x: the words complete a term as any word does
	type repeat struct{ prev2, prev1 Neighbour }
	seen := map[repeat]bool{}
	// The words a library operator's word class leaves out: the keywords, and a word a class names that is no
	// identifier, so cannot be a word plugin (x=, an operator internal/lexer lexes as a word). An identifier a class
	// names (CORE) keeps the reading: yyl_keylookup asks the plugin about it.
	named := lexer.Keywords()
	for _, d := range classes {
		if k := d.Key; k.Kind != nil && *k.Kind == lexer.Word && k.Text != nil && strings.ContainsFunc(*k.Text, notIdent) {
			named = append(named, *k.Text)
		}
	}
	slices.Sort(named)
	named = slices.Compact(named)
	for _, d := range classes {
		c := d.Key
		if !c.Completes {
			continue
		}
		own := c
		own.Prev1 = nil
		n, _ := own.CompletedBy()
		x := TokenClass{Kind: ptr(lexer.Word), Text: ptr("x"), Prev1: &n}
		key := repeat{prev1: n}
		if c.Prev1 != nil {
			// The class's token is told by the one before it, which a bracket may follow as well as a name (`$p->[x]`), and
			// any operator where the token is a variable (`(!x $y)`): x is a word there.
			x.Prev2, key.prev2 = c.Prev1, *c.Prev1
			if *c.Kind == lexer.Word {
				x.Prev1, x.NotPrev1 = nil, []Neighbour{parenOpen, {Kind: lexer.Operator, Text: "["}, subscriptOpen, blockOpen, hashOpen}
			}
		} else {
			x.NotPrev2 = c.NotPrev1 // where the class does not match, its token completes nothing
		}
		// A restricted x is always added and never deduplicates: classes union, so another class's x for the
		// same neighbour widens it rather than being dropped.
		if x.NotPrev2 == nil {
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		for _, t := range xTerminals {
			classes = append(classes, ClassDecl{t, x})
		}
		// Where x is the operator any word no class names may be a library's infix operator, which toke.c reads as
		// the PLUGIN_* terminal of its level (yyl_keylookup, toke.c:9364-9386); resolve keeps the one in scope.
		// shortcut: a library operator spelled as a keyword reads as the keyword, where toke.c asks the plugin first:
		// with a plugin operator print, `print 1 plus 2;` is accepted here and refused by perl
		// (TestLibraryOperatorsLimits); upgrade when a library ships one.
		// shortcut: a word reads as a library operator only here, where an operator is expected, where toke.c asks
		// the plugin about every word whatever PL_expect is: `my $x = plus;` is accepted here and refused by perl under
		// a plugin that registers plus (TestLibraryOperatorsLimits); upgrade if XS::Parse::Infix is shown to do so.
		w := x
		w.Text, w.NotText, w.NotNext = nil, named, []Neighbour{fatComma}
		for _, l := range plugopLevels {
			classes = append(classes, ClassDecl{l.terminal, w})
		}
		// After a term toke.c's yyl_ampersand reads & as the bitwise and (PL_expect == XOPERATOR, BAop(OP_BIT_AND)),
		// where internal/lexer emits the & after a word as a sub's sigil: after a word no class names, which scope
		// may leave a term (`my $x = FOO & BAR;`), it is BITANDOP too, on x's neighbours.
		// shortcut: only after such a word, the one resolve reads; a keyword that completes a term (`time & 1`)
		// keeps the sigil alone, as before; widen to every x neighbour when a corpus shows one.
		if n := x.Prev1; n != nil && n.Kind == lexer.Word && n.Text == OtherWord {
			amp := x
			amp.Kind, amp.Text = ptr(lexer.FuncSigil), nil
			classes = append(classes, ClassDecl{"BITANDOP", amp})
		}
	}
	// An operator no class names may be a library's symbolic infix operator (yyl_try, toke.c:9467-9492), anywhere.
	var core []string
	for _, d := range classes {
		if k := d.Key; k.Kind != nil && *k.Kind == lexer.Operator && k.Text != nil {
			core = append(core, *k.Text)
		}
	}
	slices.Sort(core)
	core = slices.Compact(core)
	for _, l := range plugopLevels {
		classes = append(classes, ClassDecl{l.terminal, TokenClass{Kind: ptr(lexer.Operator), NotText: core}})
	}
	classes = addWordX(classes) // after x's MULOP: these complete a term the word x's BAREWORD already completes
	limitBlockBrace(classes)
	classes = expectAfterScalar(classes)
	classes = cutBeforeFatComma(classes)
	return addDeclaredKeywords(addVersions(classes))
}

// addDeclaredKeywords gives a word a module's declaration makes a keyword, which chart/lex gives one of two texts, its
// terminal and takes it from the classes of every other word: PLUGSTMT for a statement; for a term FUNC1 before a (,
// inside which the operand ends (XS::Parse::Keyword's TERMEXPR: `await($f) + 1` adds 1 to what await gives), and
// PLUGEXPR before anything else. After a word no class names, which scope may leave an indirect object's method, it may be
// that object's class (perl 5.42.0: `foo await $x;` is `'await'->foo($x)` with no sub foo), so it keeps BAREWORD there.
func addDeclaredKeywords(classes []ClassDecl) []ClassDecl {
	for i, n := 0, len(classes); i < n; i++ {
		k := classes[i].Key
		if k.Text == nil && (k.Kind == nil || *k.Kind == lexer.Word) {
			classes[i].Key.NotText = append(slices.Clone(k.NotText), declaredTexts...)
		}
		if k.Next != nil && *k.Next == otherWord {
			for _, w := range declaredTexts {
				c := classes[i]
				c.Key.Next = &Neighbour{Kind: lexer.Word, Text: w}
				classes = append(classes, c)
			}
		}
	}
	word := func(terminal, text string, c TokenClass) {
		c.Kind, c.Text = ptr(lexer.Word), &text
		classes = append(classes, ClassDecl{terminal, c})
	}
	word("PLUGSTMT", StatementKeyword, TokenClass{})
	word("PLUGEXPR", TermKeyword, TokenClass{NotNext: nextNotParen})
	word("FUNC1", TermKeyword, TokenClass{Next: &parenOpen})
	for _, w := range declaredTexts {
		word("BAREWORD", w, TokenClass{Prev1: &otherWord})
	}
	return classes
}

// NameForced is whether toke.c makes the word after pred a name before it asks a keyword plugin (forcedWord).
func NameForced(pred Neighbour) bool {
	pred.OpensBlock, pred.TermFollows = false, false
	return slices.Contains(forcedWord, pred)
}

// statementWords are the keywords toke.c reads as a sub's name only where a statement starts, and as any other word
// elsewhere (yyl_just_a_word, toke.c:8313-8322).
var statementWords = []string{"AUTOLOAD", "DESTROY", "BEGIN", "UNITCHECK", "CHECK", "INIT", "END"}

// featureKeywords are the keywords keywords.c at 94e50866 returns only under FEATURE_*_IS_ENABLED: with the feature off
// toke.c reads each as a plain word (yyl_just_a_word). Recognition cannot see a feature, so each keeps its keyword
// classes and gains a word's; resolve keeps one by feature (forest/resolve.go). isa is chart/lex's (it reads use
// statements), and say stays out: internal/lexer marks its filehandle either way (tdt/overrides.txt).
var featureKeywords = []string{"ADJUST", "__CLASS__", "__SUB__", "all", "any", "break", "catch", "class", "default",
	"defer", "evalbytes", "fc", "field", "finally", "given", "method", "state", "try", "when"}

// quoteOpWords are the quote-likes' names, which internal/lexer emits as a Word once a lexical sub of that name is
// declared: toke.c checks the pad before it reads a quote-like (yyl_keylookup), so the word is the sub's call.
var quoteOpWords = slices.DeleteFunc(lexer.Keywords(), func(w string) bool { return !lexer.IsQuoteOpName(w) })

// wordKeywords are the keywords that take every class of a word no class names: the feature keywords and quoteOpWords.
var wordKeywords = append(slices.Clone(featureKeywords), quoteOpWords...)

// IsFeatureKeyword is whether toke.c reads word as a keyword only with its feature on (featureKeywords).
func IsFeatureKeyword(word string) bool { return slices.Contains(featureKeywords, word) }

// featureReadings are the terminals the feature keywords' own classes in the committed derivation give them. Computed
// once, not by finishClasses, which every derivation's Grammar runs, concurrently in the tests.
// A grammar built from another derivation (tpm.ReadFactsWith) gets the committed answer: the fixed point moves only
// levels, never a feature keyword's classes.
var featureReadings = sync.OnceValue(func() map[string]bool {
	d, err := CommittedDerivation()
	if err != nil {
		panic("grammar: " + err.Error()) // FeatureReading has no error to return; the embedded file is the build's
	}
	m := map[string]bool{}
	for _, c := range d.Classes {
		if c.Key.Text != nil && IsFeatureKeyword(*c.Key.Text) {
			m[c.Terminal] = true
		}
	}
	return m
})

// FeatureReading is whether terminal is a reading a feature keyword's own class gives it, which toke.c gives it only
// with its feature on; its other readings are a plain word's.
func FeatureReading(terminal string) bool { return featureReadings()[terminal] }

// addStatementWords gives each statement word every class of a word that no class names (one whose NotText is every
// keyword), after anything but a statement start, and each of wordKeywords every such class and those of a word after
// sort or do (keywordsButX, keywordsAndCORE), unqualified: CORE::kw is the keyword whatever the feature (yyl_key_core).
func addStatementWords(classes []ClassDecl) []ClassDecl {
	keywords := lexer.Keywords()
	for _, d := range classes {
		plain := slices.Equal(d.Key.NotText, keywords)
		if !plain && !slices.Equal(d.Key.NotText, keywordsButX) && !slices.Equal(d.Key.NotText, keywordsAndCORE) {
			continue
		}
		if plain {
			for _, w := range statementWords {
				c := d.Key
				c.Text, c.NotText, c.NotPrev1 = &w, nil, append(slices.Clone(c.NotPrev1), stateStarts...)
				classes = append(classes, ClassDecl{d.Terminal, c})
			}
		}
		for _, w := range wordKeywords {
			c := d.Key
			c.Text, c.NotText = &w, nil
			if c.Prefix == nil {
				c.Prefix = ptr(byte(0))
			}
			// shortcut: internal/lexer emits a quote-like's name before a subscript's } as a Word, newline between or
			// not, where toke.c reads `$h{q\n}` as a quote; so there the name has no word's reading (a lexical sub of
			// that name is LexSub and reads as PlainWord instead); upgrade when the lexer emits the quote there.
			if lexer.IsQuoteOpName(w) {
				c.NotNext = append(slices.Clone(c.NotNext), subscriptClose)
			}
			classes = append(classes, ClassDecl{d.Terminal, c})
		}
	}
	// A quote-like's name has a text of its own, which otherWord does not cover: the { after its * is a block's too.
	for _, w := range quoteOpWords {
		classes = append(classes, ClassDecl{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"),
			OpensBlock: ptr(false), Prev2: &Neighbour{Kind: lexer.Word, Text: w}, Prev1: &Neighbour{Kind: lexer.Operator, Text: "*"}, NotNext: nextNotClose}})
	}
	return classes
}

// addWordX gives x every class of a word that no class names and no neighbour before it decides, wherever the token
// before it does not complete a term: no operator is expected there, so KEY_x falls through to a word
// (toke.c:9209-9219) that scope may make a declared sub, as any word. x has BAREWORD and PRIVATEREF classes of its own.
// After a word no class names, which scope may make a sub that takes arguments, and after another x, it carries these
// beside MULOP, and resolve or the grammar decides. So it does after a block's }, which may start a statement, and after a
// feature keyword that is no term (break, __CLASS__ and __SUB__ are, FUNC0 or FUNC0OP), a plain word with its feature off.
// shortcut: a } that closes a do, eval or anonymous sub's block completes a term, where perl reads x as the operator
// alone (01a1a422); no verdict changes, as the grammar never sets two terms side by side (TestXAfterBlockBraceKnownLimit);
// upgrade when the lexer marks what a } closes.
func addWordX(classes []ClassDecl) []ClassDecl {
	ends := []Neighbour{}
	for _, d := range classes {
		n, ok := d.Key.CompletedBy()
		if ok && n != blockClose && (n.Kind != lexer.Word || n.Text != OtherWord && n.Text != "x" && (!IsFeatureKeyword(n.Text) || d.Terminal == "FUNC0" || d.Terminal == "FUNC0OP")) &&
			!slices.Contains(ends, n) {
			ends = append(ends, n)
		}
	}
	keywords := lexer.Keywords()
	for _, d := range classes {
		if !slices.Equal(d.Key.NotText, keywords) || d.Key.Prev1 != nil || d.Key.Prev2 != nil ||
			d.Terminal == "BAREWORD" || d.Terminal == "PRIVATEREF" {
			continue
		}
		c := d.Key
		c.Text, c.NotText, c.NotPrev1 = ptr("x"), nil, slices.Concat(c.NotPrev1, ends)
		classes = append(classes, ClassDecl{d.Terminal, c})
	}
	// The { after it is a block whatever the lexer decided, as after any word no class names (METHCALL0's XBLOCKTERM).
	return append(classes, ClassDecl{"PERLY_BRACE_OPEN", TokenClass{Kind: ptr(lexer.Operator), Text: ptr("{"),
		OpensBlock: ptr(false), NotPrev2: ends, Prev1: &Neighbour{Kind: lexer.Word, Text: "x"}}})
}

// cutBeforeFatComma takes every class keyed on a word's text that finishClasses has made so far away before =>, x's above
// included (addVersions runs after it): toke.c makes any word there a string before it looks the word
// up (yyl_keylookup, toke.c:9332-9336; a keyword with a comment or line break between, toke.c:9440-9453; any other
// word, yyl_just_a_word, toke.c:8177), so the BAREWORD class for it stands alone. A word forced to a name (namedWord) skips that check, but no class keyed on a word's text names one.
// CORE::kw reaches yyl_key_core before the check (toke.c:9322-9326), so each class cut keeps a copy for it there.
func cutBeforeFatComma(classes []ClassDecl) []ClassDecl {
	for i, d := range classes {
		if k := d.Key; k.Kind != nil && *k.Kind == lexer.Word && k.Text != nil && !slices.Contains(k.NotNext, fatComma) {
			if k.Next == nil && k.Prefix == nil {
				k.Prefix, k.Next = ptr(byte(CoreQualified)), &fatComma
				classes = append(classes, ClassDecl{d.Terminal, k})
			}
			classes[i].Key.NotNext = append(slices.Clone(d.Key.NotNext), fatComma)
		}
	}
	return classes
}

// expectAfterScalar reads an operator that is both a prefix and an infix one (+ and -) by PL_expect after a scalar, as
// toke.c does: yyl_try's `case '-'` and `case '+'` lex the binary operator where PL_expect is XOPERATOR and the unary
// one where it is XTERM. After a scalar yyl_dollar leaves XOPERATOR, but where the scalar directly follows a list
// operator (PL_last_lop == PL_oldoldbufptr) it sets XTERM if a space and a term's first bytes follow (the
// `print $fh -1` branch), which internal/lexer marks TermFollows. So the prefix reading is cut after an unmarked
// scalar and the infix one after a marked scalar: the filehandle reading of `print $x + 1` is gone, and so is the
// addition of `print $x +1` (perl 5.42.0 -MO=Deparse: `print $x 1;`).
//
// An unmarked scalar is trusted: internal/chart/lex marks every scalar toke.c may leave XTERM after (lopScalar), over
// the few the lexer marks. A marked one is trusted only right after a handle taker's word (print, printf, say, exec,
// system, sort), so only there is the infix reading cut. Anywhere else the mark may not be perl's, and both
// terminals stay for the grammar to choose from: after a ( the call may be a method's, an & call or a user sub's
// (`$o->print($x -1)` subtracts, `print($x -1)` does not), and after another word the scalar may follow a bareword
// handle (`print STDERR $x -1` is `print STDERR $x - 1`). A keyword read as a plain word (a feature-off or lexical
// say) is another neighbour than the takers' words, so it keeps both too.
// An operator only prefix (! ~ \) keeps its reading: toke.c lexes it so whatever PL_expect is (`print $x !1;`).
// shortcut: a system or exec directly after sort still counts as a taker where a sub overrides it (`use subs "system";
// sort system $x -1;`, or *CORE::GLOBAL::system), though perl 5.42.0 takes the sub as sort's comparison and sorts the
// list ($x - 1); upgrade when Map is told which keywords the file overrides.
func expectAfterScalar(classes []ClassDecl) []ClassDecl {
	prefix := map[string]bool{}
	for _, b := range boundTerminals {
		if b.Fixity == "prefix" {
			prefix[b.Terminal] = true
		}
	}
	bare := func(k TokenClass) bool {
		return k.Kind != nil && *k.Kind == lexer.Operator && k.Text != nil &&
			reflect.DeepEqual(k, TokenClass{Kind: k.Kind, Text: k.Text})
	}
	faces := map[string][2]bool{} // an operator's text: whether a prefix terminal admits it, whether another does
	var takers []Neighbour
	for _, w := range []string{"print", "printf", "say", "exec", "system", "sort"} {
		takers = append(takers, Neighbour{Kind: lexer.Word, Text: w})
	}
	for _, d := range classes {
		k := d.Key
		if bare(k) {
			f := faces[*k.Text]
			f[b2i(!prefix[d.Terminal])] = true
			faces[*k.Text] = f
		}
	}
	scalar, marked := Neighbour{Kind: lexer.Variable}, Neighbour{Kind: lexer.Variable, TermFollows: true}
	n := len(classes)
	for i := range n {
		d := classes[i]
		if k := d.Key; bare(k) && faces[*k.Text] == [2]bool{true, true} {
			if prefix[d.Terminal] {
				classes[i].Key.NotPrev1 = []Neighbour{scalar}
				continue
			}
			classes[i].Key.NotPrev1 = []Neighbour{marked}
			c := k
			c.Prev1, c.NotPrev2 = &marked, takers
			classes = append(classes, ClassDecl{d.Terminal, c})
		}
	}
	return classes
}

// limitBlockBrace takes the { away from a block after a list operator whose PL_expect is XTERM: toke.c
// reads it as an anonymous hash, whatever the lexer decided, so `sprintf {$fh} $x` has no block to be
// an indirob; only the XREF operators read it as one. Only the { class that no neighbour conditions is
// cut: a class with a Prev1, Prev2, Next, NotText or NotNext of its own (as `sub open {`'s is) is a different reading of
// the { and keeps its reach.
func limitBlockBrace(classes []ClassDecl) {
	var xterm []Neighbour
	for _, d := range classes {
		if k := d.Key; d.Terminal == "LSTOP" && k.Text != nil && !slices.Contains(xrefListOperators, *k.Text) {
			xterm = append(xterm, Neighbour{Kind: lexer.Word, Text: *k.Text})
		}
	}
	for i, d := range classes {
		if k := d.Key; d.Terminal == "PERLY_BRACE_OPEN" && k.Prev1 == nil && k.Prev2 == nil && k.Next == nil &&
			k.NotText == nil && len(k.NotNext) == 0 {
			classes[i].Key.NotPrev1 = append(slices.Clone(k.NotPrev1), xterm...)
		}
	}
}
