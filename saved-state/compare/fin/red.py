import subprocess,sys
N='/tmp/claude-0/s/688227450205/scratchpad/fu/fin/'
L="-I /opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi -I /opt/perl-5.42.0/lib/5.42.0".split()
def bad(ls):
    open(N+'k/red.pl','w').write('\n'.join(ls)+'\n')
    o=subprocess.run([N+'compare']+L+['-places','100000',N+'i/psc',N+'f/psc',N+'k/red.pl'],capture_output=True).stdout
    return b'gone: definition' in o
ls=open('/opt/corpora/perl5/cpan/Compress-Raw-Zlib/t/02zlib.t',encoding='latin-1').read().split('\n')
n=len(ls)//2
while n>=1:
    i=0
    while i<len(ls):
        t=ls[:i]+ls[i+n:]
        if t and bad(t): ls=t
        else: i+=n
    n//=2
bad(ls); print('\n'.join(ls))
