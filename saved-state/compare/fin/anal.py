# the count with the library against the one without, over the parts that are done
import sys; sys.path.insert(0,'/tmp/claude-0/s/688227450205/scratchpad/fu/fin'); import ana; from ana import *
def rdl(w):
    r=collections.defaultdict(list)
    for p in sorted(glob.glob(N+'rl/*/'+w)):
        if not glob.glob(p[:-len(w)]+'end'): continue
        for l in open(p,errors='replace'):
            m=R.match(l.rstrip('\n'))
            if m: r[m[1],int(m[2])].append((m[4],m[5],m[6],int(m[3])))
            else: print('ODD',l[:200])
    return r
la,lb=rdl('old'),rdl('new')
files=set()
for e in glob.glob(N+'rl/*/end'): files|=set(open(N+'p/'+e.split('/')[-2]).read().split('\n'))
def tab(x,y): return {k:[r for r in x[k] if r[2]!='unread-import'] for k in x if k not in y and any(r[2]!='unread-import' for r in x[k])}
def sub(d): return {k:v for k,v in d.items() if k[0] in files}
if __name__=='__main__':
    print('files',len(files)-1)
    for t,x,y,x0,y0 in(('LOST',la,lb,a,b),('NEW',lb,la,b,a)):
        now,was=tab(x,y),sub(tab(x0,y0))
        print('#####',t,'with library',collections.Counter(r[0] for v in now.values() for r in v),'without',collections.Counter(r[0] for v in was.values() for r in v))
        print('## only with'); [print('%s:%d'%k,*r[:3],sep=' | ') for k in sorted(now) if k not in was for r in now[k]]
        print('## only without'); [print('%s:%d'%k,*r[:3],sep=' | ') for k in sorted(was) if k not in now for r in was[k]]
        print('## other level'); [print('%s:%d'%k,now[k],was[k]) for k in sorted(now) if k in was and sorted(r[0] for r in now[k])!=sorted(r[0] for r in was[k])]
    print('##### both, other level'); [print('%s:%d'%k,la[k],lb[k]) for k in sorted(la) if k in lb and sorted((r[0],r[2]) for r in la[k])!=sorted((r[0],r[2]) for r in lb[k])]
