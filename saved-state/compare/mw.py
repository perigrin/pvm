import re,collections,sys
t=open(sys.argv[1]).read(); c=collections.Counter(); ex={}
for m in re.finditer(r'perl_test.go:\d+: (\S+?):? (.*?)\n\s+(.*)\n',t):
    msg=re.sub(r'line \d+: ','',m[2]);
    if False: continue
    call=re.search(r'my @r = \((.*)\);$',m[3]); sub=re.search(r"'Cls'; (.*?)my @r",m[3])[1]; before=m[3].split('sub UNIVERSAL')[0].strip()
    k=(call[1],msg[:60]); c[k]+=1; ex.setdefault(k,set()).add((before,sub.strip()))
for k,n in c.most_common(200): print(n,k, sorted(ex[k])[:3] if n<40 else '')
