import re,sys,collections
K=collections.Counter(); E=collections.defaultdict(list)
L=open(sys.argv[1]).read().split('\n'); i=0
while i<len(L)-1:
    m=re.match(r'(\S+):(\d+) \((\d+)\) \[(.*)\]?$',L[i])
    if not m: i+=1; continue
    s=L[i+1] if i+1<len(L) else ''; t=m[4].rstrip(']'); f=m[1]; n=int(m[3])
    if re.search(r'^\s*(my )?sub \w+ ?\(',s) and '=' in t: k='default of a parameter'
    elif re.search(r'fileno\(\*|stat\(\*|tell\(\*',s): k='expression that names a handle'
    elif 'Pod-Simple/t/00about' in f: k='defined *{ } FAULT'
    elif re.search(r"t/modules/|Test2-Mock.t|Test2/Bundle",f): k='braces after an unknown sub'
    elif re.fullmatch(r'\(;? ?\)?;? ?\)?|\(; \)',t) or t.startswith('(@') or re.search(r'for .*\(',s) and t.startswith('('): k='parentheses'
    elif re.match(r'\s*use ',s): k='use'
    else: k='rest'
    K[k]+=n; E[k].append((f,m[2],n,t[:40],s.strip()[:90])); i+=2
for k,v in K.most_common(): print(v,len(E[k]),k)
if len(sys.argv)>2:
    for k in E:
        if k!='rest' or sys.argv[2]=='all':
            print('##',k)
            for e in E[k]: print('  ',e[0].split('/')[-1],*e[1:])
