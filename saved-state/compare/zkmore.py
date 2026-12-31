import re
p='/tmp/claude-0/s/688227450205/scratchpad/fu/dev/internal/flow/zk_scratch_test.go'
s=open(p).read()
s=s.replace('''					count[key]++
''','''					count[key]++
					if len(left) > 1 && !strings.Contains(rs[0], "PRIVATEREF") {
						fmt.Printf("AT %s:%d infer %d flow %v %s %.60q\\n", f, 1+strings.Count(string(src[:n.Span().Start]), "\\n"), old, left, n.Symbol(), src[n.Span().Start:n.Span().End])
					}
''')
open(p,'w').write(s)
