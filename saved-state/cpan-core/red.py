import subprocess,sys,os
S='/tmp/claude-0/s/688227450205/scratchpad/fcore'
env=dict(os.environ,MORE=S+'/tmp/noexit')
def bad(ls):
    open(S+'/ask.pl','w').write(''.join(ls))
    return b'index out of range' in subprocess.run([S+'/ask.test','-test.run','TestZZ'],env=env,capture_output=True).stdout
L=open(sys.argv[1]).read().splitlines(True)
print(bad(L)); n=len(L)//2
while n:
    i=0
    while i<len(L):
        t=L[:i]+L[i+n:]
        if bad(t): L=t
        else: i+=n
    n//=2
print(''.join(L)); bad(L)
