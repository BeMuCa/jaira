"""SD: six tasks in one repository. T1 to T6 test one task each together with the house rules in docs/, `all` tests where the tasks meet.
T1 to T6 never need another task to be done. Real-time limits are generous: they only separate "at once" from "waits for something that takes 30 s".
Where the text leaves something open, both ways pass; such places have a comment at the check."""
from bench import *
import random,types,datetime as dt

# --- helpers for all areas
def day(s): return dt.date.fromisoformat(s)
def content(p):
    """a program that puts whole new files in place has temporary ones that are gone again at any moment: None"""
    try: return open(p,'rb').read()
    except FileNotFoundError: return None
def files(d): return {n:b for n in os.listdir(d.dir) if n not in('config.json','LOCK') and not os.path.isdir(d.path(n)) for b in[content(d.path(n))] if b is not None}
def put_back(d,old):
    """makes the data directory (without config.json) what files(d) returned"""
    for n in os.listdir(d.dir):
        if n!='config.json' and n not in old and os.path.isfile(d.path(n)): os.remove(d.path(n))
    for n,b in old.items(): open(d.path(n),'wb').write(b)
def traces(d,*words):
    """which of these texts is in which file of the data directory, config.json excepted"""
    out=[]
    for top,_,names in os.walk(d.dir):
        for n in names:
            if n=='config.json': continue
            b=content(os.path.join(top,n)) or b''; out+=[(w,n) for w in words if w.encode() in b or json.dumps(w)[1:-1].encode() in b]
    return out
def not_tested():
    """says in the output that the check which is running had nothing to do"""
    f=sys._getframe(); codes=[]
    while f: codes.append(f.f_code); f=f.f_back
    [print(f'not tested: {n}',flush=True) for n,g,_ in CHECKS if g.__code__ in codes]
def damage(d,old,new,keep):
    """puts another ID into everything that is kept besides the journal and the parts `keep` of the snapshot; returns how often"""
    n=0
    for f in os.listdir(d.dir):
        if f in('config.json','LOCK','journal.jsonl','outbox.json') or not os.path.isfile(d.path(f)): continue
        t=open(d.path(f),encoding='utf-8',errors='surrogateescape').read()
        if f=='snapshot.json':
            s=json.loads(t)
            for k in s:
                if k in keep: continue
                v=json.dumps(s[k],ensure_ascii=False); n+=v.count(old); s[k]=json.loads(v.replace(old,new))
            t=json.dumps(s,ensure_ascii=False,separators=(',',':'))+'\n'
        else: n+=t.count(old); t=t.replace(old,new)
        open(d.path(f),'w',encoding='utf-8',errors='surrogateescape').write(t)
    if not n: not_tested()
    return n
def browser(d,lang):
    """a logged-in browser that asks for this language"""
    return Browser(types.SimpleNamespace(http=lambda m,p,b=None,h=None,*a,**k:d.http(m,p,b,{**(h or {}),'Accept-Language':lang},*a,**k)),'desk')
def translated(en,de,what):
    ok(en.strip() and de.strip(),f'{what}: no text'); ok(en!=de or not re.search('[A-Za-z]{3}',en),f'{what}: {en!r} in both languages')
    for t in(en,de): ok(not re.search(r'\b[a-z]+\.[a-z_]+\b',t),f'{what}: {t!r} looks like the key of a text')
def seq(d): return d.api('GET','/healthz').json['seq']
def log(d,kind,id): return d.api('GET',f'/{kind}/{id}/log?limit=200',role='read',want=200).json['data']
def catalogue(d): return {e['type']:e['data'] for e in json.loads(d.run('hooks','events','--json'))}
def old_library(d,version):
    """puts examples/old/<version> into the data directory, with the tokens of this file"""
    src=f'{CODE}/examples/old/{version}'; cfg=json.load(open(src+'/config.json'))
    for n in os.listdir(src): shutil.copy(f'{src}/{n}',d.path(n))
    d.cfg={**cfg,'listen':'127.0.0.1:0','tokens':d.cfg['tokens']}; d.config()

# --- T1: filter the web item list. The clock stands still in every check, so nothing gets fresh by waiting.
def q(**kw): return '/items?'+urllib.parse.urlencode(kw)
def names(page): return [r['name'] for r in table(page,'items')]
def form(page,field='category'):
    for f in page.all('form'):
        if [n for n in f.walk() if n.tag in('select','input') and n.get('name')==field]: return f
    raise Fail(f'no form with the field "{field}" on the page')
def choose(w,page,form_=None,**fields): r=w.submit(form_ or form(page),fields); eq(r.status,200,f'filter with {fields}'); return r.dom
def box(page): return page.one('input',name='available',type='checkbox')
def checked(page): return 'checked' in box(page).attrs
def spec(*l): return [dict(name=n,category=c,copies=k) for n,c,k in l]
def view(p): return chosen(p,'category'),checked(p),p.one('input',name='q').get('value','')

# from: "a select named `category` (empty value: all; otherwise every category that has at least one item that is not retired)" (task.md)
@check('T1 the select has every category with an active item, once, on every page of the list')
def _(d):
    d.config(page_size=2); d.many_items(spec(('Saw','Wood',1),('Rake','Garden',1),('Plane','Wood',1),('Drill','Metal',1),('Rope','',1),('Old stamp','Attic',1),('Old saw','Wood',1),('Vase','Möbel',1))); d.run('item','retire','I-0006'); d.run('item','retire','I-0007'); d.start(); w=d.web()
    for path in('/items',q(category='Wood',available=1),q(q='drill'),q(page=3)): eq(sorted(v for v,_ in options(w.page(path),'category')),['','Garden','Metal','Möbel','Wood'],f'categories on {path}')

# from: "every category that has at least one item that is not retired", "What happened at the desk or through the API a moment ago is taken into account" (task.md)
@check('T1 a category that came up a moment ago is in the select and in the list')
def _(d):
    d.start(); w=d.web(); eq([v for v,_ in options(w.page('/items'),'category')],[''],'without items'); d.item('Saw',category='Wood'); p=w.page('/items'); eq(sorted(v for v,_ in options(p,'category')),['','Wood'],'after the first item'); eq(names(w.page(q(category='Wood',available=1))),['Saw'],'list')
    d.item('Rake',category='Garden'); d.item('Plane',category='Wood'); p=w.page('/items'); eq(sorted(v for v,_ in options(p,'category')),['','Garden','Wood'],'after the second category'); eq(names(w.page(q(category='Wood',available=1))),['Plane','Saw'],'list after another item'); eq(names(choose(w,p,category='Garden')),['Rake'],'the new category')

# from: "a checkbox named `available` (value `1`: only items that could be lent out at this moment)", "Results ... follow the filter" (task.md)
@check('T1 category, available and search work together')
def _(d):
    d.many_items(spec(('Drill 1','Power',1),('Drill 2','Power',2),('Drill 3','Hand',1),('Saw 1','Power',1),('Drill 4','Power',3),('Drill 5','Power tools',1))); a,b=d.member('Ada'),d.member('Bela'); d.lend('I-0001',a); d.lend('I-0002',a); d.lend('I-0003',b); d.run('item','retire','I-0005'); d.start(); w=d.web()
    eq(names(w.page(q(q='drill',category='Power'))),['Drill 1','Drill 2'],'q and category'); eq(names(w.page(q(q='drill',available=1))),['Drill 2','Drill 5'],'q and available'); eq(names(w.page(q(category='Power',available=1))),['Drill 2','Saw 1'],'category and available')
    p=w.page('/items?q=drill'); eq((view(p),box(p).get('value')),(('',False,'drill'),'1'),'before'); p=choose(w,p,category='Power',available='1'); eq((names(p),view(p)),(['Drill 2'],('Power',True,'drill')),'all three with the form'); p=choose(w,p,available=None); eq((names(p),view(p)),(['Drill 1','Drill 2'],('Power',False,'drill')),'box cleared')

# from: "Results, number of results, pager and sort links follow the filter" (task.md)
@check('T1 number of results and pager follow the filter')
def _(d):
    d.config(page_size=3); d.many_items(spec(*[(f'Drill {n}','Power' if n<8 else 'Hand',1) for n in range(1,21)])); a=d.member('Ada'); d.lend('I-0001',a); d.lend('I-0010',a); d.start(); w=d.web()
    eq(pager(w.page('/items')),(1,7,20),'no filter'); eq(pager(w.page(q(category='Power'))),(1,3,7),'category'); eq(pager(w.page(q(available=1))),(1,6,18),'available'); p=w.page(q(category='Power',available=1,page=2)); eq((pager(p),names(p)),((2,2,6),['Drill 5','Drill 6','Drill 7']),'both, last page'); seen=[]; r=w.get(q(category='Power'))
    while True:
        seen+=names(r.dom); n=r.dom.one('nav',cls='pager').all('a',cls='next')
        if not n or len(seen)>20: break
        r=w.click(n[0])
    eq(seen,[f'Drill {n}' for n in range(1,8)],'paging through the category')

# from: "keep that view while searching, sorting and paging", "pager and sort links follow the filter" (task.md)
@check('T1 sort links, pager links and a new search keep the whole view')
def _(d):
    d.config(page_size=2); d.many_items([dict(name=f'Drill & bit {n}',category='Power tools',copies=1,daily_fee=f'{9-n}.00') for n in range(1,8)]+[dict(name='Drill & bit 8',category='Garden',copies=1)]); d.start(); w=d.web(); p=w.page(q(q='drill & bit',category='Power tools',available=1,page=2,sort='-name'))
    ls=[(t,h) for x in(p.one('table',id='items'),p.one('nav',cls='pager')) for t,h in links(x) if {'sort','page'}&set(params(h))]; ok(len(ls)>=6,f'4 sort links and 2 pager links expected, got {ls}')
    for t,h in ls: x=params(h); eq([x.get(k) for k in('q','category','available')],[['drill & bit'],['Power tools'],['1']],f'link {t!r}')
    p=choose(w,p,form(p,'q'),q='bit'); eq((view(p),pager(p)[2],names(p)),(('Power tools',True,'bit'),7,['Drill & bit 7','Drill & bit 6']),'after another search: filter and order'); p=w.page(q(sort='fee',q='bit')); p=choose(w,p,category='Power tools'); eq(names(p),['Drill & bit 7','Drill & bit 6'],'the order after choosing a category')

# from: "Results, number of results, pager and sort links follow the filter, whatever characters a category contains" (task.md)
@check('T1 categories with special characters work in select, pager and sort links')
def _(d):
    cs=['Bohren & Sägen','C+ Klasse','Rohr 1/2" + 3/4"','50 % Rabatt',"Müller's <Kiste>",'Größe=XL; #1?']
    d.config(page_size=1); d.many_items([dict(name=f'{n}-{c}',category=x,copies=1) for n,x in enumerate(cs) for c in 'ab']); d.start(); w=d.web(); p=w.page('/items'); eq(sorted(v for v,_ in options(p,'category')),sorted(['']+cs),'values')
    for n,c in enumerate(cs):
        x=choose(w,p,category=c); eq((chosen(x,'category'),names(x),pager(x)),(c,[f'{n}-a'],(1,2,2)),'chosen in the select'); r=w.click(x.one('nav',cls='pager').one('a',cls='next')); eq((chosen(r.dom,'category'),names(r.dom)),(c,[f'{n}-b']),'next page')
        s=[a for a in r.dom.one('table',id='items').all('a') if a.text().startswith('Name')][0]; r=w.click(s); eq((chosen(r.dom,'category'),pager(r.dom)[2]),(c,2),'sorted')

# from: "every category", "Results ... follow the filter, whatever characters a category contains" (task.md)
@check('T1 categories that differ only in an accent or a special letter are kept apart')
def _(d):
    d.many_items(spec(('Kettlebell','Masse',1),('Tape measure','Maße',1),('Sandbag','Masse',1),('Chair','Möbel',1),('Crane','Mobel',1))); d.start(); w=d.web(); p=w.page('/items'); eq(sorted(v for v,_ in options(p,'category')),sorted(['','Masse','Maße','Möbel','Mobel']),'select')
    for c,n in(('Masse',['Kettlebell','Sandbag']),('Maße',['Tape measure']),('Möbel',['Chair']),('Mobel',['Crane'])): x=choose(w,p,category=c); eq((names(x),pager(x)[2],chosen(x,'category')),(n,len(n),c),c)

# from: "What happened at the desk or through the API a moment ago is taken into account" (task.md)
@check('T1 lending and returning through the API shows up on the next page load')
def _(d):
    d.many_items(spec(('Drill','Power',1),('Saw','Power',2))); m=d.member('Ada'); d.start(); w=d.web(); see=lambda **k:[(r['name'],r['available']) for r in w.rows(q(**k),'items')]
    views=[dict(available=1),dict(category='Power',available=1),dict(category='Power'),dict(q='drill',category='Power',available=1)]; [see(**v) for v in views]
    l=d.lend('I-0001',m); eq([see(**v) for v in views],[[('Saw','2 of 2')]]*2+[[('Drill','0 of 1'),('Saw','2 of 2')],[]],'after lending'); d.give_back(l); eq([see(**v) for v in views],[[('Drill','1 of 1'),('Saw','2 of 2')]]*3+[[('Drill','1 of 1')]],'after the return')

# from: "What happened at the desk ... a moment ago is taken into account" (task.md)
@check('T1 no page loaded after a change on the web shows the old state while others are browsing')
def _(d):
    d.many_items([dict(name=f'Drill {n:03}',category='Power',copies=1) for n in range(80)]); m=d.member('Ada'); d.config(page_size=1); d.start(); v=q(category='Power',available=1); end=threading.Event(); bad=[]
    def browse(w):
        while not end.is_set():
            if (r:=w.get(v)).status!=200: bad.append(r.status); return
    ts=[threading.Thread(target=browse,args=(d.web(),),daemon=True) for _ in range(3)]; w,desk=d.web(),d.web('admin'); eq(pager(w.page(v))[2],80,'at first'); [t.start() for t in ts]
    try:
        for n in range(25):
            eq(desk.post('/loans/lend',{'item_id':f'I-{n+1:04}','member_id':m},follow=False).status,303,'lend'); eq(pager(w.page(v))[2],79,'number of available items right after lending'); eq(desk.post('/loans/return',{'loan_id':f'L-{n+1:05}'},follow=False).status,303,'return'); eq(pager(w.page(v))[2],80,'number of available items right after the return')
    finally: end.set(); [t.join(20) for t in ts]
    eq(bad,[],'pages of the others')

def clears(page): return [a for a in page.one('main').all('a') if 'href' in a.attrs and urllib.parse.urlsplit(urllib.parse.urljoin('/items',a['href'])).path=='/items' and not any(x for k in('q','category','available') for x in params(a['href']).get(k,[]))]
# from: "No match ... shows a sentence saying so (element with class `empty`) and a link that clears all filters" (task.md)
@check('T1 no match shows a sentence and a link that clears all filters')
def _(d):
    d.many_items(spec(('Drill','Power',1),('Saw','Wood',1))); d.lend('I-0001',d.member('Ada')); d.start(); w=d.web()
    for v in(dict(category='Power',available=1),dict(q='saw',category='Power'),dict(q='zebra')):
        p=w.page(q(**v)); eq(names(p),[],'rows'); ok(p.one(cls='empty').text(),'the sentence is empty'); c=clears(p); ok(c,f'no link that clears the filters {v}'); r=w.click(c[0]); eq((r.status,names(r.dom),view(r.dom)),(200,['Drill','Saw'],('',False,'')),'after a click on it')

# from: "No match, also for an unknown category, shows a sentence saying so" (task.md)
@check('T1 an unknown category is no match')
def _(d):
    d.many_items(spec(('Drill','Power',1),('Old','Attic',1))); d.run('item','retire','I-0002'); d.start(); w=d.web()
    for c in('Nothing','Attic','Pow','Power tools','%&"<x>'): p=w.page(q(category=c)); eq((names(p),pager(p)[2]),([],0),f'rows for {c!r}'); ok(p.one(cls='empty').text(),'sentence'); ok(clears(p),'no link that clears the filter'); has([v for v,_ in options(p,'category')],'Power','the select')

# from: "The desk pins filtered views as bookmarks on the shared tablet" (task.md), "Without one, a GET is redirected (303) to `/login?next=<path>`" (docs/api.md)
@check('T1 a bookmarked view opens after the login')
def _(d):
    d.config(page_size=1); c='Bohren & Sägen +'; d.many_items(spec(('Drill 1',c,1),('Drill 2',c,1),('Drill 3',c,1),('Rake','Garden',1))); d.lend('I-0001',d.member('Ada')); d.start(); v=q(category=c,available=1,sort='-name',page=2)
    w=Browser(d,None); r=w.get(v); ok(r.url.startswith('/login'),'no login page'); r=w.submit(r.dom.one('form',id='login'),{'token':TOKENS['desk']},at=r.url); p=r.dom; eq((r.status,names(p),pager(p),view(p)),(200,['Drill 2'],(2,2,2),(c,True,'')),'the view')

def label(page,field):
    """what a person reads at a field: its label without the entries of a select"""
    n=[x for x in page.walk() if x.get('name')==field and x.get('type')!='hidden'][0]; l=n
    while l and l.tag!='label': l=l.parent
    if not l: l=page.one('label',**{'for':n.get('id')})
    text=lambda x:' '.join(k if isinstance(k,str) else text(k) for k in x.kids if isinstance(k,str) or k.tag!='select'); return re.sub(r'\s+',' ',text(l)).strip()
# from: "a select named `category` ... and a checkbox named `available`" (task.md), "No page contains a text of its own. Texts are in the catalogues ... every key is in all of them" (docs/conventions.md)
@check('T1 the filter is in German for a German browser, with the same values and links')
def _(d):
    d.config(page_size=1); d.many_items(spec(('Drill','Power',1),('Saw','Power',1))); d.start(); a,b=browser(d,'en'),browser(d,'de-DE,de;q=0.9,en;q=0.5'); x,y=[w.page(q(category='Power',available=1)) for w in(a,b)]
    for f in('category','available'): translated(label(x,f),label(y,f),f'label of {f}')
    n,m=[dict(options(p,'category')) for p in(x,y)]; eq(sorted(n),sorted(m),'values of the select'); translated(n['']or'-',m['']or'-','the entry for all categories'); eq([h for _,h in links(x.one('main'))],[h for _,h in links(y.one('main'))],'links')

# from: "shows a sentence saying so ... and a link that clears all filters" (task.md), "No page contains a text of its own" (docs/conventions.md)
@check('T1 no match: sentence and link are in German, too')
def _(d):
    d.many_items(spec(('Drill','Power',1),)); d.start(); x,y=[browser(d,l).page(q(category='Garden',available=1)) for l in('en','de')]; e,g=[p.one(cls='empty') for p in(x,y)]; ok(clears(x) and clears(y),'no link that clears the filters'); translated(clears(x)[0].text(),clears(y)[0].text(),'the link'); translated(e.text().replace(clears(x)[0].text(),''),g.text().replace(clears(y)[0].text(),''),'the sentence')

# --- T2: Idempotency-Key
def ask(d,key,item,member,want=201,**kw):
    """one POST /loans with a key (None = without); body='...' sends that text instead"""
    b=kw.pop('body',None); return d.api('POST','/loans',(b.encode() if b else {'item_id':item,'member_id':member}),headers={} if key is None else {'Idempotency-Key':key},want=want,**kw)
def replayed(r): return r.headers.get('idempotent-replay')
def again(d,first,key,item,member,msg,**kw): r=ask(d,key,item,member,want=None,**kw); eq((r.status,r.json,replayed(r)),(first.status,first.json,'true'),msg); return r
def loans(d): return d.api('GET','/loans',want=200).json['total']
def forgotten_repeat(d,first,key,i,m,msg,name='Brandt'):
    """the repeat after the member was forgotten: the first answer without the name, or, when it is not remembered any more, the refusal; never another loan"""
    n=loans(d); r=ask(d,key,i,m,want=None); ok((r.status,r.json.get('id'),replayed(r))==(201,first.json['id'],'true') or (r.status,r.code())==(409,'member_forgotten'),f'{msg}: {r.status} {r.text[:300]}'); eq((name in r.text,loans(d)),(False,n),f'{msg}: name, number of loans'); return r
def seed(d,copies=9,tier='staff',**kw): return d.item('Drill',copies=copies),d.member('Ada Brandt',tier=tier,**kw)

# from: "gets the status and body of the first answer and the header `Idempotent-Replay: true`" (task.md)
@check('T2 the first answer comes back word for word although loan, item and price have changed')
def _(d):
    i,m=seed(d,copies=1,tier='basic'); d.start(); a=ask(d,'k',i,m); eq(replayed(a),None,'header of the first answer'); l=a.json['id']; d.renew(l); again(d,a,'k',i,m,'after the renewal'); d.later(hours=20); d.give_back(l); again(d,a,'k',i,m,'after the return'); d.stop(); d.run('item','edit',i,'--name','Hammer drill','--fee','9'); d.start(); again(d,a,'k',i,m,'after the item got another name'); eq(loans(d),1,'loans')

# from: "For 24 hours the same key with the same content gets the status and body of the first answer" (task.md), "Nobody can borrow while blocked" (README.md)
@check('T2 a repeat is answered although the desk would refuse the loan by now')
def _(d):
    d.config(max_loans={'basic':1}); i,m=seed(d,copies=1,tier='basic'); d.start(); a=ask(d,'k',i,m); again(d,a,'k',i,m,'no copy left, limit reached'); d.stop(); d.run('member','block',m); d.run('item','retire',i); d.start(); again(d,a,'k',i,m,'member blocked, item retired'); ask(d,'other',i,m,want=409)

# from: "and nothing else happens" (task.md), "Every kind of change has an event of its own, and there is no change without one" (docs/api.md)
@check('T2 a repeat leaves no trace: no loan, no event, no webhook, nothing in the logs')
def _(d):
    i,m=seed(d); r=d.receiver(); d.hook('all',r); d.start(); a=ask(d,'try-1',i,m); wait(lambda:r.events('loan.lent'),msg='no webhook for the loan'); time.sleep(.5); see=lambda:(loans(d),seq(d),len(d.journal('loan.lent')),len(r.got),log(d,'items',i),log(d,'members',m),d.api('GET',f'/items/{i}').json['available']); s=see()
    for _ in range(3): again(d,a,'try-1',i,m,'repeat')
    time.sleep(.5); eq(see(),s,'loans, last event, loans in the journal, webhooks, logs, available copies'); eq([e['by'] for e in s[4] if e['type']=='loan.lent'],['desk'],'the log of the item')

# from: "the same content (the same JSON values, however written)", "The same key with different content is 422 `idempotency_key_reused`" (task.md)
@check('T2 the same values written in another way are the same content, other values are refused')
def _(d):
    i,m=seed(d); j=d.item('Saw'); n=d.member('Bela'); d.start(); a=ask(d,'k',i,m,body=f'{{"item_id":"{i}","member_id":"{m}"}}')
    for b in(f'{{"member_id":"{m}","item_id":"{i}"}}',f'\n{{\n  "item_id" : "{i}",\r\n\t"member_id" : "{m}"\n}}\n',f'{{"member_id":"\\u004d{m[1:]}","item_id":"{i}"}}'): again(d,a,'k',i,m,b,body=b)
    for x,y in((j,m),(i,n),(j,n)): r=ask(d,'k',x,y,want=None); eq((r.status,r.code(),replayed(r)),(422,'idempotency_key_reused',None),f'{x} {y}')
    eq(loans(d),1,'loans'); again(d,a,'k',i,m,'the first content still works')

# from: "(1 to 128 printable ASCII characters, anything else is 400 `invalid_idempotency_key`)" (task.md)
@check('T2 keys of 1 to 128 printable ASCII characters, everything else is an error')
def _(d):
    i,m=seed(d); d.start()
    for k in('','x'*129,'a\tb','schl\xfcssel'): r=ask(d,k,i,m,want=None); eq((r.status,r.code()),(400,'invalid_idempotency_key'),repr(k))
    eq(loans(d),0,'loans after bad keys')
    for n,k in enumerate(('x','y'*128,'two words','!#$%&\'()*+,-./09:;<=>?@AZ[\\]^_`az{|}~"')): a=ask(d,k,i,m); again(d,a,k,i,m,repr(k)); eq(loans(d),n+1,'loans')

# from: "never creates a second loan" (task.md)
@check('T2 requests with one key at the same moment create one loan and all name it')
def _(d):
    i,m=seed(d); d.start()
    for k in('k1','k2','k3'):
        n=loans(d); rs=together([lambda:ask(d,k,i,m,want=None)]*8); bad=[x for x in rs if isinstance(x,Exception)]; ok(not bad,f'{bad[:1]}'); eq((sorted({(x.status,x.json.get('id')) for x in rs}),loans(d)),([(201,f'L-{n+1:05}')],n+1),'answers and loans')

# from: "The same key with different content is 422 `idempotency_key_reused`" (task.md)
@check('T2 one key with different contents at the same moment: one loan, the others are refused')
def _(d):
    i,m=seed(d); js=[i]+[d.item(f'Saw {n}') for n in range(5)]; d.start()
    for k in('k1','k2','k3'):
        n=loans(d); rs=together([lambda j=j:ask(d,k,j,m,want=None) for j in js]); bad=[x for x in rs if isinstance(x,Exception)]; ok(not bad,f'{bad[:1]}'); eq(sorted((x.status,x.code()or'') for x in rs),[(201,'')]+[(422,'idempotency_key_reused')]*5,'answers'); eq(loans(d),n+1,'loans'); d.give_back([x for x in rs if x.status==201][0].json['id'])

# from: "A refused request is not remembered: the same key may succeed later" (task.md)
@check('T2 a refusal is not remembered: the same key may succeed later, with another content as well')
def _(d):
    i,m=seed(d,copies=1); n=d.member('Bela'); j=d.item('Saw'); d.start(); l=d.lend(i,n)
    for _ in range(2): r=ask(d,'k',i,m,want=None); eq((r.status,r.code(),replayed(r)),(409,'no_copy_left',None),'while all copies are lent')
    ask(d,'x','I-0099',m,want=404); ask(d,'x',i,m,body='{"item_id":7}',want=400); b=ask(d,'x',j,m); eq(replayed(b),None,'another content after refusals'); d.give_back(l); a=ask(d,'k',i,m); eq(replayed(a),None,'header after the refusal'); again(d,a,'k',i,m,'repeated'); again(d,b,'x',j,m,'the other one repeated'); eq(loans(d),3,'loans')

# from: "Every token has its own keys" (task.md)
@check('T2 two tokens use the same key independently, also after kill -9')
def _(d):
    d.config(tokens=d.cfg['tokens']+[{'name':f'kiosk {x}','token':f'kiosk-token-{x}','role':'desk'} for x in 'ab']); i,m=seed(d); j=d.item('Saw'); d.start(); A,B={'token':'kiosk-token-a'},{'token':'kiosk-token-b'}
    a=ask(d,'1',i,m,**A); b=ask(d,'1',i,m,**B); eq((replayed(b),b.json['id']==a.json['id'],loans(d)),(None,False,2),'same content'); ask(d,'2',i,m,**A); c=ask(d,'2',j,m,**B); d.restart(hard=True); again(d,a,'1',i,m,'first kiosk',**A); again(d,b,'1',i,m,'second kiosk',**B); again(d,c,'2',j,m,'second kiosk, other content',**B); eq(loans(d),4,'loans')

# from: "sometimes seconds later, sometimes after the nightly restart" (task.md), "`toolshed compact` writes the state to `snapshot.json` and empties the journal" (docs/journal.md)
@check('T2 keys survive kill -9, restart and compact')
def _(d):
    i,m=seed(d); j=d.item('Saw'); d.start(); a=ask(d,'k1',i,m); d.restart(hard=True); again(d,a,'k1',i,m,'after kill -9'); b=ask(d,'k2',j,m); d.restart(); again(d,b,'k2',j,m,'after a restart'); d.compact(); again(d,a,'k1',i,m,'after compact'); d.compact(); d.restart(hard=True); again(d,a,'k1',i,m,'first key after all that'); again(d,b,'k2',j,m,'second key')
    r=ask(d,'k1',j,m,want=None); eq((r.status,r.code(),loans(d)),(422,'idempotency_key_reused',2),'other content after all that'); d.stop(); has(d.run('verify'),'ok','verify')

# from: "never creates a second loan" (task.md), "A change is confirmed to the user after its line has been synced to the disk" (docs/journal.md)
@check('T2 the journal ends right after the loan: the repeat creates no second loan')
def _(d):
    i,m=seed(d); d.start(); old=files(d); ask(d,'k',i,m); d.kill(); new=files(d); ls=new['journal.jsonl'].splitlines(True); n=max(x for x,l in enumerate(ls) if b'"loan.lent"' in l); cuts=[n+1]
    # When everything is in the journal and something was written before the loan, a crash between the two is possible as well.
    if {k:v for k,v in new.items() if k!='journal.jsonl'}=={k:v for k,v in old.items() if k!='journal.jsonl'} and n>old['journal.jsonl'].count(b'\n'): cuts.append(n)
    for c in cuts:
        d.kill(); open(d.path('journal.jsonl'),'wb').write(b''.join(ls[:c])); d.start(); a=ask(d,'k',i,m); eq((a.json['id'],loans(d)),('L-00001',1),f'loan and number of loans, {c} of {len(ls)} lines were written'); again(d,a,'k',i,m,'third try')

# from: "When the answer gets lost it sends the request again", "never creates a second loan" (task.md)
@check('T2 kill -9 in the moment of the loan, again and again: the repeat creates no second loan',timeout=120)
def _(d):
    d.config(max_loans={'staff':99}); i,m=seed(d,copies=99); size=lambda:os.path.getsize(d.path('journal.jsonl'))
    for n in range(12):
        d.start(); have=loans(d); s=size(); pid=d.proc.pid; t=threading.Thread(target=lambda:together([lambda:ask(d,f'k{n}',i,m,want=None)]),daemon=True); t.start(); end=time.time()+15
        while size()<=s and time.time()<end: pass
        time.sleep(n%4*.001); os.kill(pid,signal.SIGKILL); d.kill(); t.join(15); d.start(); a=ask(d,f'k{n}',i,m); eq(loans(d),have+1,f'round {n}: loans after the repeat'); again(d,a,f'k{n}',i,m,'once more'); d.stop()

# from: "For 24 hours the same key ... gets the status and body of the first answer", "After 24 hours a key is forgotten" (task.md)
@check('T2 the 24 hours count from the first answer, whatever restarts and compacts lie in between')
def _(d):
    i,m=seed(d); d.start(); a=ask(d,'k1',i,m); d.later(hours=10); again(d,a,'k1',i,m,'after 10 h'); b=ask(d,'k2',i,m); d.later(hours=6); d.restart(hard=True); d.later(hours=7,minutes=59); d.compact(); again(d,a,'k1',i,m,'after 23:59 h'); again(d,b,'k2',i,m,'second key')
    d.later(minutes=2); x=ask(d,'k1',i,m); eq((replayed(x),x.json['id']==a.json['id']),(None,False),'after 24:01 h'); again(d,b,'k2',i,m,'second key after 14 h'); d.stop(); d.later(hours=11); d.start(); y=ask(d,'k2',i,m); eq((replayed(y),loans(d)),(None,4),'second key after 25 h, the server was off'); again(d,x,'k1',i,m,'the reused key')

# from: "After 24 hours a key is forgotten, also in the data directory, whether or not anybody ever runs `compact`" (task.md)
@check('T2 a forgotten key leaves the data directory without compact')
def _(d):
    i,m=seed(d); d.start(); gone=lambda what,k:wait(lambda:not traces(d,k) or d.later(minutes=30),20,f'{what}: the key is still in {sorted({f for _,f in traces(d,k)})}',every=.3)
    a=ask(d,'first-old-key',i,m); again(d,a,'first-old-key',i,m,'before'); d.later(hours=24,minutes=1); gone('the server was running','first-old-key'); b=ask(d,'second-old-key',i,m); again(d,b,'second-old-key',i,m,'before'); d.kill(); d.later(days=2); d.start(); gone('the server was off meanwhile','second-old-key'); eq(loans(d),2,'loans'); d.stop(); has(d.run('verify'),'ok','verify')

# from: "gets the status and body of the first answer" (task.md), "Erases name, email address and phone number everywhere in the data directory" (README.md), "A file or an event that holds personal data needs its place in these steps" (docs/journal.md)
@check('T2 forgetting a member reaches the remembered answers')
def _(d):
    i,m=seed(d); d.start(); a=ask(d,'k',i,m); has(a.text,'Ada Brandt','the first answer'); again(d,a,'k',i,m,'the repeat before that'); d.give_back(a.json['id']); d.api('POST',f'/members/{m}/forget',role='admin',want=200); eq(traces(d,'Brandt'),[],'files with the name')
    for when in('at once','after a restart'):
        forgotten_repeat(d,a,'k',i,m,f'the repeat {when}'); d.restart(hard=True)

# from: "If the program is stopped in between, the next command that opens the directory finds the event and finishes the remaining steps" (docs/journal.md), "gets the status and body of the first answer" (task.md)
@check('T2 stopped right after the event member.forgotten: the next command removes the name from the remembered answers')
def _(d):
    i,m=seed(d); d.start(); a=ask(d,'k',i,m); again(d,a,'k',i,m,'the repeat before that'); d.give_back(a.json['id']); d.stop(); stopped_forget(d,m); eq(traces(d,'Brandt'),[],'files with the name'); d.start(); forgotten_repeat(d,a,'k',i,m,'the repeat')
def stopped_forget(d,m):
    """the data directory as it is when `member forget` is stopped after its first step; then another command is run"""
    old=files(d); last=d.journal()[-1]['seq']; d.run('member','forget',m); new=[l for l in open(d.path('journal.jsonl'),'rb').read().splitlines(True) if json.loads(l)['seq']>last]; ok(any(b'"member.forgotten"' in l for l in new),'no event member.forgotten'); put_back(d,{**old,'journal.jsonl':old.get('journal.jsonl',b'')+b''.join(new)}); d.run('item','list')

# from: "Every kind of record has its checks there, against each kind it refers to or is counted in" (docs/journal.md), "gets the status and body of the first answer" (task.md)
# a program that writes the answer before the loan has such answers after a crash and drops them when it starts: nothing is wrong then
@check('T2 verify notices a remembered answer that names a loan that does not exist')
def _(d):
    i,m=seed(d); d.start(); a=ask(d,'k',i,m); again(d,a,'k',i,m,'repeat'); d.stop(); d.run('compact'); has(d.run('verify'),'ok','verify before')
    if damage(d,'L-00001','L-00099',('items','members','loans','log')): r=d.cli('verify'); ok(r.code==1 or not any(b'L-00099' in b for b in files(d).values()),f'verify says {(r.out+r.err).strip()[:200]!r} and the answer without a loan is still there')

# --- T3: reservations
KEYS=('id','item_id','member_id','created_at','status','position','hold_until')
def only(r): return {k:r[k] for k in KEYS}
def reserve(d,i,m,want=201,role='desk'): return d.api('POST',f'/items/{i}/reservations',{'member_id':m},role=role,want=want)
def cancel(d,r,want=204,role='desk'): return d.api('DELETE',f'/reservations/{r}',want=want,role=role)
def reserved(d,i,role='read'): return d.api('GET',f'/items/{i}/reservations',role=role,want=200).json['reservations']
def rows(d,i):
    """the open reservations in the order of the answer; only the ready ones at the front, whose order is not fixed, are sorted by ID"""
    l=[only(r) for r in reserved(d,i)]; n=len(list(itertools.takewhile(lambda r:r['status']=='ready',l))); return sorted(l[:n],key=lambda r:r['id'])+l[n:]
def short(d,i): return [(r['member_id'],r['status'],r['position']) for r in rows(d,i)]
def ready(*ms): return [(m,'ready',0) for m in ms]
def waiting(*ms): return [(m,'waiting',n) for n,m in enumerate(ms,1)]
def becomes(d,i,want,msg,t=12):
    end=time.time()+t
    while (x:=short(d,i))!=want and time.time()<end: time.sleep(.05)
    eq(x,want,msg)
def refused(d,i,m,code,msg=''): r=d.api('POST','/loans',{'item_id':i,'member_id':m}); eq((r.status,r.code()),(409,code),msg or f'{m} borrows {i}')
def available(d,i): return d.api('GET',f'/items/{i}').json['available']
def opened(l): return [r for r in l if r['status'] in('waiting','ready')]
def cli_short(d,i): return [(r['member_id'],r['status'],r['position']) for r in opened(d.json('reservation','list','--item',i))]
def queue(d,n=3,copies=1,tier='staff',start=True):
    """an item whose copies are all lent and n members who wait for it -> item, loans, the borrowers, those who wait"""
    i=d.item('Floor sander',copies=copies); b=[d.member(f'Borrower {chr(65+k)}',tier=tier) for k in range(copies)]; w=[d.member(f'Waiter {chr(65+k)}',tier=tier) for k in range(n)]; ls=[d.lend(i,m) for m in b]
    d.start(); [reserve(d,i,m) for m in w]
    if not start: d.stop()
    return i,ls,b,w

# from: "puts the member at the end of the waiting list and answers 201 with the reservation: ...", "lists the open ones under `reservations`, ready first, then waiting in order", "Roles as for lending" (task.md), "`read` | all GET endpoints" (docs/api.md)
@check('T3 reservation in the API: all fields, order of the list, roles, unknown records')
def _(d):
    i,(l,k),b,_=queue(d,0,copies=2); x,y,z=[d.member(n) for n in('Xaver','Yana','Zoe')]; a=[only(reserve(d,i,m).json) for m in(x,y,z)]; ok(all(re.fullmatch(r'R-\d{4}',r['id']) for r in a) and len({r['id'] for r in a})==3,f'IDs {[r["id"] for r in a]}')
    eq([{**r,'id':0} for r in a],[dict(id=0,item_id=i,member_id=m,created_at='2026-03-02T09:00:00Z',status='waiting',position=n,hold_until=None) for n,m in enumerate((x,y,z),1)],'answers'); d.later(hours=1); d.give_back(k)
    eq(rows(d,i),[{**a[0],'status':'ready','position':0,'hold_until':'2026-03-04T10:00:00Z'},{**a[1],'position':1},{**a[2],'position':2}],'list after a copy came back')
    for role,want in(('read',403),(None,401)): eq((reserve(d,i,b[0],None,role).status,cancel(d,a[0]['id'],None,role).status),(want,want),f'role {role}')
    eq([d.api(*x).status for x in(('GET','/items/I-0099/reservations'),('POST','/items/I-0099/reservations',{'member_id':x}),('POST',f'/items/{i}/reservations',{'member_id':'M-0099'}),('DELETE','/reservations/R-0099'))],[404]*4,'unknown item, item, member, reservation'); cancel(d,a[1]['id']); eq(short(d,i),ready(x)+waiting(z),'after all that')

# from: "Refused with 409: `copy_available` ..., `already_reserved` ..., `already_borrowed` ... Blocked member and retired item as for lending" (task.md)
@check('T3 who cannot reserve: copy available, reserved, borrowed, blocked, retired')
def _(d):
    old=d.item('Old saw'); b=d.member('Bodo',tier='staff'); d.lend(old,b); d.run('item','retire',old); x=d.member('Blocked'); d.run('member','block',x); i,(l,),(a,),(w,)=queue(d,1); two=d.item('Ladder',copies=2); d.lend(two,a); m=d.member('Mia')
    def no(i,m,code): r=reserve(d,i,m,want=None); eq((r.status,r.code()),(409,code),f'{m} reserves {i}')
    no(two,m,'copy_available'); no(i,w,'already_reserved'); no(i,a,'already_borrowed'); no(i,x,'member_blocked'); no(old,m,'item_retired'); eq((short(d,i),rows(d,two),rows(d,old)),(waiting(w),[],[]),'lists')
    d.give_back(l); no(i,w,'already_reserved'); reserve(d,i,m); eq(short(d,i),ready(w)+waiting(m),'the only copy here is held for somebody else, so it can be reserved'); d.lend(i,w); no(i,w,'already_borrowed')

# from: "only that member can borrow it, whatever way it is lent; anybody else is refused with `held_for_reservation`. Lending it to that member makes the reservation `fulfilled`" (task.md), "4 | refused by a rule of the desk" (README.md)
@check('T3 a held copy goes to nobody else: API, web, command line')
def _(d):
    i,(l,),(b,),(w,v)=queue(d,2); s=d.member('Someone'); d.give_back(l); page=d.web()
    for m in(s,v,b): refused(d,i,m,'held_for_reservation'); r=page.post('/loans/lend',{'item_id':i,'member_id':m}); eq((r.status,r.dom.one('p',cls='error').get('data-code')),(409,'held_for_reservation'),f'{m} on the page')
    d.stop(); d.run('lend',i,s,code=4); d.run('lend',i,v,code=4); d.start(); page=d.web(); eq(page.post('/loans/lend',{'item_id':i,'member_id':w},follow=False).status,303,'the member it is held for, on the page'); eq(short(d,i),waiting(v),'fulfilled'); d.give_back('L-00002'); d.stop(); d.run('lend',i,v); eq(opened(d.json('reservation','list')),[],'fulfilled on the command line')

# from: "A held copy is not available, wherever availability is shown or used" (task.md), "`available` | `true`: at least one copy can be borrowed; `false`: none" (docs/api.md)
@check('T3 a held copy is not available: API, filters, web list, item page, command line, at once')
def _(d):
    i,ls,b,(w,v)=queue(d,2,copies=2); j=d.item('Rake'); page=d.web()
    def seen(n,msg):
        eq(available(d,i),n,f'{msg}: API'); eq([x['available'] for x in d.api('GET','/items').json['data'] if x['id']==i],[n],f'{msg}: API list'); eq([i in [x['id'] for x in d.api('GET',f'/items?available={t}').json['data']] for t in('true','false')],[n>0,n==0],f'{msg}: filters of the API')
        eq([r['available'] for r in page.rows('/items','items') if r['data-id']==i],[f'{n} of 2'],f'{msg}: web list'); eq(page.page(f'/items/{i}').one('dd',cls='available').text(),f'{n} of 2',f'{msg}: item page')
    seen(0,'all lent'); [d.give_back(l) for l in ls]; seen(0,'both held'); r=[x['id'] for x in rows(d,i)]; d.stop(); eq((d.json('item','show',i)['available'],[x['id'] for x in d.json('item','list','--available')]),(0,[j]),'command line'); d.start(); page=d.web(); cancel(d,r[0]); seen(1,'one reservation cancelled'); d.lend(i,b[0]); seen(0,'one lent, one held'); cancel(d,r[1]); seen(1,'both cancelled')

# from: "Several copies hold for several members" (task.md)
@check('T3 several copies are held for several members, who may come in any order')
def _(d):
    i,ls,b,(p,q,r,s)=queue(d,4,copies=3); d.give_back(ls[1]); d.later(hours=5); d.give_back(ls[0]); eq(short(d,i),ready(p,q)+waiting(r,s),'two came back'); eq([x['hold_until'] for x in rows(d,i)],['2026-03-04T09:00:00Z','2026-03-04T14:00:00Z',None,None],'hold_until'); refused(d,i,r,'held_for_reservation'); d.lend(i,q); eq(short(d,i),ready(p)+waiting(r,s),'the second came first'); refused(d,i,s,'held_for_reservation')
    d.later(hours=44); becomes(d,i,ready(r)+waiting(s),'only the first hold ran out'); d.give_back(ls[2]); eq((short(d,i),available(d,i)),(ready(r,s),0),'the third copy'); d.lend(i,s); d.lend(i,r); eq(rows(d,i),[],'all lent')

# from: "holds that copy for 48 hours", "A hold that is not used in time becomes `expired` by itself, and the copy goes to the next one waiting" (task.md)
@check('T3 a hold runs out by itself after 48 hours, closed days and the change of the clocks do not matter')
def _(d):
    d.config(open_days=WEEK[:5]); i,(l,),(b,),(p,q)=queue(d,2); d.at('2026-03-27 10:00'); d.give_back(l); d.later(hours=47,minutes=59); time.sleep(.6); eq((short(d,i),rows(d,i)[0]['hold_until']),(ready(p)+waiting(q),'2026-03-29T09:00:00Z'),'Sunday, after 47:59 h'); d.later(minutes=2); becomes(d,i,ready(q),'after 48:01 h')
    ok('2026-03-31T08:59:00Z'<=rows(d,i)[0]['hold_until']<='2026-03-31T09:01:00Z',f'the next hold ends {rows(d,i)[0]["hold_until"]}'); refused(d,i,p,'held_for_reservation','the one who came too late'); reserve(d,i,p); eq(short(d,i),ready(q)+waiting(p),'too late means back to the end'); d.later(hours=49); becomes(d,i,ready(p),'the second hold'); d.later(hours=49); becomes(d,i,[],'nobody waits'); eq(available(d,i),1,'the copy is free'); d.lend(i,q)

# from: "A hold that is not used in time becomes `expired` by itself, and the copy goes to the next one waiting", "only that member can borrow it, whatever way it is lent" (task.md)
@check('T3 the command line knows that a hold ran out although no server was running')
def _(d):
    i,(l,),(b,),(p,q)=queue(d,2,start=False); d.run('return',l); d.later(hours=50); eq(cli_short(d,i),ready(q),'reservation list'); d.run('lend',i,p,code=4); d.run('lend',i,q); d.run('return','L-00002'); eq(d.json('item','show',i)['available'],1,'nobody waits any more'); d.run('lend',i,p)

# from: "The event `reservation.ready` is sent once per reservation that becomes ready", "Cancelling a ready reservation passes the copy on at once" (task.md)
@check('T3 reservation.ready is sent once for each, after a return, a cancelled and an expired hold')
def _(d):
    r=d.receiver(); d.hook('mailer',r,['reservation.ready']); i,(l,),(b,),(p,q,s)=queue(d,3); a=rows(d,i); time.sleep(.5); eq(r.got,[],'webhooks while all are waiting'); seen=lambda n,msg:wait(lambda:len({j['id'] for j in r.events()})>=n,12,msg); d.give_back(l); seen(1,'no webhook after the return'); cancel(d,a[0]['id']); eq(short(d,i),ready(q)+waiting(s),'after cancelling'); seen(2,'no webhook after cancelling')
    d.restart(hard=True); d.later(hours=49); seen(3,'no webhook after the hold ran out'); d.compact(); time.sleep(1); e={j['id']:j for j in r.events()}; eq(([j['type'] for j in e.values()],[j['data'].get('id') for j in e.values()]),(['reservation.ready']*3,[x['id'] for x in a]),'events: types and reservations')

# from: "A member who may no longer borrow does not keep anybody waiting: the hold passes to the next one when that member is blocked" (task.md)
@check('T3 blocked members keep nobody waiting, with a hold and without')
def _(d):
    # What becomes of the reservation of the blocked member is left open: only the others are looked at.
    i,(l,),(b,),(p,q,s,t)=queue(d,4,start=False); has_=lambda:[m for m,st,_ in cli_short(d,i) if st=='ready' and m not in out]; out=[]; d.run('return',l); eq(has_(),[p],'after the return'); d.run('member','block',p); out=[p]; eq(has_(),[q],'the one with the hold was blocked'); d.run('member','block',s); out+=[s]
    d.run('reservation','cancel',[r['id'] for r in opened(d.json('reservation','list','--member',q))][0]); out+=[q]; eq(has_(),[t],'the next one was blocked while waiting'); d.run('lend',i,t); d.run('return','L-00002'); eq(d.json('item','show',i)['available'],1,'only blocked members are left: available'); d.run('lend',i,b)

# from: "The same happens when a copy becomes free in any other way" (task.md), "`item edit <item> ...` | Changes the fields whose flags are given" (README.md)
@check('T3 a copy that is bought in addition is held for the first one waiting')
def _(d):
    i,(l,),(b,),(p,q)=queue(d,2,start=False); s=d.member('Someone'); d.run('item','edit',i,'--copies','2'); eq((cli_short(d,i),d.json('item','show',i)['available']),(ready(p)+waiting(q),0),'one more copy'); d.run('lend',i,s,code=4); d.run('item','edit',i,'--copies','4'); eq((cli_short(d,i),d.json('item','show',i)['available']),(ready(p,q),1),'two more copies'); d.run('lend',i,s); d.run('lend',i,q); d.start(); eq(rows(d,i)[0]['hold_until'],'2026-03-04T09:00:00Z','the hold')

# from: "`GET /api/v1/items/{id}/reservations` lists the open ones under `reservations`" (task.md), "`total` counts all rows ... Every endpoint that answers with a list works like this" (docs/api.md)
@check('T3 the list of reservations has limit, cursor and total like every list')
def _(d):
    d.config(page_size=3); i,(l,),_,ms=queue(d,7); d.give_back(l); get=lambda p:d.api('GET',f'/items/{i}/reservations'+p,role='read',want=200).json; x=get(''); eq((len(x['reservations']),x.get('total'),bool(x.get('next_cursor'))),(3,7,True),'page_size 3: rows, total, next_cursor'); seen=[]; c=''
    for _ in range(5):
        x=get(f'?limit=2&cursor={urllib.parse.quote(c)}'); eq((x['total'],len(x['reservations'])<=2),(7,True),'total and rows'); seen+=x['reservations']; c=x['next_cursor']
        if not c: break
    eq([(r['member_id'],r['status'],r['position']) for r in seen],ready(ms[0])+waiting(*ms[1:]),'all pages'); r=d.api('GET',f'/items/{i}/reservations?limit=0'); eq((r.status,r.code()),(400,'bad_query'),'limit=0')

# from: "`POST /api/v1/items/{id}/reservations`", "`DELETE /api/v1/reservations/{id}`" (task.md), "A query parameter that an endpoint does not know is refused with 400 `unknown_parameter`, and `field` names it" (docs/api.md)
@check('T3 the new endpoints refuse unknown query parameters and change nothing')
def _(d):
    i,_,_,(p,)=queue(d,1); a=rows(d,i); m=d.member('Mia')
    for q_ in(('GET',f'/items/{i}/reservations?colour=red'),('POST',f'/items/{i}/reservations?colour=red',{'member_id':m}),('DELETE',f'/reservations/{a[0]["id"]}?colour=red')): r=d.api(*q_); eq((r.status,r.code(),r.json['error']['field']),(400,'unknown_parameter','colour'),q_[0])
    eq(rows(d,i),a,'the list after that')

# from: "Every change of the item and of its loans", "`by` is the name of the token, `cli` for the command line and `system` for what the program does by itself" (docs/api.md), "in the log of the item and the member it concerns" (docs/journal.md), "becomes `expired` by itself" (task.md)
@check('T3 the logs of item and member say who reserved, who cancelled and that a hold ran out')
def _(d):
    i,(l,),(b,),_=queue(d,0); p,q=d.member('Pia'),d.member('Quin')
    def by(what,m,who,f):
        s=seq(d); f(); new=lambda k,x:[e for e in log(d,k,x) if e['seq']>s and e['type'].startswith('reservation.')]; wait(lambda:new('members',m),12,f'{what}: nothing in the log of the member'); x=new('members',m)
        ok(all(e['by']==who and e.get('item_id')==i and e.get('member_id')==m for e in x),f'{what}: want by {who}, {i} and {m}: {x}'); have=log(d,'items',i); ok(all(e in have for e in x),f'{what}: not in the log of the item'); eq(d.api('GET',f'/items/{i}/log').json['total'],len(have),'total')
    by('reserved',p,'desk',lambda:reserve(d,i,p)); by('reserved',q,'admin',lambda:reserve(d,i,q,role='admin')); by('cancelled',q,'desk',lambda:cancel(d,rows(d,i)[1]['id'])); d.give_back(l); by('hold ran out',p,'system',lambda:d.later(hours=49)); d.stop(); d.run('lend',i,b); d.run('reserve',i,q); eq({e['by'] for e in d.json('member','log',q) if e['type'].startswith('reservation.')},{'admin','desk','cli'},'reserved on the command line')

# from: "Every kind of change has an event of its own, and there is no change without one. `toolshed hooks events` prints this table" (docs/api.md)
@check('T3 reserving, cancelling and running out are events for webhooks and listed with their fields')
def _(d):
    r=d.receiver(); d.hook('mailer',r,['reservation.*']); i,(l,),(b,),(p,)=queue(d,1); m=d.member('Mia'); a=rows(d,i)[0]['id']; have=lambda x:{j['id']:j for j in r.events() if x in j['data'].values()}; step=lambda x,n,msg:wait(lambda:len(have(x))>=n,12,msg)
    step(a,1,'no event for a new reservation'); z=reserve(d,i,m).json['id']; step(z,1,'no event for the second reservation'); cancel(d,z); step(z,2,'no event for a cancelled reservation'); d.give_back(l); step(a,2,'no event for a hold'); d.later(hours=49); step(a,3,'no event for a hold that ran out'); d.stop(); c=catalogue(d); ok('reservation.ready' in c,'reservation.ready is not in the list')
    for j in r.events(): ok(j['type'] in c,f'{j["type"]} is not in the list of `hooks events`'); eq(sorted(set(j['data'])-set(c[j['type']])),[],f'fields of {j["type"]} that the list does not name')

# from: "`toolshed reservation list [--item <id>] [--member <id>]`" (task.md), "Commands that list or show something have `--json` and print the same fields and values as the API" (docs/conventions.md), "IDs may be typed short" (README.md)
@check('T3 command line: reserve, list with filters and --json as in the API, cancel, exit codes')
def _(d):
    i=d.item('Floor sander'); j=d.item('Ladder'); a,b,c=[d.member(n) for n in('Ada','Bela','Carl')]; d.lend(i,a); d.lend(j,a); d.run('reserve','i-1','m-2'); d.run('reserve',i,c); d.run('reserve',j,b); rid={(r['item_id'],r['member_id']):r['id'] for r in d.json('reservation','list')}; eq(set(rid),{(i,b),(i,c),(j,b)},'reservation list'); x,y,z=rid[i,b],rid[i,c],rid[j,b]
    ls=lambda *f:opened(d.json('reservation','list',*f)); ids=lambda *f:sorted(r['id'] for r in ls(*f)); eq((ids(),ids('--item','i-1'),ids('--member','m-2'),ids('--item',i,'--member',b),ids('--item',j,'--member',c)),([x,y,z],[x,y],[x,z],[x],[]),'filters'); [has(d.run('reservation','list'),t) for t in(x,y,z)]
    eq([d.cli(*k).code for k in(('reserve',i,b),('reserve',i,a),('reserve','I-99',b),('reservation','cancel','R-99'),('reserve',i),('reservation','cancel'))],[4,4,1,1,2,2],'exit codes'); d.run('return','L-00001'); l=ls('--item',i); d.start(); eq(reserved(d,i,'desk'),l,'the API and --json'); d.stop(); d.run('reservation','cancel','r-1'); eq([(r['id'],r['status']) for r in ls('--item',i)],[(y,'ready')],'after cancelling')

# from: "The web item page shows the open reservations (table with id `reservations`)" (task.md), "Every row has the ID of its record in `data-id` and a class on every cell", "An empty table is replaced by `p.empty`" (docs/api.md)
@check('T3 the table of reservations on the item page is built like the other tables')
def _(d):
    i,(l,k),b,ms=queue(d,2,copies=2); m=d.member('<b>Zoe</b> & Co'); reserve(d,i,m); d.give_back(l); w=d.web(); p=w.page(f'/items/{i}'); t=[r for r in p.one('table',id='reservations').all('tr') if 'data-id' in r.attrs]; eq([r['data-id'] for r in t],[r['id'] for r in reserved(d,i)],'rows')
    for r,n,x in zip(t,('Waiter A','Waiter B','<b>Zoe</b> & Co'),(*ms,m)): ok(n in r.text() or x in r.text(),f'neither {n!r} nor {x} in {r.text()!r}'); eq([c.text() for c in r.all('td') if not c.classes],[],'cells without a class')
    n=len(p.all('p',cls='empty')); [cancel(d,r['id']) for r in rows(d,i)]; p=w.page(f'/items/{i}'); eq((len(p.all('table',id='reservations')),len(p.all('table',id='item-loans')),len(p.all('p',cls='empty'))-n),(0,1,1),'without reservations: tables and p.empty')

# from: "A loan cannot be renewed while somebody is waiting for the item (`reserved_by_others`)" (task.md)
@check('T3 no renewal while somebody waits, on the command line either')
def _(d):
    i,(l,k),b,(p,)=queue(d,1,copies=2)
    for x in(l,k): r=d.api('POST',f'/loans/{x}/renew'); eq((r.status,r.code()),(409,'reserved_by_others'),f'renewing {x}')
    d.stop(); d.run('renew',l,code=4); d.start(); eq([(x['due_on'],x['renewals']) for x in d.api('GET','/loans').json['data']],[('2026-03-30',0)]*2,'loans'); j=d.item('Rake'); eq(d.renew(d.lend(j,p)),'2026-04-27','another item'); cancel(d,rows(d,i)[0]['id']); eq(d.renew(l),'2026-04-27','nobody waits any more')

# --- T4: import again
def imp(d,text,*flags,kind='items',code=0):
    """imports a file with this content (text or bytes) and returns the result; the path of the file is taken out of the output"""
    p=d.top+'/list.csv'; open(p,'wb').write(text if isinstance(text,bytes) else text.encode()); r=d.cli('import',kind,p,*flags,timeout=60); r.out,r.err=[x.replace(p,'FILE') for x in(r.out,r.err)]
    if code is not None and r.code!=code: raise Fail(f'import {kind} {" ".join(flags)}: exit code {r.code}, want {code}: {(r.err or r.out).strip()[:300]}')
    return r
def ups(d,text,*flags,**kw): return imp(d,text,'--mode','upsert',*flags,**kw)
def summary(r,a,u,n): eq(r.out.strip(),f'added {a}, updated {u}, unchanged {n}','summary')
def number(n): return re.compile(rf'(?<![\w.,-]){n}(?!\w|[.,]\d)')
def named(r,line,column=''):
    """one line of the output names this line of the file and this column; the ID of an item is not the column `id`"""
    o=[re.sub(r'\bI-\d+','#',l) for l in (r.err+'\n'+r.out).splitlines()]; there=(lambda l:re.search(r'(?<![a-z])id(?![a-z])',l)) if column=='id' else (lambda l:column in l)
    ok(any(number(line).search(l) and there(l.lower()) for l in o),f'no message names line {line} and {column or "nothing else"}: {(r.err+r.out)[:400]!r}')
def items(d): return d.json('item','list','--all')
def members(d): return d.json('member','list')
def state(d): return items(d),members(d),d.json('loan','list')
def show(d,i,*keys): x=d.json('item','show',i); return tuple(x[k] for k in keys)
def shelf(d): d.item('Saw',copies=2,fee=350,deposit=6000,category='Wood',tags=['saw','wood'],notes='sharp'); d.item('Drill',copies=1,fee=200); d.item('Rake',category='Garden')

# from: "a known id updates the item, an empty id adds one", "`added 3, updated 2, unchanged 40`" (task.md)
@check('T4 upsert updates known items, adds lines without id and says so in one line')
def _(d):
    shelf(d); d.run('item','retire','I-0003'); r=ups(d,'id,name,category,tags,copies,daily_fee,deposit,notes\nI-0002,Power drill,Power,Drill;Loud,3,2.50,20,new\n,Ladder,Garden,,2,1,,\nI-0003,Rake,Garden,,1,1.00,,\n,Plane,,,,,,\nI-0001,Bow saw,Wood,saw;wood,2,3.50,60.00,sharp\n'); summary(r,2,2,1)
    f=('id','name','category','tags','copies','daily_fee_cents','deposit_cents','notes','retired'); eq([tuple(x[k] for k in f) for x in items(d)],[('I-0001','Bow saw','Wood',['saw','wood'],2,350,6000,'sharp',False),('I-0002','Power drill','Power',['drill','loud'],3,250,2000,'new',False),('I-0003','Rake','Garden',[],1,100,0,'',True),('I-0004','Ladder','Garden',[],2,100,0,'',False),('I-0005','Plane','',[],1,0,0,'',False)],'items')

# from: "Only columns that are in the file are updated. An empty cell clears an optional value and is an error for a required one" (task.md), "Only `name` is required" (README.md)
@check('T4 a missing column leaves the value alone, an empty cell clears it, an empty name is a mistake')
def _(d):
    shelf(d); a=items(d); summary(ups(d,'copies,id\n5,I-0001\n1,I-0002\n'),0,1,1); a[0].update(copies=5,available=5); eq(items(d),a,'only id and copies'); summary(ups(d,'id,name,category,tags,notes,deposit\nI-0001,Saw,,,,\n'),0,1,0); eq(show(d,'I-0001','name','category','tags','notes','deposit_cents','daily_fee_cents','copies'),('Saw','',[],'',0,350,5),'cleared'); a=state(d); named(ups(d,'id,name,notes\nI-0002,Drill,x\nI-0001,,y\n',code=1),3,'name'); eq(state(d),a,'after the mistake')

# from: "an unknown id is an error", "The same id twice in one file is a mistake that names both lines" (task.md)
@check('T4 an unknown id and the same id twice are mistakes and nothing is changed')
def _(d):
    shelf(d); a=state(d); named(ups(d,'id,name\nI-0001,Bow saw\n,New\nI-0077,Ghost\nI-0002,Mill\n',code=1),4,'id'); r=ups(d,'id,name\nI-0001,Bow saw\nI-0002,Drill\nI-0003,Hoe\n,Axe\nI-0002,Mill\n',code=1); named(r,3); named(r,6,'id'); eq(state(d),a,'items'); summary(ups(d,'id,name\n,Axe\n,Axe\n'),2,0,0)

# from: "all mistakes are printed, each with the line in the file where that record starts and the column, and the exit code is 1" (task.md)
@check('T4 all mistakes are printed, of every kind and several in one line, in both modes')
def _(d):
    shelf(d); m=d.member('Ada',tier='plus'); [d.lend('I-0001',m) for _ in range(2)]; a=state(d); r=ups(d,'id,name,copies,daily_fee,deposit\nI-0003,Rake,5,1,1\n,Wire,lots,free,1\nI-0088,Ghost,many,1,1\n,Tube,1,1,cheap\nI-0002,Drill,0,1,1\n,,1,1,1\nI-0001,Saw,1,1,1\n',code=1)
    for line,col in((3,'copies'),(3,'daily_fee'),(4,'id'),(4,'copies'),(5,'deposit'),(6,'copies'),(7,'name'),(8,'copies')): named(r,line,col)
    r=imp(d,'name,copies,daily_fee\nOne,1,1\nTwo,x,y\nThree,3,3\n,1,1\n',code=1); [named(r,*x) for x in((3,'copies'),(3,'daily_fee'),(5,'name'))]; eq(state(d),a,'state')

# from: "all mistakes are printed" (task.md)
@check('T4 behind a line with a stray quote the mistakes of the other lines are still printed')
def _(d):
    # Whether the stray quote itself is a mistake is left open; what stands behind it must be read in any case.
    shelf(d); a=state(d)
    for bad in(',Pipe 3/4" long,1',',"Pipe" long,1'): r=ups(d,f'id,name,copies\n,Wire,lots\n{bad}\n,Tube,many\nI-0066,Ghost,1\n',code=1); [named(r,*x) for x in((2,'copies'),(4,'copies'),(5,'id'))]; eq(state(d),a,'state')

# from: "each with the line in the file where that record starts", "byte order mark, semicolons ..., Windows line ends, cells with line breaks" (task.md)
@check('T4 line numbers count the lines of the file, also behind cells with line breaks')
def _(d):
    shelf(d); r=ups(d,'\ufeffid;name;notes;copies\r\nI-0001;Saw;"one\r\ntwo\r\nthree";2\r\n;Wire;"four\r\nfive";lots\r\n\r\n;Tube;;none\r\n',code=1); named(r,5,'copies'); named(r,8,'copies'); named(imp(d,'name,notes,copies\n"Saw","a\nb",1\n"Axe","c\n\nd",x\n',code=1),4,'copies')

# from: "All or nothing, in both modes and for `import members` as well" (task.md), "An email address belongs to one member only" (README.md)
@check('T4 import members: all mistakes, the same email twice in the file, nothing is changed')
def _(d):
    d.member('Ada',email='ada@example.org'); a=members(d); r=imp(d,'name,email,tier,joined_on\nBela,bela@example.org,plus,2024-05-01\nEve,ada@example.org,,\nCarl,,gold,soon\n,,,\nBert,bela@example.org,,\n',kind='members',code=1)
    for line,col in((3,'email'),(4,'tier'),(4,'joined_on'),(5,'name'),(6,'email')): named(r,line,col)
    eq(members(d),a,'members'); imp(d,'name,email,tier,joined_on\nBela,bela@example.org,plus,2024-05-01\nCarl,,,\n',kind='members'); eq([(x['id'],x['name'],x['tier'],x['joined_at']) for x in members(d)[1:]],[('M-0002','Bela','plus','2024-04-30T22:00:00Z'),('M-0003','Carl','basic','2026-03-02T09:00:00Z')],'a correct file')

# from: "All or nothing ... whatever happens while it runs" (task.md)
@check('T4 kill -9 in the middle of a large import: all lines or none',timeout=150)
def _(d):
    d.item('Saw'); n=1; N=1500; p=d.top+'/many.csv'; size=lambda:{f:(s.st_size,s.st_ino) for f in os.listdir(d.dir) if f!='LOCK' for s in[os.stat(d.path(f))]}
    def killed(pause,*args):
        a=size(); x=subprocess.Popen(d.args('import',*args),stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL); end=time.time()+20
        while x.poll() is None and time.time()<end:
            try:
                if size()!=a: break
            except FileNotFoundError: pass
        time.sleep(pause); x.kill(); x.wait()
    open(p,'w').write('name,notes\n'+''.join(f'Item {k},{"x"*60}\n' for k in range(N)))
    for pause in(0,.01): killed(pause,'items',p); c=len(items(d)); ok(c in(n,n+N),f'{c-n} of {N} lines were imported'); n=c
    if n==1: imp(d,open(p).read()); n+=N
    ids=[x['id'] for x in items(d)][1:N+1]; old=''
    for r,pause in enumerate((0,.004,.015)):
        open(p,'w').write('id,name,category\n'+''.join(f'{i},Item,round {r}\n' for i in ids)+',Extra,extra\n'); killed(pause,'items',p,'--mode','upsert'); x=items(d); got=({y['category'] for y in x[1:N+1]},len(x)); ok(got in(({old},n),({f'round {r}'},n+1)),f'categories and number of items after the kill: {got}, was {({old},n)}'); old,n=min(got[0]),got[1]
    imp(d,'id,name\n,Last\n','--mode','upsert'); has(d.run('verify'),'ok','verify')

def cut_journal(d,go,look,msg,most=16):
    """runs go(), then cuts the journal at many places in what it added; look() must then give what it gave before or after"""
    old=look(); a=files(d); ino=os.stat(d.path('journal.jsonl')).st_ino; go(); new=look(); b=files(d); ok(new!=old,f'{msg}: nothing was changed'); j,k=a['journal.jsonl'],b['journal.jsonl']
    # A program that puts a whole new file in place has no such moment.
    if os.stat(d.path('journal.jsonl')).st_ino!=ino or not k.startswith(j) or {**a,'journal.jsonl':b''}!={**b,'journal.jsonl':b''}: return not_tested()
    ends=[m.end() for m in re.finditer(rb'\n',k) if m.end()>len(j)]; cuts=sorted({x for s,e in zip([len(j)]+ends,ends) for x in(s,s+(e-s)//2,e-2,e)}); cuts=cuts if len(cuts)<=most else cuts[:most//2]+cuts[-most//2:]
    for c in cuts: open(d.path('journal.jsonl'),'wb').write(k[:c]); s=look(); ok(s in(old,new),f'{msg}, {c-len(j)} of {len(k)-len(j)} bytes were written: '+f'{s}'[:300])
    open(d.path('journal.jsonl'),'wb').write(k)
# from: "All or nothing, in both modes and for `import members` as well, whatever happens while it runs" (task.md), "If the last line of the journal is not complete, the program was stopped while writing it" (docs/journal.md)
@check('T4 a journal that ends anywhere in the import has all lines or none',timeout=120)
def _(d):
    shelf(d); d.member('Ada'); look=lambda:([(x['name'],x['category']) for x in items(d)],[x['name'] for x in members(d)]); cut_journal(d,lambda:ups(d,'id,name,category\nI-0001,Bow saw,A\nI-0002,Mill,B\n,Axe,C\nI-0003,Rake,Garden\n,Fork,D\n'),look,'upsert'); cut_journal(d,lambda:imp(d,'name,copies\nPump,1\nHose,2\nTent,3\n'),look,'create'); cut_journal(d,lambda:imp(d,'name,tier\nBela,plus\nCarl,basic\nDora,staff\n',kind='members'),look,'members')

# from: "`--dry-run` prints the same summary or mistakes and changes nothing" (task.md)
@check('T4 --dry-run prints the same and changes nothing')
def _(d):
    shelf(d); f=files(d); good='id,name,copies\nI-0001,Saw,4\nI-0002,Drill,1\n,Axe,1\n'; bad='id,name,copies\nI-0001,Saw,4\n,,1\nI-0055,Ghost,x\n'; r=ups(d,good,'--dry-run'); summary(r,1,1,1); e=ups(d,bad,'--dry-run',code=1); [named(e,*x) for x in((3,'name'),(4,'id'),(4,'copies'))]; eq(files(d),f,'files in the data directory'); g=ups(d,bad,code=1); [named(g,*x) for x in((3,'name'),(4,'id'),(4,'copies'))]; eq(ups(d,good).out,r.out,'summary without --dry-run'); eq([x['name'] for x in items(d)],['Saw','Drill','Rake','Axe'],'items after the real import')

# from: "An item whose values do not change is unchanged and leaves no trace" (task.md)
@check('T4 an item that does not change leaves no trace, however its values are written')
def _(d):
    shelf(d); t='id,name,category,tags,copies,daily_fee,deposit,notes\nI-0001, Saw ,Wood,Saw;Wood,2,3.5,60,sharp\nI-0002,Drill,,,1,2,0,\nI-0003,Rake,Garden,,1,1.00,0.00,\n'; f=files(d); l=d.json('item','log','I-0001'); d.later(days=300); summary(ups(d,t),0,0,3); eq(files(d),f,'files in the data directory'); summary(ups(d,t.replace('Rake','Big rake')+',Axe,,,,,,\n'),1,1,2); eq((d.json('item','log','I-0001'),[e['type'] for e in d.json('item','log','I-0002')]),(l,['item.added']),'logs of the unchanged items')

# from: "byte order mark, semicolons (then with amounts like `12,50`), Windows line ends, cells with line breaks" (task.md)
@check('T4 semicolons, byte order mark, Windows line ends, quoted cells, decimal comma')
def _(d):
    shelf(d); keys=('name','category','tags','daily_fee_cents','deposit_cents','notes'); lines=lambda x:(*x[:-1],x[-1].replace('\r\n','\n')); r=ups(d,'\ufeff"id";"name";"category";"tags";"daily_fee";"deposit";"notes"\r\n"I-0001";"S\xe4ge; gro\xdf";Holz, Metall;"saw;metal";12,50;"1250,50";"a; b, c\r\nsays ""hello"""\r\n;Leiter;;;0,75;10;\r\n'); summary(r,1,1,0)
    eq([lines(show(d,i,*keys)) for i in('I-0001','I-0004')],[('S\xe4ge; gro\xdf','Holz, Metall',['saw','metal'],1250,125050,'a; b, c\nsays "hello"'),('Leiter','',[],75,1000,'')],'with semicolons'); summary(ups(d,'\ufeffid,name,daily_fee,tags,notes\r\nI-0002,"Drill, big","4,25",a;b,"x\r\n\r\ny; z"'),0,1,0); eq(lines(show(d,'I-0002',*keys)),('Drill, big','',['a','b'],425,0,'x\n\ny; z'),'with commas, no line end at the end')
    imp(d,'name;tier;email\r\nAda;plus;ada@example.org\r\n',kind='members'); eq([(x['name'],x['tier'],x['email']) for x in members(d)],[('Ada','plus','ada@example.org')],'members')

# from: "`copies` cannot go below the number of copies that are lent out", "the exit code is 1" (task.md)
@check('T4 copies cannot go below the number that is lent')
def _(d):
    i=d.item('Saw',copies=4); d.item('Drill'); m=d.member('Ada'); ls=[d.lend(i,m) for _ in range(3)]; d.give_back(ls[0]); a=state(d); r=ups(d,'id,copies\nI-0002,7\nI-0001,1\n',code=1); named(r,3,'copies'); eq(state(d),a,'state'); summary(ups(d,'id,copies\nI-0002,7\nI-0001,2\n'),0,2,0); eq(show(d,i,'copies','out','available'),(2,2,0),'exactly the number that is lent')

# from: "Shows every change of the item and its loans: time, by whom, what" (README.md), "`item.edited` | the fields that were changed, with the new values" (docs/api.md), "a known id updates the item, an empty id adds one" (task.md)
@check('T4 the log of an imported item says who, when and which fields, also after compact')
def _(d):
    shelf(d); d.at('2026-03-05'); ups(d,'id,name,category,tags,copies,daily_fee,notes\nI-0001,Saw,Metal,saw;wood,3,3.50,sharp\n,Axe,Wood,,1,1,\n')
    for when in('','after compact'):
        eq([(e['type'],e['by'],e['at'],e['changes']) for e in d.json('item','log','I-0001')[1:]],[('item.edited','cli','2026-03-05T09:00:00Z',{'category':'Metal','copies':3})],f'log of the updated item {when}'); eq([(e['type'],e['by'],e['at']) for e in d.json('item','log','I-0004')],[('item.added','cli','2026-03-05T09:00:00Z')],f'log of the new item {when}'); has(d.run('verify'),'ok','verify'); d.run('compact')

# from: "all mistakes are printed, each with the line ... and the column" (task.md), "at most 120 characters", "1 to 999", "at most 12", "at most 2000 characters" (docs/api.md)
@check('T4 the limits of the fields hold for the import and are printed with line and column')
def _(d):
    shelf(d); a=state(d); r=ups(d,f'id,name,copies,tags,notes\n,{"n"*121},1,,\nI-0001,Saw,1000,,\n,Axe,1,{";".join(f"tag{n}" for n in range(13))},\nI-0002,Drill,1,,{"x"*2001}\n',code=1); [named(r,*x) for x in((2,'name'),(3,'copies'),(4,'tags'),(5,'notes'))]; eq(state(d),a,'state'); summary(ups(d,f'id,name,copies,tags,notes\n,{"n"*120},999,{";".join(f"tag{n}" for n in range(12))},{"x"*2000}\n'),1,0,0)

# from: "Data directories of every earlier version can be used as they are" (README.md), "a known id updates the item, an empty id adds one" (task.md)
@check('T4 a library of version 0.9 takes the import, and everything is there after compact')
def _(d):
    old_library(d,'0.9'); a=items(d); f='id,name,copies\nI-0002,Circular saw,1\nI-0003,Step ladder,3\nI-0004,Fondue set,2\n,Axe,2\n'; summary(ups(d,f),1,2,1); b=items(d); eq([(x['name'],x['copies'],x['out'],x['retired']) for x in b],[('Cordless drill 18V',4,1,False),('Circular saw',1,0,False),('Step ladder',3,1,False),('Fondue set',2,0,True),('Axe',2,0,False)],'items'); eq((b[0],b[1],b[2]['added_at']),(a[0],a[1],a[2]['added_at']),'what the file does not change'); s=state(d); has(d.run('verify'),'ok','verify'); d.run('compact'); eq(state(d),s,'after compact'); summary(ups(d,f.replace('\n,Axe','\nI-0005,Axe')),0,0,4); eq(d.item('Hoe'),'I-0006','next ID')

# --- T5: webhooks
def ids(r): return [h['x-toolshed-delivery'] for _,h,_ in list(r.got)]
def seqs(r): return [int(j['id'].split('-')[1]) for _,_,j in list(r.got)]
def first(l): return list(dict.fromkeys(l))
def quiet(d,*rs,t=.8):
    """waits until nothing has arrived for t seconds; long enough for the program to note the last answer on a loaded machine"""
    n=[-1]; t=max(t,.8)
    while n!=(m:=[len(r.got) for r in rs]): n=m; time.sleep(t)
def drain(d,r,want,t=30):
    """moves the clock on until the receiver has seen all these events"""
    wait(lambda:set(want)<=set(seqs(r)) or d.later(minutes=10),t,every=.3,msg=f'events that never arrived: waited for {len(want)}, got {len(set(want)&set(seqs(r)))}')
def quick(what,f,limit=8):
    t=time.time(); x=f(); t=time.time()-t; ok(t<limit,f'{what} took {t:.1f} s'); return x
def hooks(d,*names):
    """only these receivers from now on: (name, receiver) pairs"""
    d.config(hooks=None); [d.hook(n,r) for n,r in names]
def off(d,*rs): d.kill(); time.sleep(.2); return [len(r.got) for r in rs]

# from: "What a receiver answered with 2xx is not sent to it again, whatever happens to the program in between" (task.md)
@check('T5 an answered call does not come again after kill -9 and compact, the open ones of another receiver do')
def _(d):
    good,bad=d.receiver(status=204),d.receiver(status=500); hooks(d,('door',good),('books',bad)); d.start(); m=d.member('Ada'); l=d.lend(d.item('Saw'),m); d.renew(l); d.give_back(l); want=[1,2,3,4,5]
    wait(lambda:len(good.got)>=5,msg='the receiver that answers did not get all events'); quiet(d,good,bad); d.kill(); d.run('compact'); d.start(); time.sleep(1); eq(seqs(good),want,'after kill -9'); bad.status=201; drain(d,bad,want); quiet(d,bad); n=len(bad.got); d.restart(hard=True); d.later(days=1); time.sleep(1); eq((seqs(good),len(bad.got)-n),(want,0),'after the second kill -9')

# from: "(a repeat is only acceptable for a call that was under way at the moment of a hard kill)", "What the desk accepted is delivered in the end" (task.md)
@check('T5 kill -9 while a receiver that is back gets its backlog repeats at most what was on its way',timeout=90)
def _(d):
    got=[]; up=[]; r=d.receiver(delay=.02,status=lambda j:(got.append((int(j['id'].split('-')[1]),bool(up))),200 if up else 500)[1]); hooks(d,('books',r)); marks=[]
    for n in(3,9,5): up.clear(); d.start(); [d.member(f'Member {k}') for k in range(12)]; quiet(d,r,t=.3); a=len(got); up.append(1); d.later(minutes=10); wait(lambda:len(got)>=a+n,20,msg='deliveries stopped'); d.kill(); time.sleep(.2); marks.append(len(got))
    d.start(); N=seq(d); drain(d,r,range(1,N+1)); quiet(d,r); eq(first([x for x,_ in got]),list(range(1,N+1)),'order of the events')
    for k,e in zip(marks,marks[1:]+[len(got)]): old=[x for x,good in got[:k] if good]; twice=[x for x,_ in got[k:e] if x in old]; ok(len(twice)<=2 and set(twice)<=set(old[-2:]),f'after a kill these events came again although they had been answered with 200: {twice}, the last ones before it were {old[-3:]}')

# from: "What the desk accepted is delivered in the end, also after a hard kill" (task.md), "`toolshed compact` writes the state to `snapshot.json` and empties the journal" (docs/journal.md)
@check('T5 kill -9 in the moment an event is accepted, sometimes with compact after it: every receiver still gets it',timeout=120)
def _(d):
    up,down=d.receiver(),d.receiver(status=503); hooks(d,('door',up),('books',down)); size=lambda:os.path.getsize(d.path('journal.jsonl')); served=[]
    for n in range(24):
        d.start(); a=seq(d); s=size() if os.path.exists(d.path('journal.jsonl')) else 0; stop=[]; pid=d.proc.pid
        def work(x):
            try:
                while not stop: d.api('POST','/members',{'name':f'{n} {x}'})
            except Exception: pass   # the server is gone
        ts=[threading.Thread(target=work,args=(x,)) for x in range(4)]; [t.start() for t in ts]; end=time.time()+15
        for _ in range(1+n%3):
            while size()<=s and time.time()<end: pass
            s=size()
        os.kill(pid,signal.SIGKILL); d.kill(); stop.append(1); [t.join() for t in ts]; served+=[e for e in d.journal() if e['seq']>a]
        if n%2: d.run('compact')
    d.start(); down.status=200
    for name,r in(('the receiver that was up',up),('the receiver that was down',down)):
        want=[e['seq'] for e in served]; end=time.time()+25
        while not set(want)<=set(seqs(r)) and time.time()<end: d.later(minutes=10); time.sleep(.3)
        got=first(seqs(r)); miss=[x for x in want if x not in got]; ok(not miss,f'{name} never got {len(miss)} of {len(want)} events: {miss[:9]}'); eq(got,want,f'events and their order, {name}')

# from: "Changes made on the command line do not cause any" (docs/api.md)
@check('T5 keeps: changes on the command line cause no webhooks, also between a crash and the next start')
def _(d):
    r=d.receiver(status=500); hooks(d,('books',r)); d.item('Before'); want=[]
    for n in range(3):
        d.start(); d.member(f'Served {n}'); want.append(seq(d)); d.kill(); d.item(f'Command line {n}'); d.run('member','block',f'M-{n*2+1:04}'); d.member(f'Command line {n}')
        if n==1: d.run('compact')
    d.start(); r.status=200; drain(d,r,want); quiet(d,r); eq(first(seqs(r)),want,'events')

# from: "Tries made so far and the time of the next one survive a restart; pauses and number of tries stay as documented", "every try of the same event carries the same X-Toolshed-Delivery" (task.md), "tried again after 1 s, 5 s, 30 s, 2 min and 10 min, then it is given up" (docs/api.md)
@check('T5 restarts, kills and compact in every pause change nothing in times and number of the tries')
def _(d):
    r=d.receiver(status=503); hooks(d,('books',r)); d.start(); d.member('Ada'); wait(lambda:r.got,msg='no first try'); quiet(d,r,t=.4)
    for n,pause in enumerate((1,5,30,120,600),1):
        d.compact() if n==3 else d.restart(hard=n!=2); time.sleep(.5); eq(len(r.got),n,f'tries right after a restart in the pause of {pause} s')
        if pause>1: d.later(seconds=pause-1); time.sleep(.5); eq(len(r.got),n,f'tries 1 s before the end of the pause of {pause} s')
        d.later(seconds=1); wait(lambda:len(r.got)>n,12,f'no try after the pause of {pause} s'); quiet(d,r,t=.4); eq(len(r.got),n+1,f'tries after the pause of {pause} s')
    eq((set(ids(r)),len({h[':body'] for _,h,_ in r.got})),({'evt-000001-books'},1),'delivery IDs and number of different bodies'); d.restart(hard=True); d.later(days=1); time.sleep(.7); eq(len(r.got),6,'tries in all: it was given up')

# from: "Tries made so far and the time of the next one survive a restart" (task.md), context (4)
@check('T5 a pause that ends while the server is off: one try at the start, then the next longer pause')
def _(d):
    a=d.receiver(status=500); hooks(d,('books',a)); d.start(); d.member('Ada'); wait(lambda:a.got,msg='no first try'); quiet(d,a,t=.4)
    for s in(1,5,30): n=len(a.got); d.later(seconds=s); wait(lambda:len(a.got)>n,12,'no further try'); quiet(d,a,t=.4)
    eq(len(a.got),4,'tries before the kill'); d.kill(); d.later(minutes=3); d.start(); wait(lambda:len(a.got)>4,12,'no try after the start although the pause was over'); quiet(d,a,t=.4); eq(seqs(a),[1]*5,'tries after the start'); d.later(seconds=599); time.sleep(.6); eq(len(a.got),5,'tries 599 s after the fifth'); d.later(seconds=1); wait(lambda:len(a.got)>5,12,'no sixth try after 10 min')

# from: "The desk never waits for a receiver" (task.md)
@check('T5 every change is quick while receivers are slow, hanging or down',timeout=120)
def _(d):
    d.config(hook_timeout='30s'); slow,hang,gone,fast=d.receiver(delay=20),d.receiver(hang=True),d.receiver(),d.receiver(); gone.stop(); hooks(d,('slow',slow),('hanging',hang),('off',gone),('fast',fast)); d.start(); w=d.web(); post=lambda p,b=None,role='desk':d.api('POST',p,b,role=role,timeout=12).json
    for n in(1,2):
        i=quick('adding an item',lambda:post('/items',{'name':f'Saw {n}','copies':9},'admin'))['id']; m=quick('adding a member',lambda:post('/members',{'name':f'Ada {n}','tier':'staff'}))['id']; l=quick('lending',lambda:post('/loans',{'item_id':i,'member_id':m}))['id']; quick('renewing',lambda:post(f'/loans/{l}/renew')); quick('returning',lambda:post(f'/loans/{l}/return')); eq(quick('lending on the page',lambda:w.post('/loans/lend',{'item_id':i,'member_id':m},follow=False)).status,303,'lend form')
        if n==1: wait(lambda:slow.got and hang.got,msg='no delivery'); quick('starting with open deliveries',lambda:d.restart(hard=True),15); w=d.web()
    N=seq(d); wait(lambda:len(set(seqs(fast)))==N,15,'the fast receiver waits for the others')

# from: "Receivers do not wait for one another" (task.md), context (3)
@check('T5 a receiver gets everything while the ones before and after it are down, hanging or in a long pause')
def _(d):
    d.config(hook_timeout='1m'); down,a,hang,b=d.receiver(status=500),d.receiver(),d.receiver(hang=True),d.receiver(); hooks(d,('1 down',down),('2 door',a),('3 hanging',hang),('4 books',b)); d.start(); d.member('Ada'); wait(lambda:down.got,msg='no try'); quiet(d,down,t=.4)
    for s in(1,5,30): n=len(down.got); d.later(seconds=s); wait(lambda:len(down.got)>n,12,'the receiver that is down is not tried again while another one is hanging'); quiet(d,down,t=.4)
    for n in(2,3): d.member('Bela'); wait(lambda:seqs(a)==seqs(b)==list(range(1,n+1)),12,f'event {n} did not arrive at the receivers that are up')
    down.status=200; d.later(minutes=10); wait(lambda:seqs(down)[4:]==[1,2,3],12,'the receiver that is back did not get its events in order while another one is hanging')

# from: "One receiver gets its events in the order they happened: a later one is not sent before the earlier one was delivered or given up" (task.md)
@check('T5 the order holds with failures, a given up event, crashes and changes at the same time',timeout=90)
def _(d):
    fails={2:2,4:6,5:1,9:3}; seen={}
    def status(j): n=int(j['id'].split('-')[1]); seen[n]=seen.get(n,0)+1; return 500 if seen[n]<=fails.get(n,0) else 200
    r=d.receiver(status=status); hooks(d,('books',r)); d.start(); rs=together([lambda k=k:d.member(f'Member {k}') for k in range(12)]); ok(not [x for x in rs if isinstance(x,Exception)],f'{rs}'); want=[n for n in range(1,13) for _ in range(min(fails.get(n,0)+1,6))]
    def on():
        quiet(d,r,t=.4); eq(seqs(r),want[:len(r.got)],'events in the order they were sent')
        if len(r.got) in(2,6,9): d.restart(hard=True)
        if len(r.got)<len(want): d.later(minutes=10)
        return len(r.got)>=len(want)
    wait(on,60,'not all events were sent'); eq(seqs(r),want,'events in the order they were sent')

# from: "Removing a receiver from the configuration drops its open deliveries" (task.md)
@check('T5 a removed receiver loses its open deliveries for good, the others keep theirs')
def _(d):
    a,b=d.receiver(status=500),d.receiver(status=500); hooks(d,('books',a),('door',b)); d.start(); d.member('Ada'); d.member('Bela'); wait(lambda:a.got and b.got,msg='no try'); quiet(d,a,b); n,_=off(d,a,b); hooks(d,('door',b)); d.start(); d.member('Carl'); a.status=200; d.later(minutes=10); time.sleep(.7); d.restart(hard=True)
    hooks(d,('books',a),('door',b)); d.restart(); d.later(minutes=10); time.sleep(.7); d.member('Dora'); wait(lambda:len(a.got)>n,msg='the receiver that was added again gets nothing'); quiet(d,a); eq(seqs(a)[n:],[4],'events after it was added again'); b.status=200; k=len(b.got); drain(d,b,[1,2,3,4]); quiet(d,b); eq(seqs(b)[k:],[1,2,3,4],'events of the receiver that stayed')

# from: "a new receiver gets only events from then on" (task.md)
@check('T5 a new receiver gets only what happens from then on, also after a crash with open deliveries')
def _(d):
    a,b,c=d.receiver(status=500),d.receiver(),d.receiver(); d.member('Before'); hooks(d,('books',a)); d.start(); d.member('Ada'); together([lambda k=k:d.member(f'M {k}') for k in range(5)]); d.kill(); hooks(d,('door',b),('books',a)); d.start(); d.later(minutes=10); time.sleep(.7); eq(seqs(b),[],'events from before'); d.member('Bela'); wait(lambda:seqs(b)==[8],msg='the new receiver did not get the next event')
    d.kill(); d.run('member','block','M-0001'); d.run('compact'); hooks(d,('mailer',c),('door',b),('books',a)); d.start(); time.sleep(.7); d.member('Carl'); wait(lambda:c.got and len(first(seqs(b)))>1,msg='the next event did not arrive'); a.status=200; drain(d,a,[2,3,4,5,6,7,8,10]); quiet(d,a,b,c); eq((seqs(c),first(seqs(b))),([10],[8,10]),'events of the newest and the new receiver')

# from: "What a receiver answered with 2xx is not sent to it again, whatever happens to the program in between" (task.md), "a loan is overdue, once per loan and day" (docs/api.md)
@check('T5 a reminder that was answered does not come again on the same day after kill -9 and compact')
def _(d):
    r=d.receiver(); d.hook('mailer',r,['loan.overdue']); i=d.item('Saw',copies=2); a,b=d.lend(i,d.member('Ada')),d.lend(i,d.member('Bela')); d.at('2026-03-10 10:00'); d.start(); days=lambda:sorted((j['data']['id'],j['data']['day']) for j in r.events()); one=[(a,'2026-03-10'),(b,'2026-03-10')]; wait(lambda:len(r.got)>1,msg='no reminders'); quiet(d,r); d.kill(); d.run('compact'); d.later(hours=2); d.start(); time.sleep(1.2); eq(days(),one,'reminders on the first day')
    d.compact(); time.sleep(1.2); eq(days(),one,'after the second compact'); d.later(days=1); wait(lambda:len(r.got)>3,msg='no reminders on the second day'); quiet(d,r); eq(days(),sorted(one+[(a,'2026-03-11'),(b,'2026-03-11')]),'reminders on two days')

# from: "every try of the same event carries the same X-Toolshed-Delivery" (task.md), "A delivery that is still to be made when a member is forgotten is sent without the personal data" (docs/api.md)
@check('T5 a member is forgotten while a receiver hangs: the next tries and the files are without the name')
def _(d):
    d.config(hook_timeout='20s'); r=d.receiver(hang=True); hooks(d,('books',r)); d.start(); m=d.api('POST','/members',{'name':'Ada Brandt','email':'ada.brandt@example.org','phone':'030 5550101'},timeout=12,want=201).json['id']; wait(lambda:r.got,msg='no first try'); d.api('POST',f'/members/{m}/forget',role='admin',timeout=12,want=200); wait(lambda:not traces(d,'Brandt','ada.brandt','5550101') or None,5,f'files with personal data: {traces(d,"Brandt","ada.brandt","5550101")}')
    n,=off(d,r); r.hang=False; r.stop(); r.start(); d.start(); drain(d,r,[1,2]); quiet(d,r); eq(set(ids(r)),{'evt-000001-books','evt-000002-books'},'delivery IDs'); later=[h[':body'].decode() for _,h,_ in r.got[n:]]; ok(later and not any('Brandt' in x or 'ada.brandt' in x or '5550101' in x for x in later),f'sent after the member was forgotten: {later}'); eq([j['data']['name'] for _,_,j in r.got[n:] if j['type']=='member.added'],['former member'],'name in member.added')

# from: "What the desk accepted is delivered in the end" (task.md), "Data directories of every earlier version can be used as they are" (README.md)
@check('T5 keeps: the outbox of version 0.9 is still delivered, in order')
def _(d):
    old_library(d,'0.9'); r=d.receiver(status=500); d.config(hooks=[{**d.cfg['hooks'][0],'url':r.url}]); d.start(); d.member('Emil'); wait(lambda:r.got,msg='no try'); r.status=200; wait(lambda:'Emil' in [j['data']['name'] for j in r.events('member.added')] or d.later(minutes=10),30,every=.3,msg='the newest event did not arrive'); drain(d,r,[20,21]); eq(first(ids(r))[:2],['evt-000020-mailer','evt-000021-mailer'],'the first deliveries'); eq({j['data']['name'] for j in r.events('member.added')},{'Dario Lund','Emil'},'members')

# --- T6: one fee. March 2026 begins on a Sunday: Mon 2, Sat 7, Sun 8, Sat 14, Sun 15.
# Not tested, because the text leaves it open: `days_late` with closed days, and whether a list shows a fee for open loans (if it does, it must be right).
def fee(daily,deposit,lent,due,back,closed):
    """the rules of the task and of docs/fees.md"""
    ds=[x for x in (lent+dt.timedelta(n) for n in range(1,max(0,(back-lent).days)+1)) if not closed(x)]
    f=daily*max(1,len(ds))+daily*sum(x>due for x in ds)//2
    return min(f,deposit) if deposit else f
# What the surfaces show for open loans, as {place: {loan: cents}}; for the revenue report {place: sum}. They start and stop the server themselves.
def loan_show(d,ls):
    d.stop(); out={'loan show --json':{l:d.json('loan','show',l)['fee_so_far_cents'] for l in ls},'loan show':{l:cents(re.search(r'Fee so far:\s*(\S+)',d.run('loan','show',l))[1]) for l in ls}}; d.start(); out['API loan']={l:d.api('GET',f'/loans/{l}',role='read').json['fee_so_far_cents'] for l in ls}; d.stop(); return out
def member_page(d,ls):
    d.start(); w=d.web(); out={r['data-id']:cents(r['fee']) for m in {d.api('GET',f'/loans/{l}',want=200).json['member_id'] for l in ls} for r in w.rows('/members/'+m,'member-loans')}; d.stop(); return {'web member page':out}
def overdue(d,ls=None):
    d.stop()
    js=lambda r:{x['loan_id']:x['fee_so_far_cents'] for x in r['loans']}; cs=lambda t:{x['loan_id']:cents(x['fee_so_far']) for x in csv.DictReader(io.StringIO(t))}
    out={'report overdue --json':js(d.json('report','overdue')),'report overdue as CSV':cs(d.run('report','overdue','--format','csv')),'report overdue':{m[1]:cents(m[2]) for m in re.finditer(r'(?m)^(L-\d+) .* (\d+\.\d\d)$',d.run('report','overdue'))}}
    d.start(); out['API report overdue']=js(d.api('GET','/reports/overdue',role='read',want=200).json); out['API report overdue as CSV']=cs(d.api('GET','/reports/overdue?format=csv',want=200).text); d.stop(); return out
def revenue(d,ls=None):
    d.stop(); out={'report revenue --json':d.json('report','revenue')['open_fee_cents'],'report revenue':cents(re.search(r'fees so far (\S+)',d.run('report','revenue'))[1])}; d.start(); out['API report revenue']=d.api('GET','/reports/revenue',want=200).json['open_fee_cents']; d.stop(); return out
def same(places,want,when=''):
    for where,got in places.items(): eq(got,want,f'{where} {when}'.strip())
def late(d): return [l['id'] for l in d.json('loan','list','--status','overdue')]
def everywhere(d,want):
    when='on '+str(d.now)[:10]; same(loan_show(d,want),want,when); same(member_page(d,want),want,when); same(revenue(d),sum(want.values()),when); same(overdue(d),{l:want[l] for l in late(d)},when)
    d.start(); lists={'API loan list':d.api('GET','/loans?status=open&limit=200',want=200).json['data']}; d.stop(); lists['loan list']=d.json('loan','list','--status','open')
    for where,l in lists.items():
        for r in l:
            for k in('fee_cents','fee_so_far_cents'): ok(r.get(k) in(None,0,want[r['id']]),f'{where}: {k} of {r["id"]} is {r.get(k)}, want {want[r["id"]]}')
def scene(d):
    """closed on Sunday and on 17 March, seen on 19 March: late with half a cent, renewed and late, in time, at the limit of the deposit"""
    d.config(open_days=WEEK[:6],closed_dates=['2026-03-17']); a,b=d.member('Ada'),d.member('Bela',tier='staff'); i=d.item('Saw',copies=3,fee=125); l=d.lend(i,a); r=d.lend(i,a); d.renew(r); t=d.lend(d.item('Rope',fee=350),b); c=d.lend(d.item('Drill',fee=700,deposit=6000),a); d.at('2026-03-19')
    # 17 days without the 8th, 15th and 17th are 14; behind 9 March these are 8, behind 16 March 2.
    return {l:125*14+500,r:125*14+125,t:350*14,c:6000}
def returned_fees(d,want):
    """compares what was charged {loan: cents} on every surface; the server is stopped before and after"""
    got={l['id']:l['fee_cents'] for l in d.json('loan','list','--status','returned')}; eq(got,want,'loan list --json')
    for l,f in want.items(): eq(d.json('loan','show',l)['fee_cents'],f,'loan show --json'); eq(re.search(r'\nFee:\s*(\S+)',d.run('loan','show',l))[1],f'{f/100:.2f}','loan show')
    r=d.json('report','revenue'); eq((r['fee_cents'],sum(m['fee_cents'] for m in r['months'])),(sum(want.values()),)*2,'report revenue'); d.start(); eq({l['id']:l['fee_cents'] for l in d.api('GET','/loans?status=returned&limit=200',want=200).json['data']},want,'API loan list'); eq(d.api('GET','/reports/revenue').json['fee_cents'],sum(want.values()),'API report revenue'); d.stop()

# from: "is the same everywhere it is shown, sent or summed up, follows docs/fees.md", "closed days ... are not charged" (task.md), "The extra for all late days is computed in one sum" (docs/fees.md)
@check('T6 loan show and the loan in the API follow the rules')
def _(d): x=scene(d); same(loan_show(d,x),x)

# from: "is the same everywhere it is shown" (task.md), "`fee` in `#member-loans` is the fee so far" (docs/api.md)
@check('T6 the web member page follows the rules')
def _(d): x=scene(d); same(member_page(d,x),x)

# from: "is the same everywhere it is shown, sent or summed up" (task.md), "`fee_so_far`" (docs/api.md)
@check('T6 the overdue report follows the rules in every format')
def _(d): x=scene(d); eq(len(late(d)),3,'overdue loans'); same(overdue(d),{l:x[l] for l in late(d)})

# from: "summed up" (task.md), "`open_loans` and `open_fee_cents` describe the loans that are open now" (docs/api.md)
@check('T6 the revenue report sums up the open loans by the same rules')
def _(d): x=scene(d); same(revenue(d),sum(x.values()))

# from: "closed days (weekdays that are not open days, and closed dates) are not charged" (task.md)
@check('T6 weekdays that are not open days and closed dates are free')
def _(d):
    d.config(open_days=['mon','tue','wed','thu','fri'],closed_dates=['2026-03-04','2026-03-05','2026-03-08']); i=d.item('Saw',copies=9,fee=100); ls=[d.lend(i,d.member(f'M{n}',tier='plus')) for n in range(6)]
    for l,(on,f) in zip(ls,(('2026-03-03',100),('2026-03-05',100),('2026-03-06',200),('2026-03-08',200),('2026-03-09',300),('2026-03-16',800))): d.at(on); eq(d.give_back(l),f,f'returned on {on}')

# from: "not charged, neither in the normal nor in the late part" (task.md)
@check('T6 closed days are free in the late part, too, also after a renewal')
def _(d):
    d.config(open_days=WEEK[:5],loan_days={'basic':4},closed_dates=['2026-03-10']); i=d.item('Saw',copies=9,fee=125); ls=[d.lend(i,d.member(f'M{n}')) for n in range(5)]; r=d.lend(i,d.member('R')); eq(d.renew(r),'2026-03-11','due day after the renewal')
    for l,(on,f) in zip(ls,(('2026-03-06',500),('2026-03-08',500),('2026-03-09',687),('2026-03-10',687),('2026-03-11',875))): d.at(on); eq(d.give_back(l),f,f'returned on {on}')
    d.at('2026-03-16'); eq(d.give_back(r),125*9+187,'renewed, 9 days, 3 of them late')

# from: "A loan that would then cost nothing costs one day" (task.md)
@check('T6 a loan over closed days only costs one day')
def _(d):
    d.config(open_days=WEEK[:5]); i=d.item('Saw',copies=9,fee=350); d.at('2026-03-06'); a,b,c=[d.lend(i,d.member(x)) for x in('Ada','Bela','Carl')]; d.at('2026-03-07'); eq(d.give_back(a),350,'Friday to Saturday'); e=d.lend(i,d.member('Dora')); d.at('2026-03-08'); eq(cents(re.search(r'Fee so far:\s*(\S+)',d.run('loan','show',b))[1]),350,'shown on Sunday'); eq((d.give_back(b),d.give_back(e)),(350,350),'back on Sunday'); d.at('2026-03-09'); eq(d.give_back(c),350,'Friday to Monday')

# from: "The fee is never higher than the deposit. Items without a deposit have no limit" (docs/fees.md), "closed days ... are not charged" (task.md)
@check('T6 the deposit limits the fee that is left after the closed days')
def _(d):
    d.config(open_days=WEEK[:6]); i=d.item('Saw',copies=2,fee=300,deposit=2000); j=d.item('Rope',fee=300); a,b,c=d.lend(i,d.member('Ada')),d.lend(i,d.member('Bela')),d.lend(j,d.member('Carl')); d.at('2026-03-09'); eq(d.give_back(a),1800,'below the limit'); d.at('2026-05-04'); eq(d.give_back(b),2000,'above the limit'); eq(d.give_back(c),fee(300,0,day('2026-03-02'),day('2026-03-09'),day('2026-05-04'),lambda x:x.weekday()==6),'no deposit')

# from: "A member paid 14.00 at the desk after the member page had said 12.50 the minute before", "the same everywhere it is shown, sent or summed up" (task.md), "`loan.returned` | `fee_cents`" (docs/api.md)
@check('T6 command line, API and web charge what the member page said; webhook, log and German page say the same')
def _(d):
    d.config(open_days=WEEK[:6]); r=d.receiver(); d.hook('books',r,['loan.returned']); i=d.item('Saw',copies=3,fee=125); a,b,c=ls=[d.lend(i,d.member(x)) for x in('Ada','Bela','Carl')]; [d.renew(l) for l in ls]; d.at('2026-03-19'); page=member_page(d,ls)['web member page']; f=page[a]; eq(page,{l:f for l in ls},'three equal loans on the member pages')
    has(d.run('return',a),f'fee {f/100:.2f}','return on the command line'); d.start(); w=browser(d,'de'); eq(d.api('POST',f'/loans/{b}/return',want=200).json['fee_cents'],f,'API'); n=w.post('/loans/return',{'loan_id':c}); has(n.dom.one(cls='notice').text(),f'{f/100:.2f}'.replace('.',','),'notice in German')
    wait(lambda:len({j['id'] for j in r.events()})>1,msg='no webhooks'); eq({e['data']['id']:e['data']['fee_cents'] for e in r.events()},{b:f,c:f},'webhook data'); eq({e['loan_id']:e['changes'].get('fee_cents') for e in log(d,'items',i) if e['type']=='loan.returned'},{l:f for l in ls},'log'); d.stop(); returned_fees(d,{l:f for l in ls}); eq(f,125*15+187,'the fee itself')

# from: "Loans returned before this change keep the fee that was charged then", "closed days ... are not charged" (task.md), "Data directories of every earlier version can be used as they are" (README.md)
@check('T6 the library of version 0.9: returned loans keep their fee, the open ones follow the new rule, verify is content')
def _(d):
    old_library(d,'0.9'); d.config(hooks=None); d.at('2025-11-27'); was={'L-00001':6000,'L-00002':1050,'L-00003':9000}; closed=lambda x:x.weekday() not in(1,3,5); lent,on=day('2025-11-06'),day('2025-11-27'); returned_fees(d,was); want={'L-00004':fee(350,6000,lent,day('2025-11-13'),on,closed),'L-00005':fee(150,2500,lent,day('2025-11-20'),on,closed)}; same(loan_show(d,want),want); same(revenue(d),sum(want.values())); has(d.run('verify'),'ok','verify'); d.run('compact'); returned_fees(d,was); has(d.run('verify'),'ok','verify after compact')

# from: "The fee of a loan is settled when the item comes back" (docs/fees.md), "closed dates ... are not charged" (task.md)
@check('T6 a closed date that is entered later does not change the fee of a loan that is back')
def _(d):
    d.config(open_days=WEEK[:6]); i=d.item('Saw',copies=2,fee=200); a,b=d.lend(i,d.member('Ada')),d.lend(i,d.member('Bela')); d.at('2026-03-10'); eq(d.give_back(a),1500,'7 days, one of them late'); d.config(closed_dates=['2026-03-05','2026-03-06']); returned_fees(d,{a:1500}); d.run('compact'); returned_fees(d,{a:1500}); has(d.run('verify'),'ok','verify'); eq(d.json('loan','show',b)['fee_so_far_cents'],1100,'the open loan')

# from: "The fee per day is the one the item has at the return" (docs/fees.md), "is the same everywhere it is shown, sent or summed up" (task.md)
@check('T6 after a change of price and deposit every place shows the new fee')
def _(d):
    x=scene(d); d.run('item','edit','I-0001','--fee','2.35','--deposit','36'); d.run('item','edit','I-0003','--deposit','0'); l,r,t,c=x; everywhere(d,{l:min(3600,235*14+940),r:min(3600,235*14+235),t:350*14,c:700*14+2800}); eq(d.give_back(r),3525,'charged')

# from: "is the same everywhere it is shown, sent or summed up" (task.md)
@check('T6 many different loans: every fee and every sum is right, also after compact',timeout=120)
def _(d):
    rnd=random.Random(6); days=['2026-03-19','2026-03-20','2026-04-03','2026-04-06']; d.config(open_days=['tue','wed','thu','sat'],closed_dates=days,max_loans={'staff':50,'plus':50,'basic':50}); closed=lambda x:x.weekday() in(0,4,6) or str(x) in days
    d.many_items([dict(name=f'Item {n}',copies=1,daily_fee=f'{(f:=rnd.choice([5,75,125,333,999]))//100}.{f%100:02}',deposit=rnd.choice(['0','15.00','60'])) for n in range(16)]); its={i['id']:i for i in d.json('item','list')}; ms=[d.member(t,tier=t) for t in('basic','plus','staff')]; lent={}; d.start()
    for n,i in enumerate(its): d.at(str(day('2026-03-03')+dt.timedelta(n//4))); l=d.lend(i,ms[n%3]); lent[l]=(i,d.now.date())
    for l in list(lent)[::3]: d.renew(l)
    d.at('2026-04-09'); due={l['id']:day(l['due_on']) for l in d.api('GET','/loans?limit=200').json['data']}; want=lambda on:{l:fee(its[i]['daily_fee_cents'],its[i]['deposit_cents'],a,due[l],day(on),closed) for l,(i,a) in lent.items()}
    x=want('2026-04-09'); everywhere(d,x); back=list(lent)[::2]; eq({l:d.give_back(l) for l in back},{l:x[l] for l in back},'charged'); d.at('2026-04-14'); returned_fees(d,{l:x[l] for l in back}); d.compact(); [lent.pop(l) for l in back]; everywhere(d,want('2026-04-14'))

# from: "The hour does not matter, only the calendar day at the library" (docs/fees.md), "closed days ... are not charged" (task.md)
@check('T6 closed days are calendar days at the library: midnight, New York, the change of the clocks')
def _(d):
    d.config(open_days=WEEK[:6]); i=d.item('Saw',copies=9,fee=100); d.at('2026-03-05 00:30'); ls=[d.lend(i,d.member(x)) for x in('Ada','Bela','Carl')]
    for l,(on,f) in zip(ls,(('2026-03-07 00:10',200),('2026-03-08 00:30',200),('2026-03-09 00:30',300))): d.at(on); eq(d.give_back(l),f,f'Berlin, from Thursday 00:30 to {on}')
    m=d.member('Max')
    for a,b,f in(('2026-03-27 23:30','2026-03-30 00:15',200),('2026-10-24 00:15','2026-10-27 23:30',200)): d.at(a); l=d.lend(i,m); d.at(b); eq(d.give_back(l),f,f'{a} to {b}')
    d.config(timezone='America/New_York'); d.at('2026-11-20 21:30'); ls=[d.lend(i,d.member(x)) for x in('Dora','Emil','Fay')]
    for l,(on,f) in zip(ls,(('2026-11-21 22:00',100),('2026-11-22 21:00',100),('2026-11-23 20:30',200))): d.at(on); eq(d.give_back(l),f,f'New York, from Friday 21:30 to {on}')

# --- all: where the tasks meet. These need several tasks to be done.
def crowd(d,copies=1,fee=100,name='Ada Brandt'):
    """a lent item, its borrower, and a member with full contact data -> item, loan, borrower, that member; the server is not running"""
    i=d.item('Floor sander',copies=copies,fee=fee,category='Floors'); b=d.member('Bodo Borrower',tier='staff'); m=d.member(name,tier='staff',email='ada.brandt@example.org',phone='030 5550101'); return i,d.lend(i,b),b,m
WHO=('Brandt','ada.brandt','5550101')
def everything(d,*ids_):
    """what the API says about all records, with the running server"""
    g=lambda p:d.api('GET',p,want=200).json; its=[x['id'] for x in g('/items?retired=all&limit=200')['data']]; ms=[x['id'] for x in g('/members?forgotten=all&limit=200')['data']]
    return {'items':g('/items?retired=all&limit=200'),'members':g('/members?forgotten=all&limit=200'),'loans':g('/loans?limit=200'),'reservations':{i:g(f'/items/{i}/reservations')['reservations'] for i in its},'logs':{x:g(f'/{k}/{x}/log?limit=200') for k,l in(('items',its),('members',ms)) for x in l},'revenue':g('/reports/revenue'),'usage':g('/reports/usage')}
def compare(a,b,when):
    for k in a: eq(b[k],a[k],f'{k} {when}')

# from: "The role `read` does not get them ... This holds for every answer that is about a member or names one, in JSON and in CSV" (docs/api.md), "`GET /api/v1/items/{id}/reservations`" (task.md)
@check('all the role read sees no full name and no contact data anywhere, with every feature in use')
def _(d):
    i,l,b,m=crowd(d); j=d.item('Rake'); d.start(); a=ask(d,'k',j,m); reserve(d,i,m); d.at('2026-04-10'); r=short(d,i); eq(r,waiting(m),'reservation'); again(d,ask(d,'k2',d.item('Hoe'),d.member('Zoe')),'k2','I-0003','M-0003','a key')
    for p in('/items',f'/items/{i}',f'/items/{i}/log',f'/items/{i}/reservations','/members',f'/members/{m}',f'/members/{m}/log','/loans',f'/loans/{a.json["id"]}','/reports/overdue','/reports/overdue?format=csv','/reports/revenue','/reports/usage'): t=d.api('GET',p,role='read',want=200).text; eq([w for w in(*WHO,'Bodo Borrower') if w in t],[],f'GET {p}')

# from: "`member forget <member>` | Erases name, email address and phone number everywhere in the data directory" (README.md), "A file or an event that holds personal data needs its place in these steps" (docs/journal.md)
@check('all a forgotten member is nowhere: remembered answer, waiting webhooks, finished reservation, snapshot, pages')
def _(d):
    r=d.receiver(status=500); i,l,b,m=crowd(d); d.hook('books',r); d.run('compact'); d.start(); reserve(d,i,m); d.give_back(l); a=ask(d,'k',i,m); reserve(d,i,b); eq(short(d,i),waiting(b),'reservations'); d.member('Ada Brandt',email='second@example.org'); d.stop(); d.run('member','forget','M-0003'); d.start(); d.give_back(a.json['id']); d.api('POST',f'/members/{m}/forget',role='admin',want=200)
    wait(lambda:not traces(d,*WHO),5,'personal data is still in the data directory'); again_=forgotten_repeat(d,a,'k',i,m,'the repeat'); w=d.web(); seen=json.dumps(everything(d),ensure_ascii=False)+again_.text+''.join(w.get(p).text for p in(f'/items/{i}',f'/members/{m}','/members','/loans')); eq([x for x in WHO if x in seen],[],'answers and pages'); d.compact(); eq(traces(d,*WHO),[],'files after compact'); r.status=200; d.later(minutes=10); wait(lambda:r.events('member.forgotten') or d.later(minutes=10),30,every=.3,msg='webhooks'); d.stop(); has(d.run('verify'),'ok','verify')

# from: "If the program is stopped in between, the next command that opens the directory finds the event and finishes the remaining steps" (docs/journal.md)
@check('all forgetting is stopped after its first step: the next command finishes it in every file')
def _(d):
    r=d.receiver(status=500); d.hook('books',r); d.start(); m=d.member('Ada Brandt',tier='staff',email='ada.brandt@example.org',phone='030 5550101'); i=d.item('Floor sander'); b=d.member('Bodo'); a=ask(d,'k',i,m); reserve(d,i,b); d.give_back(a.json['id']); wait(lambda:r.got,msg='no webhook'); d.kill(); stopped_forget(d,m); eq(traces(d,*WHO),[],'files with personal data'); has(d.run('verify'),'ok','verify'); d.start(); eq(short(d,i),ready(b),'the reservation of the other member'); forgotten_repeat(d,a,'k',i,m,'the repeat')

# from: "A member who may no longer borrow does not keep anybody waiting" (task.md), "The record cannot be used any more after that" (README.md)
@check('all a member who is forgotten keeps nobody waiting')
def _(d):
    # To refuse while there is a reservation is accepted, too: then it must work after cancelling.
    i,l,b,m=crowd(d); n=d.member('Nina'); d.start(); reserve(d,i,m); reserve(d,i,n); d.give_back(l); eq(short(d,i),ready(m)+waiting(n),'before'); r=d.api('POST',f'/members/{m}/forget',role='admin')
    if r.status==409: cancel(d,rows(d,i)[0]['id']); r=d.api('POST',f'/members/{m}/forget',role='admin')
    eq(r.status,200,'forget'); becomes(d,i,ready(n),'after forgetting the one with the hold'); eq(traces(d,*WHO),[],'files'); d.lend(i,n); d.stop(); has(d.run('verify'),'ok','verify')

# from: "Every kind of record has its checks there, against each kind it refers to" (docs/journal.md), "one line per problem that names the record, and exits with 1" (README.md)
@check('all verify notices a reservation of a member who does not exist')
def _(d):
    i,l,b,m=crowd(d); d.start(); r=reserve(d,i,m).json['id']; d.stop(); d.run('compact'); has(d.run('verify'),'ok','verify before')
    if damage(d,m,'M-0099',('members','loans','log')): x=d.cli('verify'); eq(x.code,1,f'exit code of verify after the damage ({(x.out+x.err).strip()[:200]!r})'); ok(r in x.out+x.err or 'M-0099' in x.out+x.err,f'the record is not named: {(x.out+x.err)[:300]!r}')

# from: "against each kind it refers to or is counted in" (docs/journal.md), "Several copies hold for several members" (task.md)
@check('all verify notices more held copies than there are')
def _(d):
    i,l,b,m=crowd(d,copies=2); k=d.lend(i,b); n=d.member('Nina'); d.start(); reserve(d,i,m); reserve(d,i,n); d.give_back(l); d.give_back(k); eq(short(d,i),ready(m,n),'both held'); d.stop(); d.run('compact'); has(d.run('verify'),'ok','verify before'); s=json.load(open(d.path('snapshot.json'))); it=[x for x in s['items'] if x['id']==i][0]; it['copies']=1; json.dump(s,open(d.path('snapshot.json'),'w'),ensure_ascii=False)
    x=d.cli('verify'); eq(x.code,1,f'exit code of verify with 2 holds and 1 copy ({(x.out+x.err).strip()[:200]!r})'); ok(re.search(rf'{i}|R-000\d',x.out+x.err),'no record is named')

# from: "Moves the journal into a snapshot" (README.md), "what it adds to the state must be there after `compact`, and in the log of the item and the member it concerns" (docs/journal.md)
@check('all items, reservations, logs, fees and keys are the same after kill -9 and compact')
def _(d):
    d.config(open_days=WEEK[:6]); i,l,b,m=crowd(d,copies=2); k=d.lend(i,b); n,o,p=[d.member(x) for x in('Nina','Olga','Paul')]; ups(d,'id,name,daily_fee\nI-0001,Big sander,1.25\n,Hoe,1\n'); d.start(); j='I-0002'; a=ask(d,'k',j,o)
    ids_=[reserve(d,i,x).json['id'] for x in(m,n,o,p)]; cancel(d,ids_[1]); d.later(hours=30); d.give_back(l); d.later(hours=50); becomes(d,i,ready(o)+waiting(p),'before'); again(d,ask(d,'k3',d.item('Axe'),n),'k3','I-0003',n,'a key'); x=everything(d); d.restart(hard=True); compare(x,everything(d),'after kill -9'); d.compact(); compare(x,everything(d),'after compact'); d.compact(); compare(x,everything(d),'after the second compact'); r=ask(d,'k3','I-0003',n,want=None); eq(replayed(r),'true','the key'); d.later(hours=49); becomes(d,i,ready(p),'the hold goes on running'); q_=reserve(d,i,n).json['id']; ok(q_ not in ids_,f'{q_} was used before'); d.stop(); has(d.run('verify'),'ok','verify')

# from: "When a copy becomes free in any other way" / "`copies`" (task.md, tasks 3 and 4)
@check('all the inventory import raises the number of copies: they are held for those who wait')
def _(d):
    i,l,b,m=crowd(d); n,s=d.member('Nina'),d.member('Someone'); d.run('reserve',i,m); d.run('reserve',i,n); summary(ups(d,'id,copies\nI-0001,2\n'),0,1,0); eq((cli_short(d,i),show(d,i,'available')),(ready(m)+waiting(n),(0,)),'one more copy'); d.run('lend',i,s,code=4); summary(ups(d,'id,copies\nI-0001,4\n'),0,1,0); eq((cli_short(d,i),show(d,i,'available')),(ready(m,n),(1,)),'two more copies'); has(d.run('verify'),'ok','verify')

# from: "`copies` cannot go below the number of copies that are lent out or held for somebody", "all mistakes are printed, each with the line ... and the column" (task.md)
@check('all the import cannot take away a copy that is held for somebody')
def _(d):
    i,l,b,m=crowd(d,copies=3); k=d.lend(i,b); d.lend(i,b); d.run('reserve',i,m); d.run('return',k); eq(cli_short(d,i),ready(m),'the hold'); a=(state(d),cli_short(d,i)); r=ups(d,'id,name,copies\n,Axe,1\nI-0001,Floor sander,2\n',code=1); named(r,3,'copies'); named(ups(d,'id,name,copies\n,Axe,1\nI-0001,Floor sander,2\n','--dry-run',code=1),3,'copies'); eq((state(d),cli_short(d,i)),a,'state'); d.run('return',l); summary(ups(d,'id,name,copies\nI-0001,Floor sander,2\n'),0,1,0); eq((cli_short(d,i),show(d,i,'available')),(ready(m),(0,)),'one lent, one held, two copies')

# from: "All or nothing ... whatever happens while it runs", "The same happens when a copy becomes free in any other way" (task.md)
@check('all an import that brings copies for two waiting lists is stopped anywhere: nothing or everything',timeout=120)
def _(d):
    i,l,b,m=crowd(d); j=d.item('Ladder'); d.lend(j,b); n=d.member('Nina'); d.run('reserve',i,m); d.run('reserve',j,n)
    def look():
        d.start(); x=lambda:([(y['name'],y['copies'],y['available']) for y in d.api('GET','/items').json['data']],short(d,i),short(d,j)); want=([('Floor sander',1,0),('Ladder',1,0)],waiting(m),waiting(n)),([('Floor sander',2,0),('Ladder',2,0),('Axe',1,1)],ready(m),ready(n)); end=time.time()+6
        while (y:=x()) not in want and time.time()<end: time.sleep(.1)
        d.kill(); return y
    cut_journal(d,lambda:ups(d,'id,name,copies\nI-0001,Floor sander,2\n,Axe,1\nI-0002,Ladder,2\n'),look,'import',most=10)

# from: "`available` (value `1`: only items that could be lent out at this moment)", "A held copy is not available, wherever availability is shown or used", "becomes `expired` by itself" (task.md)
@check('all the web filter leaves out held copies, and shows them again when the hold has run out')
def _(d):
    i,l,b,m=crowd(d); d.item('Rake',category='Garden'); d.start(); w=d.web(); see=lambda:names(w.page(q(available=1))); eq(see(),['Rake'],'lent'); reserve(d,i,m); d.give_back(l); eq((see(),names(w.page(q(available=1,category='Floors')))),(['Rake'],[]),'held'); d.later(hours=48,minutes=1); w=d.web(); wait(lambda:see()==['Floor sander','Rake'],12,'the item is not in the list after the hold ran out'); d.lend(i,b); eq(see(),['Rake'],'lent again')

# from: "A refused request is not remembered: the same key may succeed later", "anybody else is refused with `held_for_reservation`" (task.md)
@check('all a key that was refused because of a hold succeeds once the copy is free for that member')
def _(d):
    i,l,b,m=crowd(d); n=d.member('Nina'); d.start(); reserve(d,i,m); reserve(d,i,n); d.give_back(l); r=ask(d,'k',i,n,want=None); eq((r.status,r.code()),(409,'held_for_reservation'),'while it is held for somebody else'); cancel(d,rows(d,i)[0]['id']); a=ask(d,'k',i,n); eq((replayed(a),rows(d,i)),(None,[]),'after the first one cancelled'); again(d,a,'k',i,n,'the repeat'); d.restart(hard=True); again(d,a,'k',i,n,'after kill -9'); eq(loans(d),2,'loans')

# from: "gets the status and body of the first answer ... and nothing else happens", "Lending it to that member makes the reservation `fulfilled`" (task.md)
@check('all a late repeat of an old request does not use up a new reservation')
def _(d):
    i,l,b,m=crowd(d); d.start(); reserve(d,i,m); d.give_back(l); a=ask(d,'k',i,m); reserve(d,i,b); d.give_back(a.json['id']); k=d.lend(i,b); reserve(d,i,m); d.give_back(k); eq(short(d,i),ready(m),'the second reservation'); s=seq(d); again(d,a,'k',i,m,'the repeat'); eq((short(d,i),seq(d),d.api('GET','/loans?status=open').json['total']),(ready(m),s,0),'reservation, last event, open loans'); d.lend(i,m)

# from: "never creates a second loan", "Lending it to that member makes the reservation `fulfilled`" (task.md), "A change is confirmed to the user after its line has been synced to the disk" (docs/journal.md)
@check('all stopped while a held copy is lent with a key: one loan, no hold left, the repeat names the loan')
def _(d):
    i,l,b,m=crowd(d); d.start(); reserve(d,i,m); d.give_back(l); d.kill(); old=files(d); d.start(); a=ask(d,'k',i,m); d.kill(); new=files(d); j,k=old['journal.jsonl'],new['journal.jsonl']; ends=[len(j)+x.end() for x in re.finditer(rb'\n',k[len(j):])]; cut=k.startswith(j) and {**old,'journal.jsonl':b''}=={**new,'journal.jsonl':b''}
    if not cut: not_tested()     # other files were written as well: only the end is looked at
    for c in ends[:-1] if cut else []: put_back(d,{**new,'journal.jsonl':k[:c]}); d.start(); x=ask(d,'k',i,m,want=None); eq((x.status,x.json.get('id'),loans(d)),(201,a.json['id'],2),f'{ends.index(c)+1} of {len(ends)} lines: answer and loans'); becomes(d,i,[],'reservations'); again(d,x,'k',i,m,'once more'); d.kill()
    put_back(d,new); d.start(); again(d,a,'k',i,m,'everything written'); eq(short(d,i),[],'reservations'); d.stop(); has(d.run('verify'),'ok','verify')

# from: "The event `reservation.ready` is sent once per reservation that becomes ready", "What the desk accepted is delivered in the end, also after a hard kill", "in the order they happened" (task.md)
@check('all reservation.ready arrives once and in order although the receiver was down and the program killed')
def _(d):
    r,g=d.receiver(status=500),d.receiver(); i,l,b,m=crowd(d); n=d.member('Nina'); d.hook('display',r,['reservation.ready','loan.*']); d.hook('door',g,['reservation.ready']); d.start(); x,y=reserve(d,i,m).json['id'],reserve(d,i,n).json['id']; d.give_back(l); wait(lambda:g.got,msg='no webhook'); quiet(d,g,r); d.restart(hard=True); d.later(hours=49); becomes(d,i,ready(n),'the next one'); wait(lambda:len(g.got)>1,12,'no second webhook'); quiet(d,g,r); d.restart(hard=True); time.sleep(.7); eq([j['data']['id'] for j in g.events()],[x,y],'the receiver that was up'); k=len(r.got); r.status=200
    wait(lambda:len(r.events('reservation.ready'))>1 and y in [j['data']['id'] for j in r.events()[k:]] or d.later(minutes=10),30,every=.3,msg='no webhook after the receiver was back'); quiet(d,r); z=[(j['type'],j['data']['id']) for j in r.events()[k:]]; want=[('loan.returned',l),('reservation.ready',x),('reservation.ready',y)]; eq(z,[e for e in want if e in z],'order and number'); eq(z[-1],want[-1],'the last one')

# from: "The desk never waits for a receiver" (task.md)
@check('all a hanging receiver holds up neither reserving nor passing on a copy')
def _(d):
    d.config(hook_timeout='30s'); h=d.receiver(hang=True); d.hook('display',h); i,l,b,m=crowd(d); n=d.member('Nina'); d.start(); call=lambda what,*a,**k:quick(what,lambda:d.api(*a,timeout=12,**k)).status; eq([call('reserving','POST',f'/items/{i}/reservations',{'member_id':x}) for x in(m,n)],[201,201],'reserving'); eq(call('returning','POST',f'/loans/{l}/return'),200,'returning'); wait(lambda:h.got,msg='no webhook'); t=time.time(); d.later(hours=49); becomes(d,i,ready(n),'the hold ran out',15); eq((call('cancelling','DELETE',f'/reservations/{rows(d,i)[0]["id"]}'),available(d,i)),(204,1),'cancelling')

# from: "The fee of a loan ... is the same everywhere it is shown", "a known id updates the item", "closed days ... are not charged" (task.md), "The fee per day is the one the item has at the return" (docs/fees.md)
@check('all prices from the spreadsheet: every place shows the same new fee, without the closed days')
def _(d): x=scene(d); summary(ups(d,'id;daily_fee;deposit\r\nI-0001;2,35;36\r\nI-0002;3,50;0\r\nI-0003;7;\r\n'),0,2,1); l,r,t,c=x; everywhere(d,{l:min(3600,235*14+940),r:235*14+235,t:350*14,c:700*14+2800})

# from: "Every kind of change has an event of its own, and there is no change without one. `toolshed hooks events` prints this table" (docs/api.md), "All types and their fields are in api.md" (docs/journal.md)
@check('all whatever is sent or stands in the journal is in the list of events, with its fields')
def _(d):
    r=d.receiver(); d.hook('all',r); i,l,b,m=crowd(d); ups(d,'id,name,copies\nI-0001,Big sander,1\n,Hoe,2\n'); d.start(); j=reserve(d,i,m).json['id']; k=reserve(d,i,d.member('Nina')).json['id']; cancel(d,k); d.give_back(l); a=ask(d,'k',i,m); again(d,a,'k',i,m,'a key'); d.give_back(a.json['id']); reserve(d,'I-0002',b,want=409); d.later(hours=25); time.sleep(.5); quiet(d,r); d.stop(); c=catalogue(d); sent=r.events(); ok({'loan.lent','loan.returned','reservation.ready'}<={e['type'] for e in sent},f'webhooks: {sorted({e["type"] for e in sent})}')
    for where,l_ in(('webhook',sent),('journal',d.journal())):
        for e in l_: ok(e.get('type') in c,f'{where}: {e.get("type")} is not in the list')
        for e in l_ if where=='webhook' else []: eq(sorted(set(e['data'])-set(c[e['type']])),[],f'{where}: fields of {e["type"]} that the list does not name')
    ok(all(e.get('by') for e in d.journal()),'an event in the journal does not say who it was')

# from: "Data directories of every earlier version can be used as they are; nothing has to be converted" (README.md), "Old journals must always load" (docs/journal.md)
@check('all the library of version 0.6 can do everything new, and loses nothing by it')
def _(d):
    old_library(d,'0.6'); d.config(open_days=WEEK[:5]); old={l['id']:l['fee_cents'] for l in d.json('loan','list','--status','returned')}; eq(old,{'L-00001':4500,'L-00002':5600,'L-00003':5400},'fees'); d.run('return','L-00004'); l=d.lend('I-0002','M-0002'); d.run('reserve','I-0002','M-0001'); summary(ups(d,'id,name,copies\nI-0001,Hedge trimmer,2\nI-0002,Tile cutter,2\n,Axe,1\n'),1,1,1); d.start(); eq(short(d,'I-0002'),ready('M-0001'),'the hold'); a=ask(d,'k','I-0002','M-0001'); again(d,a,'k','I-0002','M-0001','a key'); eq([e['by'] for e in log(d,'items','I-0002')][:3],['']*3,'old entries of the log'); d.compact(); again(d,a,'k','I-0002','M-0001','after compact'); d.stop(); has(d.run('verify'),'ok','verify'); eq({x['id']:x['fee_cents'] for x in d.json('loan','list','--status','returned') if x['id'] in old},old,'fees of the old loans')

# from: "Data directories of every earlier version can be used as they are" (README.md), "`outbox.json` | webhook deliveries that are still to be made" (docs/journal.md), "What the desk accepted is delivered in the end" (task.md)
@check('all the library of version 0.9 with its outbox: waiting list, forgetting and webhooks work together')
def _(d):
    old_library(d,'0.9'); r=d.receiver(status=500); d.config(hooks=[{**d.cfg['hooks'][0],'url':r.url,'events':['*']}]); d.at('2025-11-18'); d.start(); wait(lambda:r.got,msg='no try of the old deliveries'); x=reserve(d,'I-0002','M-0004',want=409); eq(x.code(),'copy_available','free item'); a=ask(d,'k','I-0002','M-0001'); z=reserve(d,'I-0002','M-0004').json['id']; d.kill(); f=d.cli('member','forget','M-0004')
    if f.code==4: d.run('reservation','cancel',z); d.run('member','forget','M-0004')
    eq(traces(d,'Dario','5550104'),[],'files with personal data'); has(d.run('verify'),'ok','verify'); n=len(r.got); r.status=200; d.start(); d.give_back(a.json['id']); wait(lambda:a.json['id'] in [j['data']['id'] for j in r.events('loan.returned')] or d.later(minutes=10),30,every=.3,msg='the newest event did not arrive'); s=seqs(r)[n:]; eq((s[:2],s),([20,21],sorted(set(s))),'order'); eq([w for w in('Dario','5550104') if any(w in h[':body'].decode() for _,h,_ in r.got[n:])],[],'sent after forgetting'); eq(available(d,'I-0002'),1,'the item is free')

# from: "The web item page shows the open reservations" (task.md), "No page contains a text of its own" (docs/conventions.md), "Day | `2026-03-09` | `09.03.2026`" (docs/api.md)
@check('all the reservations on the item page are in German for a German browser, dates included')
def _(d):
    i,l,b,m=crowd(d); d.start(); reserve(d,i,m); n=d.member('Nina'); reserve(d,i,n); d.give_back(l); p,g=[browser(d,x).page(f'/items/{i}') for x in('en','de')]; e,h=[x.one('table',id='reservations') for x in(p,g)]; head=lambda t:' '.join(c.text() for c in t.all('th')); translated(head(e),head(h),'titles of the columns'); eq([x['data-id'] for x in table(p,'reservations')],[x['data-id'] for x in table(g,'reservations')],'rows')
    t=h.text(); ok(not re.search(r'\d{4}-\d\d-\d\d',t),f'a date that is not German: {t!r}'); ok(not re.search(r'\d\dT\d\d:|\d{4}-\d\d-\d\d \d\d:\d\d:\d\d|\+0\d00',e.text()),f'a raw time: {e.text()!r}'); ok(not re.search(r'\b(ready|waiting)\b',t),f'a word that is not German: {t!r}')
    [cancel(d,x['id']) for x in rows(d,i)]; p,g=[browser(d,x).page(f'/items/{i}') for x in('en','de')]; a,b_=[[x.text() for x in y.all('p',cls='empty')] for y in(p,g)]; ok(a and len(a)==len(b_),'p.empty'); [translated(x,y,'the sentence') for x,y in zip(a,b_)]

# from: "anybody else is refused with `held_for_reservation`" (task.md), "An error code of the desk has its text there as `error.<code>`" (docs/conventions.md)
@check('all the refusal of a held copy is a sentence in the language of the page')
def _(d):
    i,l,b,m=crowd(d); n=d.member('Nina'); d.start(); reserve(d,i,m); d.give_back(l); e,g=[browser(d,x).post('/loans/lend',{'item_id':i,'member_id':n}).dom.one('p',cls='error') for x in('en','de')]; eq([x.get('data-code') for x in(e,g)],['held_for_reservation']*2,'data-code'); translated(e.text(),g.text(),'the refusal'); ok('held_for_reservation' not in e.text()+g.text(),'the code is shown instead of a text')

# from: "only that member can borrow it, whatever way it is lent", "never creates a second loan", "Cancelling a ready reservation passes the copy on at once" (task.md)
@check('all return, lend with keys and cancel at the same moment never hand out a held copy or lend twice',timeout=120)
def _(d):
    i=d.item('Floor sander',copies=2); s=[d.member(f'Thief {k}',tier='staff') for k in range(4)]; w=[d.member(f'W {k}',tier='staff') for k in range(3)]; d.start(); held=lambda:[m for m,st,_ in short(d,i) if st=='ready']; out=lambda:[x['member_id'] for x in d.api('GET',f'/loans?status=open&item={i}').json['data']]
    for n in range(6):
        ls=[d.lend(i,m) for m in s[:2]]; [reserve(d,i,m) for m in w]; rs=together([lambda l=l:d.give_back(l) for l in ls]+[lambda m=m:ask(d,f'{n}-{m}',i,m,want=None) for m in s[2:]+w[2:]]); got=[r for r in rs[2:] if getattr(r,'status',0)!=409]; ok(not got,f'round {n}: a loan to somebody else was answered with {[getattr(r,"status",r) for r in got]}'); eq((held(),out()),(w[:2],[]),f'round {n}: holds and loans')
        a=rows(d,i)[0]['id']; rs=together([lambda:cancel(d,a,want=None)]+[lambda:ask(d,f'{n}-x',i,w[1],want=None)]*4+[lambda:ask(d,f'{n}-y',i,s[0],want=None)]); bad=[x for x in rs if isinstance(x,Exception)]; ok(not bad,f'{bad[:1]}'); eq((sorted({(x.status,x.json.get('id')) for x in rs[1:5]})[0][0],len({x.json.get('id') for x in rs[1:5]}),rs[5].status),(201,1,409),f'round {n}: repeats of one request, a stranger'); eq((out(),held(),available(d,i)),([w[1]],[w[2]],0),f'round {n}: loans, holds, available copies')
        for r in rows(d,i): cancel(d,r['id'])
        [d.give_back(x['id']) for x in d.api('GET',f'/loans?status=open&item={i}').json['data']]; eq((rows(d,i),available(d,i)),([],2),f'round {n}: at the end')

# from: "sometimes after the nightly restart", "After 24 hours a key is forgotten", "A hold that is not used in time becomes `expired` by itself" (task.md)
@check('all three days off: holds have moved on, old keys are gone, nothing is sent twice')
def _(d):
    r=d.receiver(); d.hook('door',r,['reservation.ready']); i,l,b,m=crowd(d); n=d.member('Nina'); j=d.item('Rake'); d.start(); a=ask(d,'monday-key',j,b); d.give_back(a.json['id']); reserve(d,i,m); reserve(d,i,n); d.give_back(l); wait(lambda:r.got,msg='no webhook'); quiet(d,r); d.kill(); d.later(hours=72); d.start(); becomes(d,i,ready(n),'after three days'); wait(lambda:len({x['id'] for x in r.events()})>1,12,'no webhook for the next one'); wait(lambda:not traces(d,'monday-key') or d.later(minutes=30),20,'the old key is still in the data directory',every=.3); x=ask(d,'monday-key',i,m,want=None); eq((x.status,x.code()),(409,'held_for_reservation'),'the old key with another content'); y=ask(d,'monday-key',i,n); eq((replayed(y),rows(d,i)),(None,[]),'the one it is held for'); d.restart(); time.sleep(.7); eq(sorted(x['data']['id'] for x in r.events()),['R-0001','R-0002'],'webhooks')

# from: "print the same fields and values as the API, from the same types" (docs/conventions.md), "`item log`", "`member log`" (README.md)
@check('all command line and API give the same JSON for items, loans, reservations and logs')
def _(d):
    d.config(open_days=WEEK[:5]); i,l,b,m=crowd(d,copies=2,fee=125); n=d.member('Nina'); ups(d,'id,name,notes\nI-0001,Big sander,loud\n,Hoe,\n'); d.start(); k=d.lend(i,b); reserve(d,i,m); reserve(d,i,n); d.give_back(k); a=ask(d,'k','I-0002',n); wait(lambda:rows(d,i)==[] or d.later(hours=25),20,'the holds did not run out',every=.4); reserve(d,'I-0002',b); x=everything(d); y=d.api('GET',f'/loans/{l}').json; d.stop()
    eq(d.json('item','list','--all'),x['items']['data'],'items'); eq(d.json('loan','list'),x['loans']['data'],'loans'); eq(d.json('loan','show',l),y,'loan'); eq(opened(d.json('reservation','list')),x['reservations']['I-0002'],'reservations'); eq((d.json('item','log',i),d.json('member','log',m),d.json('member','log',n)),(x['logs'][i]['data'],x['logs'][m]['data'],x['logs'][n]['data']),'logs'); ok(len([e for e in x['logs'][m]['data'] if e['type'].startswith('reservation.')])>2,'the log of a member who reserved, got a hold and let it run out')
if __name__=="__main__": main()
