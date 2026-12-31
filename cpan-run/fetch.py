# fetch.py DIST-PATH...: gets these and what they need, by their META files, and unpacks each into a new directory. Runs none of it.
import sys, os, gzip, json, re, tarfile, urllib.request, subprocess, zipfile
S='/WORK/'; T=S+'cp/tar/'; C=S+'tmp/cpan/'; sys.setrecursionlimit(9999)
pk={}; body=False
for l in gzip.open('/WORK/cpan200/02packages.gz','rt',errors='replace'):
    if not body: body=not l.strip(); continue
    f=l.split()
    if len(f)==3: pk[f[0]]=f[2]
incs=[subprocess.run([p,'-e','print join "\\n",@INC'],capture_output=True,text=True).stdout.split('\n') for p in ('/opt/perl-5.42.0/bin/perl','/PERL544/bin/perl')]
def core(m):
    f=m.replace('::','/')+'.pm'
    return m=='perl' or m=='Config' or all(any(os.path.exists(d+'/'+f) for d in i) for i in incs)
name=lambda d: re.sub(r'\.(tar\.gz|tgz|tar\.bz2|zip)$','',os.path.basename(d))
def get(d):
    n=name(d); out=C+n
    if os.path.isdir(out): return out
    p=T+os.path.basename(d)
    if not os.path.exists(p):
        with urllib.request.urlopen('https://cpan.metacpan.org/authors/id/'+d,timeout=60) as r: b=r.read()
        open(p+'.part','wb').write(b); os.rename(p+'.part',p)
    tmp=out+'.new'; os.makedirs(tmp)
    if p.endswith('.zip'): zipfile.ZipFile(p).extractall(tmp)
    else: tarfile.open(p).extractall(tmp,filter='data')
    os.remove(p)
    top=os.listdir(tmp)
    if len(top)==1 and os.path.isdir(tmp+'/'+top[0]): os.rename(tmp+'/'+top[0],out); os.rmdir(tmp)
    else: os.rename(tmp,out)
    return out
def needs(dir):
    try: m=json.load(open(dir+'/META.json'))
    except Exception:
        try:
            import yaml; m=yaml.safe_load(open(dir+'/META.yml'))
        except Exception: return None
    if not isinstance(m, dict): return None
    out=set()
    if isinstance(m.get('prereqs'),dict):
        for ph in ('configure','build','runtime','test'): out|=set((m['prereqs'].get(ph) or {}).get('requires') or {})
    for k in ('requires','build_requires','configure_requires'):
        if isinstance(m.get(k),dict): out|=set(m[k])
    return out
def resolve(dists):
    order=[]; seen=set(); why={}; deps={}
    def go(d):
        if d in seen: return
        seen.add(d)
        try: dir=get(d)
        except Exception as e: why[d]='fetch: %s'%e; return
        n=needs(dir); deps[d]=[]
        if n is None: why[d]='no META'; n=set()
        for m in sorted(n):
            if core(m): continue
            if m not in pk: why.setdefault(d,'needs unknown '+m); continue
            deps[d].append(pk[m]); go(pk[m])
        order.append(d)
    for d in dists: go(d)
    return order,why,deps
if __name__=='__main__':
    want=[pk.get(a,a) if '/' not in a else a for a in (open(sys.argv[1][1:]).read().split() if sys.argv[1][0]=='@' else sys.argv[1:])]
    o,w,deps=resolve(want)
    xs=lambda d: any(f.endswith(('.xs','.c')) for _,_,fs in os.walk(C+name(d)) for f in fs)
    for d in o: print(name(d),'XS' if xs(d) else '-',w.get(d,''),sep='\t')
    json.dump({'order':[name(d) for d in o],'want':[name(d) for d in want],'deps':{name(k):[name(x) for x in v] for k,v in deps.items()},'why':{name(k):v for k,v in w.items()}},open(S+'cp/plan.json','w'),indent=1)
