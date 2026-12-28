"""Helpers for the hidden checks: everything goes in from outside (command line, HTTP, HTML), time comes from the clock file.
A check file: `from bench import *`, functions with @check("name"), at the end `main()`. Each check gets its own data directory.
A check fails by an exception (use `eq`, `ok`, `has`); its text becomes the reason. Results: {name: "pass" | reason}."""
import json,os,sys,subprocess,time,signal,socket,threading,re,shutil,tempfile,urllib.parse,http.client,http.server,traceback,html.parser,itertools
BIN=os.environ['TOOLSHED_BIN']; CODE=os.environ.get('CODE','')
CHECKS=[]
def check(name,timeout=60):
    def d(f): CHECKS.append((name,f,timeout)); return f
    return d
class Fail(Exception): pass
def ok(c,msg='condition does not hold'):
    if not c: raise Fail(msg)
def eq(a,b,msg=''):
    if a!=b: raise Fail(f'{msg}: got {a!r}, want {b!r}'[:600])
def has(s,x,msg=''):
    if x not in s: raise Fail(f'{msg}: {x!r} not in {str(s)[:300]!r}')
def wait(f,t=10,msg='did not happen in time',every=.05):
    end=time.time()+t
    while True:
        r=f()
        if r: return r
        if time.time()>end: raise Fail(msg)
        time.sleep(every)
def together(fs):
    """runs the functions at the same moment, returns their results in order (exceptions as values)"""
    bar=threading.Barrier(len(fs)); out=[None]*len(fs)
    def w(i,f):
        bar.wait()
        try: out[i]=f()
        except Exception as e: out[i]=e
    ts=[threading.Thread(target=w,args=x) for x in enumerate(fs)]; [t.start() for t in ts]; [t.join() for t in ts]; return out
def port():
    s=socket.socket(); s.bind(('127.0.0.1',0)); p=s.getsockname()[1]; s.close(); return p
# --- HTML
VOID={'area','base','br','col','embed','hr','img','input','link','meta','source','track','wbr'}
class Node:
    def __init__(s,tag,attrs=(),parent=None): s.tag=tag; s.attrs={k:('' if v is None else v) for k,v in attrs}; s.kids=[]; s.parent=parent
    def __getitem__(s,k): return s.attrs[k]
    def get(s,k,d=None): return s.attrs.get(k,d)
    @property
    def classes(s): return s.attrs.get('class','').split()
    def walk(s):
        for k in s.kids:
            if isinstance(k,Node): yield k; yield from k.walk()
    def all(s,tag=None,**a):
        """all('a'), all(id='x'), all('tr',cls='row'), all('input',name='q')"""
        c=a.pop('cls',None); return [n for n in s.walk() if (not tag or n.tag==tag) and (not c or c in n.classes) and all(n.attrs.get(k)==v for k,v in a.items())]
    def one(s,tag=None,**a):
        r=s.all(tag,**a)
        if not r: raise Fail(f'no element {tag or ""} {a or ""} on the page')
        return r[0]
    def text(s): return re.sub(r'\s+',' ',''.join(k if isinstance(k,str) else ' '+k.text()+' ' for k in s.kids if not(isinstance(k,Node) and k.tag in('script','style')))).strip()
class _P(html.parser.HTMLParser):
    def __init__(s): super().__init__(convert_charrefs=True); s.root=s.cur=Node('#root')
    def handle_starttag(s,t,a):
        if t in('li','tr','td','th','option','p','dt','dd'):    # implied end tags
            stop={'li':('ul','ol'),'tr':('table','tbody','thead'),'td':('tr',),'th':('tr',),'option':('select',),'p':('div','section','main','body','form','li','td'),'dt':('dl',),'dd':('dl',)}[t]
            n=s.cur
            while n.parent and n.tag not in stop:
                if n.tag==t or(t in('td','th') and n.tag in('td','th')): s.cur=n.parent; break
                n=n.parent
        n=Node(t,a,s.cur); s.cur.kids.append(n)
        if t not in VOID: s.cur=n
    def handle_startendtag(s,t,a): s.cur.kids.append(Node(t,a,s.cur))
    def handle_endtag(s,t):
        n=s.cur
        while n.parent and n.tag!=t: n=n.parent
        if n.parent: s.cur=n.parent
    def handle_data(s,d): s.cur.kids.append(d)
def dom(t): p=_P(); p.feed(t); return p.root
# --- a receiver for webhooks
class Receiver:
    """answers every POST with `status` (or status(event)), after `delay` seconds; `hang=True` never answers. got = [(time, headers, json)], headers[':body'] = the raw bytes"""
    def __init__(s,status=200,delay=0,hang=False,p=None):
        s.status=status; s.delay=delay; s.hang=hang; s.got=[]; s.port=p or port(); s.stopping=threading.Event(); s.start()
    def start(s):
        me=s
        class H(http.server.BaseHTTPRequestHandler):
            protocol_version='HTTP/1.1'
            def do_POST(h):
                b=h.rfile.read(int(h.headers.get('Content-Length') or 0))
                try: j=json.loads(b)
                except ValueError: j=None
                me.got.append((time.time(),{**{k.lower():v for k,v in h.headers.items()},':body':b},j))
                if me.hang: me.stopping.wait(120); h.close_connection=True; return
                if me.delay: me.stopping.wait(me.delay)
                st=me.status(j) if callable(me.status) else me.status
                try: h.send_response(st); h.send_header('Content-Length','0'); h.end_headers()
                except OSError: pass
            def log_message(h,*a): pass
        s.srv=http.server.ThreadingHTTPServer(('127.0.0.1',s.port),H); s.srv.daemon_threads=True
        threading.Thread(target=s.srv.serve_forever,args=(.05,),daemon=True).start()
    def stop(s): s.stopping.set(); s.srv.shutdown(); s.srv.server_close(); s.stopping=threading.Event()
    @property
    def url(s): return f'http://127.0.0.1:{s.port}/hook'
    def events(s,type=None): return [j for _,_,j in list(s.got) if j and (type is None or j.get('type')==type)]
class R:
    def __init__(s,status,headers,body): s.status=status; s.headers=headers; s.body=body
    @property
    def text(s): return s.body.decode('utf-8','replace')
    @property
    def json(s):
        try: return json.loads(s.body)
        except ValueError: raise Fail(f'no JSON in the answer ({s.status}): {s.text[:200]!r}')
    @property
    def dom(s): return dom(s.text)
    def code(s): e=s.json.get('error') if isinstance(s.json,dict) else None; return (e or {}).get('code')
from desk import *   # noqa: the parts that know toolshed
def main():
    only=sys.argv[2:]; out={n:'did not run' for n,_,_ in CHECKS if not only or any(o in n for o in only)}     # stays when the checks are cut off
    def alarm(*_): raise Fail('time limit of the check')
    signal.signal(signal.SIGALRM,alarm)
    for n,f,t in CHECKS:
        if only and not any(o in n for o in only): continue
        d=Desk(); t0=time.time()
        try: signal.alarm(t); f(d); out[n]='pass'
        except Fail as e: out[n]=str(e)[:600] or 'failed'
        except Exception as e: out[n]=(f'{type(e).__name__}: {e} @ '+' < '.join(f'{x.name}:{x.lineno}' for x in traceback.extract_tb(e.__traceback__)[::-1][:3]))[:600]
        finally:
            signal.alarm(0)
            try: d.close()
            except Exception as e: print('close',e)
        print(f'{"ok  " if out[n]=="pass" else "FAIL"} {time.time()-t0:5.1f}s {n}'+('' if out[n]=='pass' else ' -- '+out[n]),flush=True)
        json.dump(out,open(sys.argv[1],'w'),indent=1,ensure_ascii=False)
    print(sum(v=='pass' for v in out.values()),'of',len(out))
