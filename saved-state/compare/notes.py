import re
S='/tmp/claude-0/s/688227450205/scratchpad/fu/'
out=[];n=0;seen={}
for l in sorted(open(S+'new.f')):
    m=re.match(r'ZQ (\S+):(\d+) info (.*) \[([\w_-]*)\] \| (.*?) \| (.*)',l)
    if not m: continue
    f,ln,msg=m[1],int(m[2]),m[3]
    src=open(f,errors='replace').read().split('\n')
    key=(f.split('/')[-1],msg.split(';')[0],m[6])
    n+=1
    if key in seen: out.append(f'## {n} same as {seen[key]} {f}:{ln}'); continue
    seen[key]=n
    out.append(f"## {n} {re.sub('^/opt/(corpora/)?','',f)}:{ln} `{m[5]}` {msg}")
    g=re.search(r'line (\d+) gives',msg)
    var=re.search(r'[\$@%]\{?(\w+)',m[5]); v=var[1] if var else None
    lo=int(g[1]) if g else ln
    if g and lo<=ln:
        show=[i for i in range(lo,ln+1) if i in(lo,ln) or (v and re.search(r'[\$@%{]'+v+r'\b',src[i-1]))]
        if len(show)>14: show=show[:7]+show[-7:]
    else: show=range(max(1,ln-2),ln+1)
    out+= [f'  {i}: {src[i-1].strip()[:130]}' for i in show]
open(S+'notes178.txt','w').write('\n'.join(out))
