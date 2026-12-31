import re,sys,collections
c=collections.Counter()
for l in open(sys.argv[1]):
    m=re.match(r'(\S+):(\d+) \((\d+)\) \[',l)
    if m: c[m[1]]+=int(m[3])
print(len(c),sum(c.values()))
for f,n in c.most_common(25): print(n,f)
