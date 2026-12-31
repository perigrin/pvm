# sum.py GLOB: sums the per-file lines of records
import sys,glob,re,collections
R=re.compile(r'^(/\S+): (\d+) answers not Scalar, of (\d+); (\d+) questions, of which perl refuses (\d+); (\d+) tests cut off(?:; (.*))?$')
c=collections.Counter(); why=collections.Counter(); seen=set(); fs=collections.defaultdict(list)
for g in sorted(glob.glob(sys.argv[1])):
    for l in open(g,errors='replace'):
        m=R.match(l.rstrip('\n'))
        if not m or m[1].endswith('/bin/perl'): continue
        if m[1] in seen: print('twice',m[1])
        seen.add(m[1]); c['files']+=1
        for k,i in (('told',2),('answered',3),('asked',4),('refused',5),('late',6)): c[k]+=int(m[i])
        w=m[7] or ''
        if w.startswith('no answer: '): c['silent']+=1; w=re.sub(r'\d+','N',w[11:]); why[w[:70]]+=1; fs[w[:70]].append(m[1])
        elif w: c['wide']+=1
print(dict(c))
if len(sys.argv)>2:
    for w,n in why.most_common(60): print(n,w,'' if n>2 else ' '.join(x.replace('/opt/corpora/perl5/','') for x in fs[w]))
