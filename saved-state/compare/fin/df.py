# hv.py FILE LINE [psc...]: hover at each column of a line, joined
import subprocess,json,sys,itertools
def ask(psc,path,line,inc):
    src=open(path,encoding='latin-1').read(); t=src.split('\n')[line-1]
    p=subprocess.Popen([psc,'lsp']+inc,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL)
    def send(m):
        b=json.dumps(dict(jsonrpc='2.0',**m)).encode(); p.stdin.write(b'Content-Length: %d\r\n\r\n'%len(b)+b); p.stdin.flush()
    def recv(i):
        while True:
            n=0
            while (l:=p.stdout.readline().strip()):
                if l.lower().startswith(b'content-length'): n=int(l.split(b':')[1])
            m=json.loads(p.stdout.read(n))
            if m.get('id')==i and 'method' not in m: return m
    u='file://'+path
    send(dict(id=1,method='initialize',params=dict(processId=None,rootUri=None,capabilities={}))); recv(1)
    send(dict(method='initialized',params={}))
    send(dict(method='textDocument/didOpen',params=dict(textDocument=dict(uri=u,languageId='perl',version=1,text=src))))
    out=[]
    for c in range(len(t)):
        send(dict(id=10+c,method='textDocument/definition',params=dict(textDocument=dict(uri=u),position=dict(line=line-1,character=c))))
        r=recv(10+c).get('result'); x=r and r.get('contents'); x=x.get('value') if isinstance(x,dict) else x
        out.append((t[c],x))
    p.kill(); print(psc.split('/')[-2])
    for k,g in itertools.groupby(out,lambda x:x[1]): print('    %-30r %r'%(''.join(x[0] for x in g),k))
inc=['-I','/opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi','-I','/opt/perl-5.42.0/lib/5.42.0'] if '-l' in sys.argv else []
a=[x for x in sys.argv[1:] if x!='-l']
import os
for b in('i','f'): ask('/tmp/claude-0/s/688227450205/scratchpad/fu/fin/%s/psc'%b,os.path.abspath(a[0]),int(a[1]),inc)
