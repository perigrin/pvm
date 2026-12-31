import json,subprocess
S="/tmp/claude-0/s/688227450205/scratchpad/fcore"; W="/home/user/pvm/.claude/worktrees/flow-core/internal/flow/"
M=[("lower.go","(op.declares == nil && !op.method || op.fills || ","(op.declares == nil && !op.method || "),
("lower.go","op.declares == nil && !op.fills || op.method &&","op.declares == nil || op.fills || op.method &&"),
("lower.go","len(op.Args) > 0 && !l.fillsClass(op.Args[0])","false"),
("lower.go","			l.anyClass = true\n		}\n	}\n	l.overlooks","			_ = 1\n		}\n	}\n	l.overlooks"),
("lower.go","				} else if !ok {\n					l.anyClass = true","				} else if !ok {\n					_ = 1"),
("lower.go",'name != "("',"true"),
("lower.go","|| bare.MatchString(name) && fatComma.Match(l.src[t.Span().End:])",""),
("lower.go","|| bare.MatchString(name) && fatComma.Match(l.src[t.Span().End:])","|| bare.MatchString(name)"),
("lower.go","l.packages[name] || bare.MatchString(name) &&","bare.MatchString(name) &&"),
("lower.go","(l.ops[o.op].Kind == opChoice || l.ops[o.op].Kind == opArm)","false"),
("lower.go","return o.kind == resultOf && (l.ops","return o.kind != resultOf || (l.ops"),
("expressions.go","l.mayExit(at), l.fillsPackage(at)","l.mayExit(at), false"),
("expressions.go","return f.Fills[bareName(name)]","return len(f.Fills) > 0"),
("expressions.go","l.mayExit(name), l.fillsPackage(name)","l.mayExit(name), false")]
for f,a,b in M:
    s=open(W+f).read(); assert s.count(a)==1,(f,a)
    open(S+"/mut.go","w").write(s.replace(a,b)); json.dump({"Replace":{W+f:S+"/mut.go"}},open(S+"/mut.json","w"))
    r=subprocess.run(["go","test","-overlay",S+"/mut.json",".","-run","TestReports$"],capture_output=True,text=True,cwd=W)
    print("caught" if "--- FAIL" in r.stdout else "NOT CAUGHT "+r.stdout[-300:]+r.stderr[-300:],"|",a[:70],"->",b[:60],flush=True)
