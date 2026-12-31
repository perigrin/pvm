p='internal/flow/deep_test.go'; s=open(p).read()
i=s.index('import ('); j=s.index(')',i)
block=s[i:j]
for x in('"os"','"path/filepath"'):
    if x not in block: block=block.replace('import (\n','import (\n\t'+x+'\n',1)
if 'chart/load' not in block: block=block.rstrip('\n')+'\n\n\t"tamarou.com/pvm/internal/chart/load"\n'
open(p,'w').write(s[:i]+block+s[j:])
