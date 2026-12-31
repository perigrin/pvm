import re,glob,sys,collections,random
N='/tmp/claude-0/s/688227450205/scratchpad/fu/fin/'; random.seed(int(sys.argv[2])); k=int(sys.argv[3])
g=collections.defaultdict(dict)
for p in sorted(glob.glob(N+sys.argv[1])):
    if p.endswith('.end'): continue
    for l in open(p,errors='replace'):
        m=re.match(r'  (/.*?): hover: ',l)
        if m: cur=m[1]; continue
        m=re.match(r'    (\d+):(\d+): narrower: hover of "(.*)": (.*), now (.*)',l)
        if m: g[m[4]+' -> '+m[5]].setdefault((cur,int(m[1])),(int(m[2]),m[3]))
for t,d in sorted(g.items(),key=lambda x:-len(x[1])):
    print('##',len(d),'lines',t)
    for (f,ln) in random.sample(sorted(d),min(k,len(d))):
        s=open(f,errors='replace').read().split('\n')[ln-1]; c,w=d[f,ln]
        print('   %s:%d:%d `%s` | %s'%(f.split('/')[-1],ln,c,w,s.strip()[:120]))
