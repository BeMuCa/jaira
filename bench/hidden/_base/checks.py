"""Old functions that every solution of every task must still have. Green on base/. Nothing here may touch what a task changes:
fees only with all days open, no stdout of an import, no fee of open loans, no web availability after a change (D1), no count after a failed import (D4)."""
from bench import *

# from: "Prints `created <file>` and `admin token: <token>`. Fails if there is a `config.json` already." / "Exit codes" (README.md)
@check('init, exit codes and one process per data directory')
def _(d):
    os.remove(d.path('config.json'))
    r=d.run('init','--name','Shed A'); has(r,'created ','init'); tok=re.search(r'admin token: (\S+)',r)[1]
    eq(d.cli('init').code,1,'second init')
    d.cfg=json.load(open(d.path('config.json'))); eq(d.cfg['name'],'Shed A','name'); d.config(listen='127.0.0.1:0')
    eq(d.cli('fly').code,2,'unknown command'); eq(d.cli('item','list','--nonsense').code,2,'unknown flag'); eq(d.cli('item','show','I-0099').code,1,'unknown item')
    i=d.item('Saw'); m=d.member('Ada'); d.run('lend',i,m); eq(d.cli('lend',i,m).code,4,'no copy left')
    d.start(); eq(d.cli('item','list').code,3,'while serve is running')
    eq(d.api('GET','/items',token=tok).status,200,'admin token of init'); eq(d.stop(),0,'exit code after SIGTERM'); d.run('item','list')

# from: "### Items" (README.md)
@check('items on the command line: add, show, edit, list, retire')
def _(d):
    out=d.run('item','add','Hand saw','--category','Wood & Co','--tags','saw,wood','--copies','3','--fee','1,25','--deposit','60','--notes','sharp'); eq(out.strip(),'I-0001 Hand saw','item add')
    i=d.json('item','show','i-1')
    eq([i[k] for k in('id','name','category','tags','copies','daily_fee_cents','deposit_cents','notes','retired','out','available')],['I-0001','Hand saw','Wood & Co',['saw','wood'],3,125,6000,'sharp',False,0,3],'item show')
    d.run('item','edit','I-0001','--copies','2','--fee','2'); i=d.json('item','show','I-0001'); eq((i['copies'],i['daily_fee_cents'],i['name'],i['notes']),(2,200,'Hand saw','sharp'),'after the edit')
    d.item('Ladder 10',fee=300); d.item('Ladder 2',fee=50)
    names=lambda *a:[x['name'] for x in d.json('item','list',*a)]
    eq(names('--sort','name'),['Hand saw','Ladder 2','Ladder 10'],'sorted by name'); eq(names('--sort','-fee'),['Ladder 10','Hand saw','Ladder 2'],'sorted by fee'); eq(names('--search','LADDER'),['Ladder 10','Ladder 2'],'search')
    eq(names('--tag','wood'),['Hand saw'],'tag'); d.run('item','retire','I-0002'); eq(names(),['Hand saw','Ladder 2'],'without retired ones'); eq(len(names('--all')),3,'--all')

# from: "### Lists" and "### GET /api/v1/items" (docs/api.md)
@check('item list of the API: filters, sort, pages with a cursor')
def _(d):
    d.many_items([dict(name=f'Drill {n}',category='Power' if n%2 else 'Hand',tags='bit',daily_fee=f'{n}.00') for n in range(1,8)]); d.start()
    seen=[]; cur=''
    for _ in range(4):
        r=d.api('GET',f'/items?sort=-name&limit=3&cursor={cur}',role='read',want=200).json; eq(r['total'],7,'total'); seen+=[x['name'] for x in r['data']]; cur=r['next_cursor']
        if not cur: break
    eq(seen,[f'Drill {n}' for n in range(7,0,-1)],'all pages'); g=lambda q:[x['id'] for x in d.api('GET','/items?'+q,want=200).json['data']]
    eq(g('category=power'),['I-0001','I-0003','I-0005','I-0007'],'category'); l=d.lend('I-0002',d.member('Ada')); eq(g('available=false'),['I-0002'],'not available'); eq(len(g('available=true&tag=bit')),6,'available')
    eq(d.api('GET','/items/I-0002').json['available'],0,'one item'); eq(d.api('GET','/items?limit=0').code(),'bad_query','bad limit'); eq(d.api('GET','/items?sort=colour').status,400,'bad sort')

# from: "## Basics", "### Errors", "## Error codes" (docs/api.md)
@check('tokens, roles and errors of the API')
def _(d):
    d.start(); b={'name':'Ada'}
    def err(status,code,*a,**k): r=d.api(*a,**k); eq((r.status,r.code()),(status,code),' '.join(map(str,a[:2])))
    err(401,'unauthorized','GET','/items',role=None); err(401,'unauthorized','GET','/items',token='wrong-token'); err(403,'forbidden','POST','/members',b,role='read'); err(403,'forbidden','POST','/items',{'name':'Saw'},role='desk')
    err(404,'not_found','GET','/items/I-0042'); err(404,'not_found','GET','/nothing'); err(405,'method_not_allowed','DELETE','/items'); err(400,'bad_json','POST','/members',b'{'); err(400,'bad_json','POST','/members',{'name':'Ada','age':3})
    err(413,'body_too_large','POST','/members',{'name':'a'*70000}); err(422,'invalid','POST','/members',{'name':''}); eq(d.api('POST','/members',{'name':''}).json['error']['field'],'name','field')
    r=d.api('POST','/members',{'name':'Ada','email':'ada@example.org'},want=201); eq(r.headers['location'],'/api/v1/members/M-0001','Location'); err(409,'email_taken','POST','/members',{'name':'Bela','email':'ada@example.org'})
    ok('x-request-id' in r.headers,'X-Request-Id is missing'); h=d.api('GET','/healthz',role=None,want=200).json; eq(h['status'],'ok','healthz')

# from: "## The rules of the desk" (README.md), "Refusals, all 409, in the order they are checked" (docs/api.md)
@check('the desk refuses what its rules forbid')
def _(d):
    i=d.item('Saw',copies=9); one=d.item('Drill'); old=d.item('Old'); d.run('item','retire',old); m,n,b=d.member('Ada'),d.member('Bela',tier='plus'),d.member('Carl'); d.run('member','block',b); d.start()
    def no(code,item,member): r=d.api('POST','/loans',{'item_id':item,'member_id':member}); eq((r.status,r.code()),(409,code),f'lend {item} to {member}')
    no('member_blocked',i,b); no('item_retired',old,m); d.lend(one,n); no('no_copy_left',one,m); [d.lend(i,m) for _ in range(3)]; no('loan_limit',i,m)
    d.at('2026-03-09'); eq(d.api('GET','/loans?status=overdue').json['total'],0,'overdue on the due day'); d.at('2026-03-10'); eq(d.api('GET','/loans?status=overdue').json['total'],3,'overdue the day after')
    no('member_overdue',i,m); d.lend(i,n); eq(d.api('POST','/loans/L-00002/renew').code(),'loan_overdue','renew'); d.give_back('L-00002'); eq(d.api('POST','/loans/L-00002/return').code(),'already_returned','second return')
    r=d.api('POST','/loans',{'item_id':'I-0099','member_id':n}); eq((r.status,r.json['error']['field']),(404,'item_id'),'unknown item')

# from: "A loan runs 7, 14 or 28 days ... If the library is closed on the last day, the loan is due on the next open day", "A loan can be renewed twice" (README.md)
@check('due day: loan days of the tier, moved to the next open day; two renewals')
def _(d):
    d.config(open_days=['mon','tue','wed','thu','fri'],closed_dates=['2026-03-16','2026-03-17']); i=d.item('Saw',copies=5); a,b,c=[d.member(t,tier=t) for t in('basic','plus','staff')]
    d.start(); due=lambda l:d.api('GET',f'/loans/{l}',want=200).json['due_on']; la,lb,lc=[d.lend(i,m) for m in(a,b,c)]
    eq((due(la),due(lb),due(lc)),('2026-03-09','2026-03-18','2026-03-30'),'due days'); eq(d.renew(la),'2026-03-18','first renewal'); eq(d.renew(la),'2026-03-25','second renewal')
    r=d.api('POST',f'/loans/{la}/renew'); eq((r.status,r.code()),(409,'renewal_limit'),'third renewal'); eq(d.api('GET',f'/loans/{la}').json['renewals'],2,'renewals')

# from: the table under "## Example" (docs/fees.md)
@check('the fee at the return: days, late days, half cents, limit')
def _(d):
    i=d.item('Saw',copies=9,fee=125,deposit=6000); d.start(); ms=[d.member(f'M{n}') for n in range(5)]; ls=[d.lend(i,m) for m in ms]
    for l,day,fee in zip(ls,('2026-03-03','2026-03-09','2026-03-10','2026-03-11','2026-06-02'),(125,875,1062,1250,6000)): d.at(day); eq(d.give_back(l),fee,f'returned on {day}')
    r=d.api('GET',f'/loans/{ls[2]}').json; eq((r['status'],r['fee_cents'],r['returned_at']),('returned',1062,'2026-03-10T09:00:00Z'),'the loan'); d.stop()
    eq(d.json('loan','show',ls[2])['fee_cents'],1062,'loan show'); has(d.run('loan','list','--status','returned'),'10.62','loan list')

# from: "### Forms" (docs/api.md)
@check('web: login, lend and take back with the forms, CSRF')
def _(d):
    i=d.item('Saw',fee=250); m=d.member('Ada Brandt'); d.start(); w=d.web(role=None)
    r=w.get('/members?q=a',follow=False); eq((r.status,r.headers.get('location')),(303,'/login?next=%2Fmembers%3Fq%3Da'),'without a session'); eq(w.send('POST','/login',{'token':TOKENS['read']}).status,403,'role read'); eq(w.send('POST','/login',{'token':'nonsense'}).status,401,'unknown token')
    w=d.web(); r=w.submit(w.page('/loans').one('form',id='lend'),{'item_id':'i-1','member_id':'m-1'},at='/loans'); eq(r.status,200,'lend'); has(r.dom.one(cls='notice').text(),'L-00001','notice')
    row=table(r.dom,'loans'); eq([(x['data-id'],x['item'],x['member'],x['due'],x['status']) for x in row],[('L-00001','Saw','Ada Brandt','2026-03-09','open')],'open loans')
    r=w.post('/loans/lend',{'item_id':i,'member_id':m}); eq((r.status,r.dom.one('p',cls='error').get('data-code')),(409,'no_copy_left'),'second lend'); eq(w.post('/loans/return',{'loan_id':'L-00001','csrf':'wrong'}).status,403,'wrong csrf')
    r=w.post('/loans/return',{'loan_id':'l-1'}); eq(r.status,200,'return'); has(r.dom.one(cls='notice').text(),'2.50','fee in the notice'); eq(d.api('GET','/loans/L-00001').json['status'],'returned','status')

# from: "## Web pages", "### Structure" (docs/api.md)
@check('web: lists with search, sort and pages, item and member page')
def _(d):
    d.config(page_size=4); d.many_items([dict(name=f'Drill {n}',category='Power',daily_fee=f'{20-n}.50',copies=2) for n in range(1,11)]+[dict(name='Rake',category='Garden')]); m=d.member('Ada',email='ada@example.org'); d.member('Bela',tier='plus'); l=d.lend('I-0001',m); d.start(); w=d.web()
    p=w.page('/items?q=drill'); eq([x['name'] for x in table(p,'items')],['Drill 1','Drill 2','Drill 3','Drill 4'],'page 1'); eq(pager(p),(1,3,10),'pager'); r=w.click(p.one('nav',cls='pager').one('a',cls='next')); eq([x['data-id'] for x in table(r.dom,'items')],['I-0005','I-0006','I-0007','I-0008'],'next page')
    x=table(p,'items')[0]; eq((x['data-id'],x['category'],x['fee'],x['available']),('I-0001','Power','19.50','1 of 2'),'cells'); r=w.click([a for a in p.one('table',id='items').all('a') if a.text().startswith('Fee')][0]); eq(table(r.dom,'items')[0]['name'],'Drill 10','sorted by fee, with the search')
    eq(w.get('/items?sort=colour').status,400,'bad sort'); ok(w.page('/items?q=zebra').all(cls='empty'),'no sentence for no match'); p=w.page('/items/I-0001'); eq((p.one('h1').text(),p.one('dl',id='item').one('dd',cls='status').text(),[x['data-id'] for x in table(p,'item-loans')]),('Drill 1','active',[l]),'item page')
    eq([(x['name'],x['loans'],x['status']) for x in w.rows('/members','members')],[('Ada','1','active'),('Bela','0','active')],'members'); p=w.page('/members/'+m); eq((p.one('dd',cls='email').text(),table(p,'member-loans')[0]['item']),('ada@example.org','Drill 1'),'member page'); eq(w.get('/items/I-0099').status,404,'unknown item')

# from: "### Reports" (README.md), "## Reports" (docs/api.md)
@check('reports: overdue, revenue and usage as table, CSV and JSON')
def _(d):
    i,j=d.item('Saw',copies=2,fee=100),d.item('Drill',fee=300); a,b=d.member('Ada',phone='030 1'),d.member('Bela'); x=d.lend(i,a); d.lend(i,b); d.at('2026-03-06'); d.give_back(x); d.at('2026-04-10'); y=d.lend(j,a); d.at('2026-04-12'); d.give_back(y)
    o=d.json('report','overdue')['loans']; eq([(l['loan_id'],l['member_name'],l['due_on'],l['days_late']) for l in o],[('L-00002','Bela','2026-03-09',34)],'overdue'); r=d.json('report','revenue'); eq((r['months'],r['returns'],r['fee_cents'],r['open_loans']),([{'month':'2026-03','returns':1,'fee_cents':400},{'month':'2026-04','returns':1,'fee_cents':600}],2,1000,1),'revenue')
    eq(d.run('report','revenue','--from','2026-04-01','--to','2026-04-30','--format','csv').split(),['month,returns,fees','2026-04,1,6.00'],'CSV of April'); has(d.run('report','revenue'),'10.00','table'); d.start()
    u=d.api('GET','/reports/usage',role='read',want=200).json['items']; eq([(l['item_id'],l['lent'],l['last_lent_on']) for l in u],[(i,2,'2026-03-02'),(j,1,'2026-04-10')],'usage'); r=d.api('GET','/reports/overdue?format=csv',want=200); has(r.headers['content-type'],'text/csv','type'); has(r.text.splitlines()[0],'loan_id,item_id,item_name,member_id','header')
    eq(d.api('GET','/reports/revenue?from=yesterday').status,400,'bad day')

# from: "## CSV files" (README.md)
@check('import of a correct file and of a file with a mistake')
def _(d):
    d.run('import','items','-',stdin='notes,name,copies,daily_fee,tags,deposit\n"a, b",Saw,2,3.50,Saw;Wood,60\n,Rake,,,,\n'); r=d.json('item','list'); eq([(x['name'],x['copies'],x['daily_fee_cents'],x['tags'],x['deposit_cents'],x['notes']) for x in r],[('Saw',2,350,['saw','wood'],6000,'a, b'),('Rake',1,0,[],0,'')],'items')
    d.run('import','members','-',stdin='name,tier,joined_on,email\nAda,plus,2023-04-15,ada@example.org\n'); r=d.json('member','show','M-0001'); eq((r['name'],r['tier'],r['email'],r['joined_at']),('Ada','plus','ada@example.org','2023-04-14T22:00:00Z'),'member')
    r=d.cli('import','items','-',stdin='name,copies\nDrill,1\nPlane,many\n'); eq(r.code,1,'exit code'); has(r.err+r.out,'3','the line'); eq(d.cli('import','items','-',stdin='name,colour\nA,red\n').code,1,'unknown column'); eq(d.cli('import','items',d.path('none.csv')).code,1,'no such file')

# from: "## Webhooks" (docs/api.md)
@check('webhooks: subscribed events, signed, tried again after a failure')
def _(d):
    r=d.receiver(status=500); d.hook('books',r,['loan.*'],secret='s3cret-text'); d.start(); i=d.item('Saw',fee=100); l=d.lend(i,d.member('Ada')); wait(lambda:r.got,msg='no delivery'); r.status=204; time.sleep(.3); n=len(r.got)
    wait(lambda:d.later(seconds=2) or len(r.got)>n,every=.3,msg='no second try after the pause of 1 s'); _,h,b=r.got[-1]; e=d.journal('loan.lent')[0]; eq((b['type'],b['id'],b['at'],b['data']),('loan.lent',f'evt-{e["seq"]:06}',e['at'],e['data']),'body'); eq(h['x-toolshed-event'],'loan.lent','event header')
    eq(len({h['x-toolshed-delivery'] for _,h,_ in r.got}),1,'delivery IDs of the tries'); ok(re.fullmatch(r'sha256=[0-9a-f]{64}',h['x-toolshed-signature']),'signature'); eq(h['x-toolshed-signature'],signature('s3cret-text',h[':body']),'signature of the body')
    d.give_back(l); wait(lambda:r.events('loan.returned'),msg='no loan.returned'); eq({x['type'] for x in r.events()},{'loan.lent','loan.returned'},'only subscribed events')

# from: "`loan.overdue` is sent once per loan and day from `reminder_hour` on" (docs/api.md)
@check('one reminder per overdue loan and day, from the reminder hour on')
def _(d):
    r=d.receiver(); d.hook('mailer',r,['loan.overdue']); i=d.item('Saw',copies=3); a,b=d.lend(i,d.member('Ada')),d.lend(i,d.member('Bela',tier='plus')); d.at('2026-03-10 08:30'); d.start(); time.sleep(.6); eq(r.events(),[],'before 9')
    d.at('2026-03-10 09:05'); wait(lambda:r.events(),msg='no reminder'); eq(r.events()[0]['data'],{'id':a,'item_id':i,'member_id':'M-0001','due_on':'2026-03-09','day':'2026-03-10'},'data'); d.at('2026-03-10 15:00'); time.sleep(.5); d.restart(); time.sleep(.5); eq(len(r.events()),1,'reminders on the first day')
    d.at('2026-03-11 09:05'); wait(lambda:len(r.events())>1,msg='no reminder on the second day'); eq([x['data']['day'] for x in r.events()],['2026-03-10','2026-03-11'],'days')

def state(d): return {k:d.json(k,'list',*a) for k,a in(('item',['--all']),('member',[]),('loan',[]))}
# from: "A change is confirmed to the user after its line has been synced to the disk", "The state is the snapshot plus the events of the journal" (docs/journal.md)
@check('everything is there after restart, kill -9 and compact')
def _(d):
    d.start(); i=d.item('Saw',copies=3,fee=125,deposit=500,tags=['x'],notes='n',category='C'); j=d.item('Old'); m=d.member('Ada',email='ada@example.org'); a,b=d.lend(i,m),d.lend(i,m); d.renew(a); d.at('2026-03-04'); d.give_back(b); d.kill()
    s=state(d); eq([(l['id'],l['status'],l['due_on'],l['renewals'],l['fee_cents']) for l in s['loan'] if l['id']==b],[(b,'returned','2026-03-09',0,250)],'loan after kill -9'); eq((s['item'][0]['available'],s['item'][0]['notes']),(2,'n'),'item'); d.run('item','retire',j); d.run('member','block',m)
    s=state(d); d.run('compact'); eq(state(d),s,'after compact'); has(d.run('verify'),'ok','verify'); eq(d.item('New'),'I-0003','next ID'); d.run('return',a); d.start(); eq(d.stop(),0,'exit code'); eq([l['status'] for l in state(d)['loan']],['returned']*2,'after compact and more events')

# from: "Old journals must always load", "the line is cut off with a warning. A broken line anywhere else ... is an error that names the line" (docs/journal.md)
@check('an old journal loads, a torn last line is cut, a broken line is an error')
def _(d):
    at='2026-03-02T09:00:00Z'; ev=[('item.added',{'id':'I-0001','name':'Saw','category':'Wood','tags':['saw'],'copies':2,'daily_fee_cents':125,'deposit_cents':6000,'notes':'','retired':False,'added_at':at}),
        ('member.added',{'id':'M-0001','name':'Ada','email':'','phone':'','tier':'basic','joined_at':at,'blocked':False}),('loan.lent',{'id':'L-00001','item_id':'I-0001','member_id':'M-0001','lent_at':at,'due_on':'2026-03-09','fee_cents':0,'renewals':0}),
        ('loan.renewed',{'id':'L-00001','due_on':'2026-03-16'}),('loan.returned',{'id':'L-00001','returned_at':at,'fee_cents':777}),('item.retired',{'id':'I-0001'}),('member.blocked',{'id':'M-0001'})]
    ls=[json.dumps({'seq':n,'at':at,'type':t,'data':x}) for n,(t,x) in enumerate(ev,1)]; put=lambda t:open(d.path('journal.jsonl'),'w').write(t); put('\n'.join(ls)+'\n{"seq":8,"at":"2026-')
    l=d.json('loan','show','L-00001'); eq((l['fee_cents'],l['due_on'],l['renewals'],l['status']),(777,'2026-03-16',1,'returned'),'loan'); eq((d.json('item','show','I-0001')['retired'],d.json('member','show','M-0001')['blocked']),(True,True),'item and member'); eq(d.item('New'),'I-0002','next ID')
    put('\n'.join(ls[:2]+['{"seq":3,"at"']+ls[3:])+'\n'); r=d.cli('item','list'); eq(r.code,1,'broken line'); has(r.err,'3','the line')
main()
