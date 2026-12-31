import sys
def rd(f):
    d={}
    for l in open(f):
        p=l.split()
        if p and p[0]=='TY': d[p[1]]=p[3]
    return d
o,n=map(rd,sys.argv[1:]); print('\n'.join(f for f in o if o[f]!=n.get(f)))
