import sys
p=sys.argv[1]; s=open(p).read()
a='''- code in a pattern that is put in as text is not seen to run where a module'''
assert s.count(a)==1
s=s.replace(a,'''- what a comment of a pattern has is read as code where not the pattern but a `use re '/x'` before it has the flag, as in
  `use re '/x'; my $x = 1; "a" =~ /a # @{[ $x = {} ]}` with the end of the pattern on the next line;
'''+a)
open(p,'w').write(s)
