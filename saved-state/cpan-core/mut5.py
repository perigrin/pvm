import json,subprocess
S="/tmp/claude-0/s/688227450205/scratchpad/fcore"; W=S+"/c5/internal/flow/"
T="Kept|TestReports$|TestModule|TestMisspelt|TestMethods|TestNumeric"
M=[("lower.go",r"subName = regexp.MustCompile(`^\s+([\w:'",r"subName = regexp.MustCompile(`^\s+([\w:"),
("lower.go","	if v == 0 {\n		l.unseen = true\n		return\n	}\n	isa","	isa"),
("lower.go",'		l.unseen = true\n		return\n	}\n	isa','		return\n	}\n	isa'),
("lower.go",'l.codeIn(colons(d.Package)+"::"+d.Name)','l.codeIn(d.Package+"::"+d.Name)'),
("lower.go","{colons(u.Package), colons(u.Around)}","{u.Package, u.Around}"),
("lower.go",' || c.name == "UNIVERSAL" && c.isa == 0)',")"),("lower.go",' && c.isa == 0)',")"),("reports.go","r.diesItself(d, &r.ops[d]) && ",""),("reports.go","in == r.ops[id].block && d < id || skips(in)","skips(in)"),("reports.go","in == r.ops[id].block && d < id || skips(in)","in == r.ops[id].block && d < id"),("reports.go","return before\n","return true\n"),("reports.go","return before\n","return false\n"),
("lower.go","strings.Contains(short, \"'\")","false"),("lower.go","		name = colons(name)\n		if in","		if in"),
("lower.go"," || op.method && l.otherClass(op.Args[0])",""),("lower.go","op.method && l.otherClass(op.Args[0]))","op.method)"),
("expressions.go",'oldColons.ReplaceAllString(name, "::$1")',"name"),
("reports.go","v > 0 && got&Undef != 0","v > 0"),("reports.go"," && r.eachRound(v, at)",""),("reports.go","&& r.ops[w.op].elem == '['","&& false")]
for f,a,b in M:
    s=open(W+f).read(); assert s.count(a)==1,(f,a,s.count(a))
    open(S+"/mut.go","w").write(s.replace(a,b)); json.dump({"Replace":{W+f:S+"/mut.go"}},open(S+"/mut.json","w"))
    r=subprocess.run(["go","test","-overlay",S+"/mut.json","./internal/flow","-run",T],capture_output=True,text=True)
    print("caught" if "--- FAIL" in r.stdout else "NOT "+r.stdout[-200:]+r.stderr[-300:],"|",a[:70].replace("\n"," "),flush=True)
