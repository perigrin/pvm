# final.py TAG [OUT]: the sums over the CPAN files, with the later runs in the place of the first; OUT gets the silent files and why
import sys,glob,re,collections
S='/tmp/claude-0/s/688227450205/scratchpad/fcore/tmp/'; T=sys.argv[1]
R=re.compile(r'^(/\S+): (\d+) answers not Scalar, of (\d+); (\d+) questions, of which perl refuses (\d+); (\d+) tests cut off(?:; (.*))?$')
rows={}
for g in ('rec.cp8.%s.*','rec.more.%s.*','rec.alone.%s*'):
    n=0
    for p in sorted(glob.glob(S+g%T)):
        o=p.replace('/tmp/rec.','/out/')
        if open(o,errors='replace').read().rstrip().split('\n')[-1] not in ('exit=0','exit=1'): print('not through',o.split('/')[-1]); continue
        for l in open(p,errors='replace'):
            m=R.match(l.rstrip('\n'))
            if m and not m[1].endswith('/bin/perl'):
                f=m[1].replace('/tmp/more/','/tmp/'); n+=1
                if g!='rec.cp8.%s.*' and f not in rows: print('only later',f)
                rows[f]=m
    print(g%T,n)
c=collections.Counter(files=len(rows)); d=collections.defaultdict(lambda:[0,0,0]); sil=[]
for f,m in rows.items():
    for k,i in (('told',2),('answered',3),('asked',4),('refused',5),('late',6)): c[k]+=int(m[i])
    D=f.split('/')[3]; d[D][0]+=1; w=m[7] or ''; d[D][2]+=int(m[2])
    if w.startswith('no answer: '): c['silent']+=1; d[D][1]+=1; sil.append((f,w[11:]))
    elif w: c['wide']+=1
print(dict(c)); print(len(d),'distributions;',sum(1 for x in d.values() if x[2]),'with answers not Scalar; without:',[k for k,x in d.items() if not x[2]])
for k,x in sorted(d.items(),key=lambda x:-x[1][1]):
    if x[1]*2>x[0]: print('mostly silent',k,x[1],'of',x[0])
if len(sys.argv)>2: open(sys.argv[2],'w').write(''.join('%s\t%s\n'%x for x in sorted(sil)))
