p='docs/assessments/flow-switch/differences.md'
s=open(p).read()
def sub(a,b):
    global s
    assert s.count(a)==1,(a[:60],s.count(a)); s=s.replace(a,b)
i=s.index('### 18.2 The hover'); s=s[:i]
sub('''Nine others are
the same note at another place of the same line or the next one.''','''Nine others are
the same note at another place or with another text.''')
open(p,'w').write(s)
