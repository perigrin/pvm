import sys; sys.path.insert(0,'/tmp/claude-0/s/688227450205/scratchpad/fu/fin'); from ana import *
o=collections.defaultdict(list)
for l in open(N+'few.old',errors='replace'):
    m=R.match(l.rstrip('\n'))
    if m: o[m[1],int(m[2])].append((m[4],m[5],m[6],int(m[3])))
few=set(l.strip() for l in open(N+'few'))
oi={k for k in o}
def show(t,ks,x):
    print('=====',t,len(ks))
    for k in sorted(ks): print('%s:%d'%k,*['%s %s [%s]'%(r[0],r[1],r[2]) for r in x[k]],sep=' | ')
B={k for k in b if k[0] in few}
show('new now, not in the old flow',{k for k in B if k not in o and k not in a},b)
show('old flow had as new, gone now',{k for k in o if k not in b and k not in a},o)
show('lost now, old flow had it',{k for k in a if k[0] in few and k not in b and k in o},a)
show('lost by old flow, back now',{k for k in a if k[0] in few and k in b and k not in o},b)
d=[k for k in B if k in o and sorted(r[:3] for r in b[k])!=sorted(r[:3] for r in o[k])]
print('===== worded otherwise',len(d))
for k in sorted(d): print('%s:%d'%k); print('   -',o[k]); print('   +',b[k])
