# cpantxt.py OUT REC42GLOB REC44GLOB: the distributions in the order of use, each with a file whose answers are not Scalar on both perls
import sys,re,glob,collections
S="/WORK/lanes/"
R=re.compile(r'^/tmp/cpan/([^/]+)/(\S+): (\d+) answers not Scalar, of (\d+)')
def read(g):
    c=collections.Counter()
    for f in glob.glob(g):
        for l in open(f,errors='replace'):
            m=R.match(l)
            if m: c[m[1]]+=int(m[3]); c[m[1]]+=0
    return c
a,b=read(sys.argv[2]),read(sys.argv[3])
order=[re.sub(r'\.(tar\.gz|tgz|tar\.bz2|zip)$','',l.split('\t')[0].split('/')[-1]) for l in open(S+'w/cpan200/dists.tsv')]
have=[d for d in order if a[d] and b[d]]
print(len(a),len(b),'distributions with files;',len(have),'with answers on both; not in the order:',sorted(set(a)-set(order)),'; no answers:',[d for d in a if not(a[d] and b[d])])
open(sys.argv[1],'w').write(''.join(d+'\n' for d in have))
