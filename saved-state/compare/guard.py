import re
n=0
for l in open('/tmp/claude-0/s/688227450205/scratchpad/fu/new.f',errors='replace'):
    m=re.match(r'ZQ (.*?):(\d+) info (.*?) \[[a-z-]*\] \| (.*?) \| (.*)',l)
    if not m or 'one path' not in l: continue
    v=re.findall(r'\$\{?\w+(?:->)?(?:[\[{][^\]}]*[\]}])?',m[4])
    if not v: continue
    src=open(m[1],errors='replace').read().split('\n'); k=int(m[2])
    v=v[0]; q=re.escape(v)
    ctx='\n'.join(src[max(0,k-4):k])
    if re.search(r'defined\s*\(?\s*'+q+r'|(?:if|unless|while)\s*\(?!?\s*'+q+r'\s*(?:;|\)|&&|and\b|\?)|'+q+r'\s*(?:&&|and\b|\?(?!\?))|!\s*'+q+r'\s*(?:\|\||or\b)',ctx):
        n+=1; print(m[1][-50:],k,v,m[3][:70]); print('    '+'\n    '.join(x[:110] for x in src[max(0,k-4):k]))
print(n)
