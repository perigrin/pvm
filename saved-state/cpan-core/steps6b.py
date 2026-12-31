import re,os
S="/tmp/claude-0/s/688227450205/scratchpad/fcore"; F=S+"/t6b/internal/flow/"
full=open(F+"classes_test.go").read(); base=open(S+"/t5b/internal/flow/classes_test.go").read()
def fn(name):
    i=full.index("func "+name+"("); i=full.rindex("\n\n",0,i)+2; j=full.index("\n}\n",i)+3
    return full[i:j]+"\n"
P,I,N=fn("TestPackageOfModule"),fn("TestModulesISA"),fn("TestImportNotRead")
mark="// TestMisspeltBesideModule:"
def tests(*ps): return base.replace(mark,"".join(ps)+mark)
assert tests(P,I,N)==full
rf=open(F+"README.md").read(); rb=open(S+"/t5b/internal/flow/README.md").read()
i=rf.index("- the loader does not read a name after a `!`"); j=rf.index("\n- ",i)+1
row=rf[i:j]
i=rf.index("- an overloaded operator may write its other operand"); k=rf.index("\n- ",i)+1; io=rf[i:k]
rd,rg=open(S+"/row.d").read(),open(S+"/row.g").read()
end="- a value that may lead to more than 30 places"
assert rf.count(rd+rg+end)==1
i=rf.index("- a module that is not found, or that the loader"); opens=rf[i:rf.index("\n- ",i)+1]
r1=rf.replace(io,"").replace(opens,"")            # first + the row of the fourth
i=rb.index("- a package of the file has only the methods"); i2=rb.index("- nor is a module seen to put a sub in the place",i)
r4=(rb[:i2]+row+rb[i2:]).replace(end,rd+end)          # fourth alone
def w(n,**fs):
    os.makedirs(f"{S}/st6b/{n}",exist_ok=True)
    for f,t in fs.items(): open(f"{S}/st6b/{n}/{f.replace('_go','.go').replace('_md','.md')}","w").write(t)
g=lambda f: open(F+f).read()
w(1,**{"expressions_go":g("expressions.go"),"classes_test_go":tests(N),"README_md":r4})
w(2,**{f.replace(".go","_go"):g(f) for f in ("lower.go","analyze.go","compile.go","corpus_test.go","programs_test.go")},classes_test_go=tests(P,N),README_md=r1)
w(3,pick_go=g("pick.go"),classes_test_go=full)
w(4,reports_go=g("reports.go").replace("(r.anytime || r.diesItself(d, &r.ops[d]))","r.diesItself(d, &r.ops[d])"),match_test_go=g("match_test.go"))
w(5,reports_go=g("reports.go"),perlcalls_test_go=g("perlcalls_test.go"))
w(6,README_md=rf)
