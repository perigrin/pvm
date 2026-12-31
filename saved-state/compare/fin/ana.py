import re,glob,collections,sys
N='/tmp/claude-0/s/688227450205/scratchpad/fu/fin/'
R=re.compile(r'(/.*?):(\d+):(\d+): (\w+): (.*?) \[([\w-]*)\]$')
def rd(w):
    r=collections.defaultdict(list)
    for p in sorted(glob.glob(N+'r/*/'+w)):
        for l in open(p,errors='replace'):
            m=R.match(l.rstrip('\n'))
            if m: r[m[1],int(m[2])].append((m[4],m[5],m[6],int(m[3])))
            else: print('ODD',l[:200])
    return r
a,b=rd('old'),rd('new')
if __name__=='__main__':
    print('parts',len(glob.glob(N+'r/*/end')),'infer',sum(map(len,a.values())),'flow',sum(map(len,b.values())))
    for n,x,y in(('lost',a,b),('new',b,a)):
        c=collections.Counter(); out=[]
        for k in sorted(x):
            if k in y: continue
            for r in x[k]: c[r[0],r[2]]+=1; out.append('%s:%d:%d %s %s [%s]\n'%(k[0],k[1],r[3],r[0],r[1],r[2]))
        open(N+n,'w').writelines(out); print(n,len(out)); [print('  ',v,k) for k,v in c.most_common()]
    lv=[(k,a[k],b[k]) for k in a if k in b and sorted((r[0],r[2]) for r in a[k])!=sorted((r[0],r[2]) for r in b[k])]
    open(N+'level','w').writelines('%s:%d\n  - %s\n  + %s\n'%(k[0],k[1],x,y) for k,x,y in lv); print('other level or code on a line of both',len(lv))
