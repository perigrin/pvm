import re,glob,sys,collections
N='/tmp/claude-0/s/688227450205/scratchpad/fu/fin/'
pat=sys.argv[1]; kind=sys.argv[2] # e.g. b 'gone: hover'
for p in sorted(glob.glob(N+pat)):
    if p.endswith('.end'): continue
    cur=None; g=collections.OrderedDict()
    for l in open(p,errors='replace'):
        m=re.match(r'  (/.*?): hover: ',l)
        if m: cur=m[1]; continue
        m=re.match(r'    (\d+):(\d+): '+kind+r' of "(.*)": (.*)',l)
        if m and cur: g.setdefault((cur,int(m[1])),[]).append((int(m[2]),m[4]))
    for (f,ln),cs in g.items():
        if f.endswith('compress/generic.pl'): continue
        src=open(f,errors='replace').read().split('\n')[ln-1]
        c=[x[0] for x in cs]; r=[]
        for x in c:
            if r and x<=r[-1][1]+12: r[-1][1]=x
            else: r.append([x,x])
        w=collections.Counter(x[1] for x in cs).most_common(1)[0][0]
        print('%s:%d (%d) [%s]\n     %s'%(f.replace('/opt/corpora/',''),ln,len(cs),'; '.join(src[a-1:b] for a,b in r)[:120],src.strip()[:150]),'|',w)
