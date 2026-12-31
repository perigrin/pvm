import sys,re
sys.argv=['',sys.argv[1],sys.argv[2],'x','0']
exec(open('/tmp/claude-0/s/688227450205/scratchpad/fu/cq.py').read().split("want=sys")[0])
n=0; t={}
for k in sorted(set(a)&set(b)):
    x=sorted((s,m) for s,m,_ in a[k]); y=sorted((s,m) for s,m,_ in b[k])
    if x!=y:
        n+=1; key=re.sub(r'line \d+','line N',str((x[:1],y[:1]))); t.setdefault(key,[]).append(k)
print('differ',n)
for key,v in sorted(t.items(),key=lambda i:-len(i[1])): print(len(v),v[0],key[:300])
