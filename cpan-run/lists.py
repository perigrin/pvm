# lists.py: writes cp/lists/NN, whole distributions in the order of the list, and cp/left (generated files left out, with the file kept in their place)
import json,os,re,hashlib,collections
S='/WORK/'; C=S+'tmp/cpan/'; p=json.load(open(S+'cp/plan250.json'))
ok=[{l.split('\t')[0] for f in ('build.','build3.') for l in open(S+'cp/'+f+t) if l.split('\t')[1:2]==['ok']} for t in ('44','42')]
gen=re.compile(r'(?mi)^# *this (?:test|file) was (?:automatically )?generated (?:by|with) (Dist::Zilla::Plugin::[\w:]+)')
gate=re.compile(r'(?s)\A.{0,800}?(?:unless|if)\s*\(?\s*(?:!|not\b)?\s*\$ENV\{\W?((?:AUTHOR|RELEASE)_TESTING)\W?\}\s*\)?\s*(?:\{[^;]{0,200}?(?:skip_all|SKIP))')
gate2=re.compile(r'(?s)\A.{0,800}?skip_all[^;]{0,200}?\b(?:unless|if)\s*\(?\s*(?:!|not\b)?\s*\$ENV\{\W?((?:AUTHOR|RELEASE)_TESTING)\W?\}\s*\)?\s*;')
def norm(t): return re.sub(r"'[^']*'|\"[^\"]*\"|\d+|\w+(::\w+)+|\s+",'',re.sub(r'(?m)^\s*#.*|^__END__[\s\S]*|^=\w[\s\S]*?^=cut','',t))
files={}; common=collections.defaultdict(set)
for d in p['want']:
    if not all(d in o for o in ok): print('not built',d); continue
    fs=[]
    for top in ('lib','t'):
        for r,ds,f in os.walk(C+d+'/'+top): ds.sort(); fs+=[r+'/'+x for x in sorted(f) if x.endswith(('.pm','.t'))]
    fs=[C+d+'/'+x for x in sorted(os.listdir(C+d)) if x.endswith(('.pm','.t'))]+fs
    files[d]=fs
    for f in fs:
        if f.endswith('.t') and os.path.isfile(f): common[hashlib.md5(norm(open(f,errors='replace').read()).encode()).hexdigest()].add(d)
kept={}; left=open(S+'cp/left','w'); run=[]; why=collections.Counter()
for d,fs in files.items():
    r=[]
    for f in fs:
        if not os.path.isfile(f): continue
        if f.endswith('.t'):
            t=open(f,errors='replace').read(); k=None; m=gen.search(t[:3000]); g=gate.search(t) or gate2.search(t); h=hashlib.md5(norm(t).encode()).hexdigest()
            if m: k=m.group(1)
            elif g: k='runs only with '+g.group(1)
            elif len(common[h])>2: k='same text '+h[:6]
            if k:
                if k in kept: why[k]+=1; left.write('%s\t%s\t%s\n'%(f[len(C):],k,kept[k])); continue
                kept[k]=f[len(C):]
        r.append(f)
    run.append((d,r))
for k,v in why.most_common(30): print(v,k,kept[k])
os.makedirs(S+'cp/lists',exist_ok=True); part=[]; n=0
def flush():
    global part,n
    if part: open(S+'cp/lists/%03d'%n,'w').write('\n'.join('/tmp/cpan/'+f[len(C):] for f in part)+'\n'); n+=1; part=[]
for i,(d,r) in enumerate(run):
    for f in r:
        if len(part)>=400: flush()
        part.append(f)
flush(); print(len(run),'distributions',sum(len(r) for _,r in run),'files',n,'parts; the first 200:',sum(len(r) for _,r in run[:200]))
print(sorted(((len(r),d) for d,r in run),reverse=True)[:12])
