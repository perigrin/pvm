import json,subprocess
S="/tmp/claude-0/s/688227450205/scratchpad/fcore"; W="/home/user/pvm/.claude/worktrees/flow-core/internal/"
M=[("flow/lower.go",a,b,"PackageOfModule|ModulesISA|TestReports$") for a,b in [
("inside(c.name, brought) && (written","true && (written"),("(written[c.isa] || !loads)","true"),("(written[c.isa] || !loads)","!loads"),("(written[c.isa] || !loads)","written[c.isa]"),
("(names == nil || !names.isModule(c.name))","true"),("|| slices.Contains(l.loaded.Loaded, c.name)\n",'\n'),("loads := l.unseen","loads := false"),
("loads = loads || name[0] < 'a'","loads = loads || name != \"\""),("here := !inside(name, brought) &&","here := !brought[name] &&"),("name := plainPackage(o.fixed.text)","name := colons(o.fixed.text)"),("name := plainPackage(o.fixed.text)","name := o.fixed.text"),
("return l.fillsClass(l.ops[o.op].Args[0])","return false"),("op.fills && l.foreign(op) &&","op.fills &&"),("here = !names.isModule(name)","here = true")]]
M+=[("flow/expressions.go",a,b,"ImportNotRead|TypeAt") for a,b in [("l.text(k[1])[0] == '$' &&",""),('strings.HasPrefix(l.text(k[2]), "[") &&',""),("!u.Hints && u.Pos <= l.at","u.Pos <= l.at")]]
M+=[("chart/load/load.go","declared && !inc.Known",x,"PackageOfModule|HasModule") for x in ("declared","declared && false")]
for f,a,b,t in M:
    s=open(W+f).read()
    if s.count(a)!=1: print("COUNT",s.count(a),a); continue
    s=s.replace(a,b)
    open(S+"/mut.go","w").write(s); json.dump({"Replace":{W+f:S+"/mut.go"}},open(S+"/mut.json","w"))
    r=subprocess.run(["go","test","-overlay",S+"/mut.json","./flow","./chart/load","-run",t],capture_output=True,text=True,cwd=W)
    print("caught" if "--- FAIL" in r.stdout else "NOT CAUGHT "+r.stdout[-200:]+r.stderr[-300:],"|",a[:60],"->",b[:50],flush=True)
