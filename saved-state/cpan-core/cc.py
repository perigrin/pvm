import sys
D='/tmp/claude-0/s/688227450205/scratchpad/fcore/cnt.'
r=lambda v:{l.split()[0]:list(map(int,l.split()[1:])) for l in open(D+v)}
a,b=r(sys.argv[1]),r(sys.argv[2]); d={k:b[k][1]-a[k][1] for k in a}
print('more',len([1 for x in d.values() if x>0]),sum(x for x in d.values() if x>0),'fewer',len([1 for x in d.values() if x<0]),sum(x for x in d.values() if x<0))
for k in sorted(d,key=lambda k:-abs(d[k]))[:12]: print(d[k],k[25:])
