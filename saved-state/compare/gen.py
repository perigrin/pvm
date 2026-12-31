import re
src=open('refusal_codes_test.go').read()
def body(f):
    a=src.index('func '+f+'('); return src[a:src.index('\n}\n',a)]
def rows(f,part=None):
    out=[]
    for l in body(f).split('\n'):
        m=re.match(r'\t+((?:"(?:[^"\\]|\\.)*"|bits \+ "(?:[^"\\]|\\.)*"|nestedPrints\(.*?\) \+ "(?:[^"\\]|\\.)*")):\s+(.*?),(\s*//.*)?$',l)
        if m: out.append((m[1],m[2],m[3] or ''))
        elif re.match(r'\t+//',l): out.append((None,l.strip(),''))
    return out
code={'no':None,'infer.CodeCallArity':'"call_arity"','infer.CodeRefScalarSlot':'"ref_scalar_slot"','""':'""'}
def emit(name,rs,conv):
    print('\tt.Run("%s", func(t *testing.T) {\n\t\trefuses(t, map[string]string{'%name)
    for k,v,c in rs:
        if k is None: print('\t\t\t'+v); continue
        print('\t\t\t%s: %s,%s'%(k,conv(v),c))
    print('\t\t})\n\t})')
A='"call_arity"'
def arity(v): return A if v=='1' else '""'
emit('a builtin that is replaced',rows('TestBuiltinArityOverridden'),arity)
emit('how many arguments there are',rows('TestBuiltinArityCountsArguments')+[(k,'1' if 'Arity' in v else '0',c) for k,v,c in rows('TestEmptyListIsAnOperand') if k and k not in('"my $x; do($x, $x);\\n"',)],arity)
f=lambda no:(lambda v: {'no':no}.get(v) or code[v])
emit('when every reading is contradicted',rows('TestCallArityOnlyWhenEveryReadingContradicts'),f(A))
emit('a prototype that may be a signature',rows('TestParenthesizedPrototypeMayBeSignature'),f(A))
emit('a scalar that can be written',rows('TestRefScalarSlot')+[(None,"// perl refuses these too, and nothing is said",'')]+rows('TestRefScalarSlotMissed'),f('"ref_scalar_slot"'))
emit('a call with an ampersand',rows('TestAmpersandNameArity'),lambda v:v)
