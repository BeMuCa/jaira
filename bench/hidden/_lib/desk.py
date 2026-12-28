"""The parts of the hidden checks that know toolshed. A check file starts with `from bench import *` and gets all of this and of bench.py.

    @check("a lent item is not available")
    def _(d):                                   # d is a fresh Desk: own data directory, own clock file, no server yet
        d.config(open_days=['mon','tue'])       # optional, before the first command
        i=d.item('Drill',copies=1,fee=350,deposit=6000); m=d.member('Ada'); d.start(); l=d.lend(i,m)
        eq(d.api('GET',f'/items/{i}').json['available'],0,'available'); eq(d.web().page(f'/items/{i}').one('dd',cls='available').text(),'0 of 1')
    main()

DESK  Defaults: open every day, zone Europe/Berlin, page_size 25, a token per role (TOKENS), clock standing at Mon 2026-03-02 10:00 Berlin.
  d.dir, d.cfg                        data directory, config as a dict
  d.config(key=value,...)             changes config.json (value None removes the key); a running server reads it at the next start
  d.receiver(status=200,delay=0,hang=False)   a bench.Receiver that is stopped with the desk. Change r.status / r.delay / r.hang at any time;
                                      r.stop() = connection refused, r.start() = back on the same port. r.events(type) = bodies, r.got = (real time, headers, body)
  d.hook(name,r,events=['*'],secret='hook-secret')   adds a webhook to config.json, r is a Receiver or an address
CLOCK d.at('2026-03-10') = 10:00 at the library, d.at('2026-03-10 23:30') = local time, d.at('2026-03-10T09:00:00Z') as it is; d.later(days=1,seconds=5); d.now (datetime)
CLI   d.cli('item','list',...) -> .code .out .err (never raises); d.run(...) wants exit 0 (or code=4) and returns stdout; d.json('loan','list') adds --json and parses
      stdin='text' and timeout=30 work for all three
SEED  through the CLI, or through the API while the server runs. They return the ID.
  d.item(name,copies=1,fee=100,deposit=0,category='',tags=[],notes='')   amounts in cents
  d.member(name,tier='basic',email='',phone='')   d.lend(item,member)   d.renew(loan) -> due day   d.give_back(loan) -> fee in cents
  d.many_items(rows) / d.many_members(rows)       list of dicts with CSV columns, one import; CLI only (server not running)
SERVER d.start() waits for the address line; d.stop() SIGTERM -> exit code; d.kill() SIGKILL; d.restart(hard=False); d.compact() (stops and starts a running server)
  d.proc (Popen), d.port, d.log() = standard error of all servers so far, d.start(wait=False) for a start that is expected to fail (then d.proc.wait())
API   d.api('POST','/loans',{'item_id':i,'member_id':m},role='desk',want=201) -> R: .status .headers (lower case keys) .text .json .dom .code() = error code
      '/items' means /api/v1/items; paths with /api or /healthz are taken as they are. role=None sends no token, token='...' another one, headers={...}, body may be bytes
WEB   w=d.web() a logged-in browser (role='desk'); after a restart make a new one
  w.get(path) -> R, follows redirects (R.url = where it ended), follow=False does not; w.page(path,want=200) -> the page as a Node
  w.post(path,{'item_id':i}) adds the csrf field; w.submit(form_node,{'q':'x','box':None}) fills in and sends a form as a browser does (None leaves a field out)
  w.click(link_node)        w.rows(path,'items') = table(w.page(path),'items')
  table(page,id) -> [{'data-id':..., '<cell class>': text,...}], [] when there is no such table; links(page) -> [(text,href)]; params(href) -> {name:[values]}
  options(page,name) -> [(value,text)] of a select; chosen(page,name) -> its value; pager(page) -> (number,pages,total)
FILES d.journal(type=None) -> events of journal.jsonl (complete lines); d.path('outbox.json')
OTHER cents('12.50') -> 1250; signature(secret,body), compare with headers['x-toolshed-signature'] and headers[':body'] of r.got; free(d) = the data directory is not locked
"""
import datetime,hashlib,hmac,csv,io,fcntl,zoneinfo
from bench import *
TOKENS={'read':'read-token-1','desk':'desk-token-1','admin':'admin-token-1'}
WEEK=['mon','tue','wed','thu','fri','sat','sun']
def cents(t):
    m=re.fullmatch(r'\s*(-?)(\d+)\.(\d\d)\s*',t)
    if not m: raise Fail(f'not an amount: {t!r}')
    return (-1 if m[1] else 1)*(int(m[2])*100+int(m[3]))
def signature(secret,body): return 'sha256='+hmac.new(secret.encode(),body,hashlib.sha256).hexdigest()
def free(d):
    try: f=open(d.path('LOCK'),'a')
    except OSError: return True
    with f:
        try: fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB); return True
        except OSError: return False
# --- reading pages
def table(page,id):
    out=[]
    for t in page.all('table',id=id):
        for tr in t.all('tr'):
            if 'data-id' in tr.attrs: out.append({'data-id':tr['data-id'],**{c:td.text() for td in tr.all('td') for c in td.classes}})
    return out
def links(page): return [(a.text(),a['href']) for a in page.all('a') if 'href' in a.attrs]
def params(href): return urllib.parse.parse_qs(urllib.parse.urlsplit(href).query,keep_blank_values=True)
def options(page,name): return [(o.get('value',o.text()),o.text()) for o in page.one('select',name=name).all('option')]
def _chosen(sel):
    os_=sel.all('option'); on=[o for o in os_ if 'selected' in o.attrs] or os_[:1]
    return on[-1].get('value',on[-1].text()) if on else None
def chosen(page,name): return _chosen(page.one('select',name=name))
def pager(page):
    n=page.one('nav',cls='pager'); p=re.search(r'(\d+) of (\d+)',n.one('span',cls='page').text()); t=re.search(r'\d+',n.one('span',cls='total').text())
    return int(p[1]),int(p[2]),int(t[0])
class Out:
    def __init__(s,p): s.code=p.returncode; s.out=p.stdout; s.err=p.stderr
class Desk:
    def __init__(s):
        s.top=tempfile.mkdtemp(prefix='shed'); s.dir=s.top+'/data'; os.mkdir(s.dir); s.clock=s.top+'/clock'; s.proc=None; s.port=None; s._close=[]
        s.cfg={'name':'Test Library','listen':'127.0.0.1:0','open_days':WEEK,'tokens':[{'name':r,'token':t,'role':r} for r,t in TOKENS.items()]}
        s.config(); s.at('2026-03-02')
    def path(s,name): return f'{s.dir}/{name}'
    def config(s,**kw):
        s.cfg={k:v for k,v in {**s.cfg,**kw}.items() if v is not None}
        with open(s.path('config.json'),'w') as f: json.dump(s.cfg,f,ensure_ascii=False,indent=1)
    def receiver(s,**kw): r=Receiver(**kw); s._close.append(r); return r
    def hook(s,name,r,events=('*',),secret='hook-secret'):
        s.config(hooks=s.cfg.get('hooks',[])+[{'name':name,'url':getattr(r,'url',r),'secret':secret,'events':list(events)}])
    # clock
    def at(s,t):
        if isinstance(t,str):
            if re.fullmatch(r'\d{4}-\d\d-\d\d',t): t+=' 10:00'
            t=datetime.datetime.fromisoformat(t.replace('Z','+00:00'))
        if t.tzinfo is None: t=t.replace(tzinfo=zoneinfo.ZoneInfo(s.cfg.get('timezone','Europe/Berlin')))
        s.now=t.astimezone(datetime.timezone.utc)
        with open(s.clock+'.new','w') as f: f.write(s.now.strftime('%Y-%m-%dT%H:%M:%SZ\n'))
        os.replace(s.clock+'.new',s.clock)
    def later(s,**kw): s.at(s.now+datetime.timedelta(**kw))
    # command line
    def args(s,*a): return [BIN,'--data',s.dir,'--clock-file',s.clock,*map(str,a)]
    def cli(s,*a,stdin=None,timeout=30):
        try: return Out(subprocess.run(s.args(*a),input=stdin if stdin is not None else '',capture_output=True,text=True,timeout=timeout,env={'PATH':os.environ['PATH'],'TZ':'UTC'}))
        except subprocess.TimeoutExpired: raise Fail(f'{" ".join(map(str,a))} did not end within {timeout} s')
    def run(s,*a,code=0,**kw):
        r=s.cli(*a,**kw)
        if r.code!=code: raise Fail(f'{" ".join(map(str,a))}: exit code {r.code}, want {code}: {(r.err or r.out).strip()[:300]}')
        return r.out
    def json(s,*a,**kw):
        o=s.run(*a,'--json',**kw)
        try: return json.loads(o)
        except ValueError: raise Fail(f'{" ".join(map(str,a))} --json printed no JSON: {o[:200]!r}')
    # seeding
    def _id(s,out,kind):
        m=re.search(rf'\b{kind}-\d+',out)
        if not m: raise Fail(f'no {kind}- ID in {out!r}')
        return m[0]
    def item(s,name,copies=1,fee=100,deposit=0,category='',tags=(),notes=''):
        if s.proc: return s.api('POST','/items',dict(name=name,copies=copies,daily_fee_cents=fee,deposit_cents=deposit,category=category,tags=list(tags),notes=notes),role='admin',want=201).json['id']
        a=['item','add',f'--copies={copies}',f'--fee={fee//100}.{fee%100:02}',f'--deposit={deposit//100}.{deposit%100:02}']
        for k,v in(('category',category),('tags',','.join(tags)),('notes',notes)):
            if v: a.append(f'--{k}={v}')
        return s._id(s.run(*a,'--',name),'I')
    def member(s,name,tier='basic',email='',phone=''):
        if s.proc: return s.api('POST','/members',dict(name=name,tier=tier,email=email,phone=phone),want=201).json['id']
        return s._id(s.run('member','add',f'--tier={tier}',f'--email={email}',f'--phone={phone}','--',name),'M')
    def _many(s,kind,rows):
        f=io.StringIO(); w=csv.DictWriter(f,list(dict.fromkeys(k for r in rows for k in r)),restval=''); w.writeheader(); w.writerows(rows)
        s.run('import',kind,'-',stdin=f.getvalue(),timeout=60)
    def many_items(s,rows): s._many('items',rows)
    def many_members(s,rows): s._many('members',rows)
    def lend(s,item,member):
        if s.proc: return s.api('POST','/loans',dict(item_id=item,member_id=member),want=201).json['id']
        return s._id(s.run('lend',item,member),'L')
    def renew(s,loan):
        if s.proc: return s.api('POST',f'/loans/{loan}/renew',want=200).json['due_on']
        return re.search(r'due on (\S+)',s.run('renew',loan))[1]
    def give_back(s,loan):
        if s.proc: return s.api('POST',f'/loans/{loan}/return',want=200).json['fee_cents']
        return cents(re.search(r'fee (\S+)',s.run('return',loan))[1])
    # server
    def start(s,wait=True):
        s.stop(); s.errfile=open(s.top+'/serve.log','ab')
        s.proc=subprocess.Popen(s.args('serve'),stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=s.errfile,env={'PATH':os.environ['PATH'],'TZ':'UTC'}); s.errfile.close()
        if not wait: return s.proc
        got=[]; t=threading.Thread(target=lambda p=s.proc: got.append(p.stdout.readline().decode()),daemon=True); t.start(); t.join(20)
        m=re.match(r'listening on http://\S+:(\d+)\s*$',got[0]) if got else None
        if not m: raise Fail(f'serve did not print its address: {got} {s.log()[-300:]!r}')
        s.port=int(m[1]); threading.Thread(target=s.proc.stdout.read,daemon=True).start(); return s
    def _end(s,sig,t):
        p,s.proc=s.proc,None
        if not p: return None
        if p.poll() is None: p.send_signal(sig)
        try: return p.wait(t)
        except subprocess.TimeoutExpired: p.kill(); p.wait(); raise Fail(f'the server did not end within {t} s after signal {int(sig)}')
    def stop(s,timeout=30): return s._end(signal.SIGTERM,timeout)
    def kill(s): return s._end(signal.SIGKILL,10)
    def restart(s,hard=False): s.kill() if hard else s.stop(); return s.start()
    def compact(s):
        on=bool(s.proc); s.stop(); s.run('compact')
        if on: s.start()
    def log(s):
        try: return open(s.top+'/serve.log',errors='replace').read()
        except OSError: return ''
    def http(s,method,path,body=None,headers=None,timeout=30):
        c=http.client.HTTPConnection('127.0.0.1',s.port,timeout=timeout)
        try: c.request(method,path,body=body,headers=headers or {}); r=c.getresponse(); return R(r.status,_headers(r),r.read())
        except TimeoutError: raise Fail(f'{method} {path}: no answer within {timeout} s')
        except (OSError,http.client.HTTPException) as e: raise Fail(f'{method} {path}: {type(e).__name__} {e}')
        finally: c.close()
    def api(s,method,path,body=None,role='desk',token=None,headers=None,want=None,timeout=30):
        h={}; token=token or TOKENS.get(role)
        if token: h['Authorization']='Bearer '+token
        if body is not None and not isinstance(body,bytes): body=json.dumps(body,ensure_ascii=False).encode()
        if body is not None: h['Content-Type']='application/json'
        if not path.startswith(('/api','/healthz')): path='/api/v1'+path
        r=s.http(method,path,body,{**h,**(headers or {})},timeout)
        if want is not None and r.status!=want: raise Fail(f'{method} {path}: status {r.status}, want {want}: {r.text[:300]}')
        return r
    def web(s,role='desk'): return Browser(s,role)
    def journal(s,type=None):
        try: raw=open(s.path('journal.jsonl'),'rb').read()
        except OSError: return []
        ev=[json.loads(l) for l in raw.split(b'\n')[:-1] if l.strip()]
        return [e for e in ev if type is None or e['type']==type]
    def close(s):
        try: s.kill()
        finally:
            for r in s._close:
                try: r.stop()
                except Exception: pass
            shutil.rmtree(s.top,ignore_errors=True)
def _headers(r):
    h={}
    for k,v in r.getheaders(): k=k.lower(); h[k]=h[k]+'\n'+v if k in h else v
    return h
class Browser:
    def __init__(s,d,role):
        s.d=d; s.cookie={}; s.csrf=None
        if role: r=s.send('POST','/login',{'token':TOKENS[role]},follow=False); eq(r.status,303,'login')
    def send(s,method,path,fields=None,follow=True):
        h={'Cookie':'; '.join(f'{k}={v}' for k,v in s.cookie.items())} if s.cookie else {}; b=None
        if method=='POST': b=urllib.parse.urlencode([(k,v) for k,v in (fields.items() if isinstance(fields,dict) else fields or []) if v is not None]); h['Content-Type']='application/x-www-form-urlencoded'
        r=s.d.http(method,path,b,h); r.url=path
        for c in r.headers.get('set-cookie','').split('\n'):
            m=re.match(r'([^=;]+)=([^;]*)',c)
            if m: s.cookie[m[1]]=m[2]
        return s.send('GET',urllib.parse.urljoin(path,r.headers['location'])) if follow and r.status in(302,303) else r
    def get(s,path,follow=True): return s.send('GET',path,follow=follow)
    def page(s,path,want=200):
        r=s.get(path)
        if r.status!=want: raise Fail(f'GET {path}: status {r.status}, want {want}: {r.dom.text()[:200]}')
        return r.dom
    def rows(s,path,id): return table(s.page(path),id)
    def post(s,path,fields=None,follow=True):
        if not s.csrf: s.csrf=s.page('/loans').one('input',name='csrf')['value']
        return s.send('POST',path,{'csrf':s.csrf,**(fields or {})},follow)
    def submit(s,form,fields=None,at='/items'):
        f=[]
        for n in form.walk():
            k=n.get('name')
            if not k or 'disabled' in n.attrs or n.tag not in('input','select','textarea') or n.get('type') in('submit','button','reset','image','file'): continue
            if n.get('type') in('checkbox','radio'):
                if 'checked' in n.attrs: f.append((k,n.get('value','on')))
            elif n.tag=='select':
                v=_chosen(n)
                if v is not None: f.append((k,v))
            else: f.append((k,n.text() if n.tag=='textarea' else n.get('value','')))
        names=[k for k,_ in f]; fields=fields or {}
        f=[(k,fields.get(k,v)) for k,v in f]+[(k,v) for k,v in fields.items() if k not in names]; f=[(k,v) for k,v in f if v is not None]
        to=urllib.parse.urljoin(at,form.get('action') or at)
        if form.get('method','get').lower()=='get': return s.get(urllib.parse.urlsplit(to).path+'?'+urllib.parse.urlencode(f))
        return s.send('POST',to,f)
    def click(s,a,at='/items'): return s.get(urllib.parse.urljoin(at,a['href']))
