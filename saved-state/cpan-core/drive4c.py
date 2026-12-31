# Lays review round of core-4 as three steps over c4 into st4c/{1,2,3}
import subprocess,os,shutil
S="/tmp/claude-0/s/688227450205/scratchpad/fcore"
a=S+"/c4/internal/flow/"; b=S+"/c5/internal/flow/"
rd=lambda p: open(p).read()
new={f:rd(b+f) for f in ["README.md","classes_test.go","expressions.go","lower.go","perlcalls_test.go","reports.go","reports_test.go"]}
old={f:rd(a+f) for f in new}
def wr(n,t):
    d=f"{S}/st4c/{n}"; os.makedirs(d,exist_ok=True)
    for f,x in t.items(): open(d+"/"+f,"w").write(x)
# step 1: rounds
t=dict(old); t["reports.go"]=new["reports.go"]; t["perlcalls_test.go"]=new["perlcalls_test.go"]
def rng(s,x,y): i=s.index(x); return i,s.index(y,i)
i,j=rng(old["lower.go"],"// keepsRounds has a variable","	for _, v := range l.unset {"); k,m=rng(new["lower.go"],"// keepsRounds has a variable","	for _, v := range l.unset {")
t["lower.go"]=old["lower.go"][:i]+new["lower.go"][k:m]+old["lower.go"][j:]
row="- a sub that a module gives another package"
k,m=rng(new["README.md"],row,"- `wantarray` in a sub that a sort");
t["README.md"]=new["README.md"][:k]+new["README.md"][m:]
wr(1,t)
# step 2: the old separator in variables
t=dict(t); t["expressions.go"]=new["expressions.go"]
L=[l for l in new["reports_test.go"].splitlines(1) if l not in old["reports_test.go"].splitlines(1)]
t["reports_test.go"]="".join(l for l in new["reports_test.go"].splitlines(1) if l not in L or "main'u" in l or "@A'c" in l)
wr(2,t); wr(3,new)
print(len(L))
