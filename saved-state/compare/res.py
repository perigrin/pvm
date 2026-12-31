import re,sys
def res(p,picks):
    s=open(p).read(); parts=re.split(r'(<<<<<<< ours\n.*?>>>>>>> theirs\n)',s,flags=re.S); k=0
    for i,x in enumerate(parts):
        if x.startswith('<<<<<<< ours'):
            m=re.match(r'<<<<<<< ours\n(.*?)\|\|\|\|\|\|\| base\n(.*?)=======\n(.*?)>>>>>>> theirs\n',x,re.S)
            f=picks[k]; k+=1; parts[i]=f(m[1],m[3]) if callable(f) else f
    assert k==len(picks),(p,k); open(p,'w').write(''.join(parts))
O=lambda o,t:o; T=lambda o,t:t; B=lambda o,t:o+t
def two(o,t):
    a='''			l.fork(l.emit(a, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runsObject}), out, at, won)
'''
    assert a in o
    o=o.replace(a,'''			held = l.held(a, x)
			test = l.emit(a, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runsObject, lends: l.lendsOf(l.operand(held))})
			l.fork(test, out, at, won)
''')
    b='''		x, won, at = l.matchOr(a, name != "//")
'''
    assert b in o
    o=o.replace(b,b+'''		held = x
''')
    c='''		x = result(l.emit(a, Op{Kind: opMade, Name: "text", Type: one(is)}))
'''
    assert c in o
    o=o.replace(c,c+'''		held = x
''').replace('	var x Operand\n','	var x, held Operand\n	test := OpID(none)\n')
    return o
res('expressions.go',[O,two,'''	arm := l.after(n, test, held, ScalarContext, keep[stops])
	l.ops[arm.op].names = l.operand(x)
''',T,'''	x := l.function(n, name, l.split(down(args, true)), ctx)
	if handle != (Operand{}) {
		l.looks(n, "*{}", handle)
	}
''','''	case "defined", "exists":
		if len(args) == 1 && (down(args[0], false).Symbol() == "amper" || is(down(args[0], false), "term ::= term ARROW PERLY_AMPERSAND")) { // that calls nothing
			made := Op{Kind: opMade, Name: name, Type: one(Boolean)}
			if code, x := l.callee(args[0]); x != (Operand{}) {
				l.looks(n, "&{}", x)
				if code == 0 {
					made.Args = []Operand{x}
				}
			}
			return result(l.emit(n, made))
'''])
res('loop.go',[T]); res('groups.go',[T,T,T,T]); res('program.go',[B]); res('rules.go',[T])
res('strings.go',['''	x := result(l.emit(n, Op{Kind: opMade, Name: "text", Type: one(Str)}))
	if l.overloads && len(pieces) > 0 { // an object that comes first has its `.` called with what is after it
		x, pieces = pieces[0], pieces[1:]
	}
'''])
res('lower.go',['''	l := &lowerer{Program: &Program{halt: h, most: maxPlaces, forks: map[node][]Operand{}, twice: map[varID][]span{}, paths: map[path]varID{}, keys: map[string]keyID{}, classes: map[string]varID{}},
''',B,B])
res('flow_test.go',[lambda o,t:'\n'.join(o.split('\n')[:2])+'\n'+t])
