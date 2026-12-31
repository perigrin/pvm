# silent.py GLOB OUT: the files with no answer and why, sorted, for testdata
import sys,glob,re
rows=set()
for g in glob.glob(sys.argv[1]):
    for l in open(g,errors='replace'):
        m=re.match(r'^/tmp/cpan/(\S+): (\d+) answers.*?tests cut off; no answer: (.*)$',l.rstrip('\n'))
        if not m: continue
        w=m[3]
        w=re.sub(r'^no probe was reached: *$','none of the tests that are run reaches a probe' if m[1].endswith('.pm') else 'no probe was reached',w)
        w=re.sub(r"^no probe was reached: 1\.\.0 # *(?:skip(?:ped)?:?)? *",'it skips itself: ',w,flags=re.I)
        w=re.sub(r"^no probe was reached: (?:not ok \d+ - use |.*?Can't locate )([\w/:]+?)(?:\.pm)?(?: .*|;.*)$",lambda k:'there is no '+k[1].replace('/','::'),w)
        w=re.sub(r'^it does not parse here: *: *','psc does not read it: ',w)
        w=re.sub(r"Seeded srand with seed '\d+'","Seeded srand",w); w=re.sub(r'/tmp/\S+|/opt/\S+','...',w).strip(' ;')
        rows.add((m[1],w))
open(sys.argv[2],'w').write(''.join('%s\t%s\n'%r for r in sorted(rows))); print(len(rows))
import collections
for w,n in collections.Counter(re.sub(r'\d+','N',r[1]) for r in rows).most_common(22): print(n,w[:140])
