import sys,re,glob,os,gzip
S,D=sys.argv[1:3]
R=re.compile(r'^\s*code_test\.go:\d+: (/\S+): (\d+) answers not Scalar, of (\d+); (\d+) questions, of which perl refuses (\d+); (\d+) tests cut off(?:; (.*))?$')
rows=[];nar=[];parts={}
for g in sorted(glob.glob(S+'/fcore/out/cp8.4*')+glob.glob(S+'/fcore/out/4[24].[de].*')):
    n=os.path.basename(g); t=open(g,errors='replace').read(); done=bool(re.search(r'^exit=',t,re.M)) or not n.startswith('cp8')
    parts[n]=done; last=''
    perl='5.42.0' if ('42' in n.split('.')[:2]) else '5.44.0'
    for l in t.split('\n'):
        m=R.match(l)
        if m and not m[1].endswith('/bin/perl'):
            last=m[1].replace('/tmp/cpan/','cpan:').replace('/opt/corpora/perl5/','perl5:')
            why=re.sub(r'(/[\w.+-]+){2,}/?','PATH',m[7] or ''); why=''.join(c if 32<=ord(c)<127 else '?' for c in why)[:110].strip()
            rows.append('\t'.join([perl,n,'yes' if done else 'no',last,*m.groups()[1:6],why]))
        elif re.search(r'^\s+line \d+: .* is .*, and perl had',l): nar.append(f'{perl}\t{n}\t{last}\t{l.strip()[:200]}')
with gzip.GzipFile(D+'/cpan-core/files.tsv.gz','w',mtime=0) as f:
    f.write(('perl\tpart\tpart done\tfile\tnot Scalar\tanswers\tquestions\trefused\tcut off\tremark\n'+'\n'.join(rows)+'\n').encode())
open(D+'/cpan-core/narrow.tsv','w').write('\n'.join(nar)+'\n')
print(len(rows),len(nar),[k for k,v in parts.items() if not v])
import collections
c=collections.Counter()
for r in rows:
    x=r.split('\t')
    if x[2]=='yes': c[x[0],x[1][:3],'files']+=1; c[x[0],x[1][:3],'told']+=int(x[4]); c[x[0],x[1][:3],'ans']+=int(x[5])
print(dict(c))
