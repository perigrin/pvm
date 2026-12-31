import sys,re; sys.path.insert(0,'/tmp/claude-0/s/688227450205/scratchpad/fu/fin'); from ana import *
F='/tmp/claude-0/s/688227450205/scratchpad/fu/'
kn=set(); kr=set()
for f in('all205.txt','notes178.txt','rep.f','rep.now'):
    for l in open(F+f,errors='replace'):
        m=re.match(r'(?:ZQ |#\d+ |## \d+ )(\S+):(\d+)',l)
        if m: kn.add((re.sub(r'^(?:/opt/corpora/)','',m[1]).split('PerlOnJava/')[-1],int(m[2])))
def sh(p): return re.sub(r'^(?:/opt/corpora/)','',p).split('PerlOnJava/')[-1]
def kind(f):
    s=set()
    for l in open(F+f,errors='replace'):
        m=re.match(r'(?:ZQ |#\d+ |## \d+ )(\S+):(\d+)',l)
        if m: s.add((sh(m[1]),int(m[2])))
    return s
L={f:kind(f) for f in('all205.txt','notes178.txt','rep.f','rep.now')}
print({f:len(v) for f,v in L.items()})
new=[k for k in b if k not in a and any(r[2]!='unread-import' for r in b[k])]
print('new lines',len(new)); c=collections.Counter()
for k in sorted(new):
    w=tuple(f for f in L if (sh(k[0]),k[1]) in L[f]); c[w,b[k][0][0]]+=1
    if not set(w)&{'all205.txt','notes178.txt'}: print('%s:%d'%k,w,b[k][0][:3])
for k,v in c.most_common(): print(v,k)
print('=================')
ent=[]
for l in open(F+'notes178.txt',errors='replace'):
    m=re.match(r'## (\d+) (?:same as \d+ )?(\S+):(\d+)(.*)',l)
    if m: ent.append((sh(m[2]),int(m[3]),m[4]))
cur=[((sh(k[0]),k[1]),r) for k in new for r in b[k] if r[0]=='info' and r[2]!='unread-import']
cs=collections.Counter(k for k,_ in cur); es=collections.Counter((e[0],e[1]) for e in ent)
print('notes now',len(cur),'entries then',len(ent))
print('then, not now'); [print('  ',n,k,es[k],cs[k]) for n,k in enumerate(sorted(es)) if cs[k]<es[k]]
print('now, not then'); [print('  ',k,cs[k],es[k],[r[1][:150] for q,r in cur if q==k]) for k in sorted(cs) if cs[k]>es[k]]
