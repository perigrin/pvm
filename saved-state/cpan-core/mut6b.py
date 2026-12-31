import sys,json,subprocess
S="/tmp/claude-0/s/688227450205/scratchpad/fcore"; W=S+"/t6b/internal/flow/"
M=[("expressions.go","len(k) == 3 && !l.shows &&","len(k) == 3 &&","TypeAt"),
("reports.go","(r.anytime || r.diesItself(d, &r.ops[d]))","r.diesItself(d, &r.ops[d])","."),
("expressions.go","!u.Hints && u.Pos <= l.at+k[0].Span().Start && u.In(l.pkg)","false","ImportNotRead"),
("expressions.go","!u.Hints && u.Pos <= l.at+k[0].Span().Start && u.In(l.pkg)","!u.Hints && u.Pos <= l.at+k[0].Span().Start","ImportNotRead"),
("expressions.go","!u.Hints && u.Pos <= l.at+k[0].Span().Start && u.In(l.pkg)","!u.Hints && u.In(l.pkg)","ImportNotRead"),
("pick.go",'in != "" && !l.packages[in] || slices.Contains(l.loaded.Loaded, in)',"false","ModulesISA"),
("pick.go",'in != "" && !l.packages[in] || slices.Contains(l.loaded.Loaded, in)','in != "" && !l.packages[in]',"ISA"),
("lower.go","here = !names.isModule(name)","here = true","PackageOfModule"),
("lower.go","here = !names.isModule(name)","here = false","PackageOfModule"),
("lower.go",' && !strings.HasSuffix(file, strings.ReplaceAll(name, "::", "/")+".pm")',"","PackageOfModule"),
("reports.go",r"|-[\s\v])[",")[","NumericStrings"),("reports.go",r"|-[\s\v])[",r"|[-+][\s\v])[","NumericStrings"),("reports.go",r"|-[\s\v])[",r"|-)[","NumericStrings")]
for f,a,b,t in M:
    s=open(W+f).read(); assert s.count(a)==1,(f,a)
    open(S+"/mut.go","w").write(s.replace(a,b)); json.dump({"Replace":{W+f:S+"/mut.go"}},open(S+"/mut.json","w"))
    r=subprocess.run(["go","test","-overlay",S+"/mut.json","./internal/flow","-run",t],capture_output=True,text=True)
    print("caught" if "--- FAIL" in r.stdout else "NOT CAUGHT "+r.stdout[-300:]+r.stderr[-300:],"|",f,b[:60],flush=True)
