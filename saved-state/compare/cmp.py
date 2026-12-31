import re,collections
S='/tmp/claude-0/s/688227450205/scratchpad/fu/'
inf=collections.defaultdict(list); bad=0
for l in open(S+'inf.txt'):
    m=re.match(r'(/.*?):(\d+):(\d+): (\w+): (.*?) \[([\w-]*)\]$',l.strip())
    if m: inf[m[1],int(m[2])].append((m[4],m[5],m[6]))
    else: bad+=1
out=[];c=collections.Counter()
for l in open(S+'rep.f'):
    m=re.match(r'ZQ (\S+):(\d+) (\w+) (.*) \[([\w_-]*)\] \| (.*)',l)
    if not m: print('??',l[:200]);continue
    i=inf.get((m[1],int(m[2])))
    c[m[3],bool(i)]+=1
    if not i: out.append(l)
print(bad,c); open(S+'new.f','w').writelines(out)
