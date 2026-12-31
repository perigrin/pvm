import re,collections
S='/tmp/claude-0/s/688227450205/scratchpad/fu/'
have=collections.defaultdict(list)
for l in open(S+'rep.f'):
    m=re.match(r'ZQ (\S+):(\d+) (\w+) (.*) \[([\w_-]*)\] \| (.*)',l)
    if m: have[m[1],int(m[2])].append((m[3],m[4],m[5]))
gave={re.match(r'GAVEUP (\S+)',l)[1] for l in open(S+'rep8.txt') if l.startswith('GAVEUP')}
c=collections.Counter(); out=[]; codes=collections.Counter()
for l in open(S+'inf.txt'):
    m=re.match(r'(/.*?):(\d+):(\d+): (\w+): (.*?) \[([\w-]*)\]$',l.strip())
    if not m: continue
    codes[m[4],m[6]]+=1
    if m[6] in ('unread-import','loader-gap'): continue
    if (m[1],int(m[2])) not in have:
        c[m[4],m[6],'Undef' in m[5]]+=1; out.append(l)
open(S+'lost.f','w').writelines(out)
print(codes); print()
for k,v in c.most_common(): print(v,k)
