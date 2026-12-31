#!/bin/sh
# Export the open milestones to the wip/issues branch and push it. Run after changing issues.
set -e
cd /home/user/pvm/.claude/worktrees/issues; [ "$(git branch --show-current)" = wip/issues ]
D=docs/assessments/chart-consumer-api/chain; mkdir -p $D
for m in chart-consumer-api-a v0.1; do git zhi milestone show $m --format markdown 2>/dev/null | sed -e 's/[ \t]*$//' -e '$a\' > $D/$m.md; done
python3 -I - $D <<'P'
import re,sys
D=sys.argv[1]; rows=[]
for m in ('chart-consumer-api-a','v0.1'):
    f=f'{D}/{m}.md'; t=open(f).read()
    def cut(x):
        rows.extend(f'{x.group(2)} {l}' for l in re.findall(r'^- (\S+)$',x.group(4),re.M)); return x.group(1)+x.group(3)+'\n```'
    t=re.sub(r'(<!-- zhi:issue (\S+) -->\n## [^\n]*\n\n```yaml\n)((?:(?!```).)*?)\nlabels:\n((?:- \S+\n?)+)```',cut,t,flags=re.S); open(f,'w').write(t)
open(f'{D}/labels.txt','w').write('\n'.join(rows)+'\n')
P
git add docs; git diff --cached --quiet && { echo unchanged; exit 0; }
printf 'docs(chart): save the open issues\n\nThe issue store cannot be pushed from here. Restore with:\ngit zhi milestone import <file>, then git zhi issue edit <id> --label <label> for each line\nof labels.txt. An import with the labels in the file writes refs that break git fetch.\n\nClaude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N\n' | git commit -q -F - || { git add docs; exit 1; }
git push -q origin HEAD:refs/heads/wip/issues; git ls-remote origin refs/heads/wip/issues
