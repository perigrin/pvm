# new8.py TAG: what the new parts have that the old ones had not: files too narrow, panics, tests cut off, parts that died
import sys,glob,re
S="/tmp/claude-0/s/688227450205/scratchpad/fcore/"; T=sys.argv[1]
def read(gs):
    bad,late={}, set()
    for g in gs:
        for p in glob.glob(S+g):
            f=None
            for l in open(p,errors='replace'):
                l=l.rstrip('\n')
                m=re.match(r'^\s+code_test\.go:\d+: (/\S+?)(, .*)?:( .*)?$',l)
                if m:
                    f=None
                    if m[2]: f=m[1]; bad.setdefault(f,[])
                    k=re.search(r'; (\d+) tests cut off',l)
                    if k and k[1]!='0' and not m[1].endswith('/perl'): late.add(m[1])
                elif re.match(r'^    ?code_test|^---|^exit',l): f=None
                elif f: bad[f].append(l.strip())
                if re.search(r'panic|SIGSEGV|out of memory',l,re.I) and '/tmp/cpan' not in l and not f: print('PANIC?',p.split('/')[-1],l[:200])
            if '/cp8.' in p and l.startswith('exit=') and l not in('exit=0','exit=1'): print('DIED',p.split('/')[-1],l)
    return bad,late
ob,ol=read(['out/cp.%s.*'%T,'out/rest.%s.*'%T,'out/bad.%s'%T]); nb,nl=read(['out/cp8.%s.*'%T])
for f in sorted(nb): print('NARROW','known' if f in ob else 'NEW',f[10:],len(nb[f]),'' if f in ob else ' | '.join(nb[f][:3]))
for f in sorted(nl): print('LATE','known' if f in ol else 'NEW',f[10:])
