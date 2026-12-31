import re
p='perl_test.go'; s=open(p).read()
i=s.index("func TestMethodWordsAgainstPerl");
t=s[i:]
t=re.sub(r'before := range \[\]string\{.*?\} \{\n','before := range []string{"", "use RdE; ", "use Hid; ", "use Hid @main::l; ", "use Unread \'mm\'; "} {\n',t,count=1)
t=re.sub(r'after := range \[\]string\{.*?\} \{\n','after := range []string{" {1}", " {1}, 2", " { a => 1 }", " {1} || 2", " [1]", " {1}, {2}"} {\n',t,count=1)
open(p,'w').write(s[:i]+t)
