set -e
cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow
sed -i 's/r\.items(x\.Args\[0\])/r.itemsOf(x.Args[0])/; s/^\/\/ items is how many/\/\/ itemsOf is how many/; s/func (r \*run) items(/func (r *run) itemsOf(/' counts.go
go vet .
go test . -run 'TestReports$' -count=1
sh $S/ct.sh 1 2 3 | grep -c "^--- PASS"
cp counts.go $S/counts.keep; cp $S/hold/zq_test.go .
python3 - <<'E'
s=open('counts.go').read()
a='''			}
			told = told || text != ""
'''
assert s.count(a)==1
s=s.replace(a,'''			case m >= 0 && n != m:
				say(o.start, o.end, source.Info, fmt.Sprintf("MAY value of %q is %d to %d", key, n, m))
				continue
'''+a)
a='''			text = fmt.Sprintf(textArguments, i+1, a.nameOf(b, op), n)
'''
assert s.count(a)==1
s=s.replace(a,a+'''		case m >= 0 && n != m:
			say(o.start, o.end, source.Info, fmt.Sprintf("MAY argument %d of %s is %d to %d", i+1, a.nameOf(b, op), n, m))
			continue
''')
open('counts.go','w').write(s)
E
go test -c -o $S/vcc.test . || true
cp $S/counts.keep counts.go; mv zq_test.go $S/hold/
ls -la $S/vcc.test
