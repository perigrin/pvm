import re,sys,collections
def rd(f,ours):
    d=collections.defaultdict(list)
    for l in open(f,errors='replace'):
        m=re.match(r'^ZQ (\S+?):(\d+) (\w+) (.*?) \[([a-z-]+)\] \|(.*)$',l) if ours else re.match(r'^(\S+?):(\d+):\d+: (\w+): (.*) \[([a-z_-]+)\]$',l)
        if m and m.group(5) in('coercion-mismatch','type-mismatch','lossy-coercion'):
            d[(m.group(1).split('/unit/')[-1].split('/perl5/')[-1],int(m.group(2)))].append((m.group(3),m.group(4),m.group(6) if ours else ''))
    return d
a,b=rd(sys.argv[1],0),rd(sys.argv[2],1)
print('infer lines',len(a),'flow lines',len(b),'both',len(set(a)&set(b)))
want=sys.argv[3]
ks=sorted(set(a)-set(b)) if want=='lost' else sorted(set(b)-set(a)) if want=='new' else sorted(set(a)&set(b))
import random; random.seed(int(sys.argv[5]) if len(sys.argv)>5 else 1)
n=int(sys.argv[4]); ks=ks if len(ks)<=n else sorted(random.sample(ks,n))
for k in ks: print('%s:%d'%k,'|',a.get(k),'|',b.get(k))
