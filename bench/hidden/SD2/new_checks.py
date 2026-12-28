"""SD2, tasks 7 to 12. T7 to T12 test one task each together with the house rules in docs/ and never need another task;
`all` tests where the new tasks meet each other and tasks 1 to 6. Where the text leaves something open, every way passes; such places have a comment.
Fees in T7 to T11 are even and all days are open unless a check says so: nothing here depends on task 6."""
from bench import *
import random,types,datetime as dt

# --- helpers for all areas; they use only what the program could do before
def seq(d): return d.api('GET','/healthz',role=None,want=200).json['seq']
def log(d,kind,id,**kw): return d.api('GET',f'/{kind}/{id}/log?limit=200',want=200,**kw).json['data']
def num(d,kind,id,type): return ([e['seq'] for e in log(d,kind,id) if e['type']==type] or [0])[-1]
def loan(d,l): return d.api('GET',f'/loans/{l}',want=200).json
def item(d,i): return d.api('GET',f'/items/{i}',want=200).json
def total(d,path,**kw): return d.api('GET',path,want=200,**kw).json['total']
def lend(d,i,m,want=None,**kw): return d.api('POST','/loans',{'item_id':i,'member_id':m},want=want,**kw)
def refusal(r): return r.status,r.code()
def hush(t):
    """the thread may end with an error, nobody wants to read it"""
    f=t.run
    def run():
        try: f()
        except Exception: pass
    t.run=run
def pick(x,*keys): return tuple(x.get(k) for k in keys)
def z(t): return dt.datetime.fromisoformat(t).replace(tzinfo=zoneinfo.ZoneInfo('Europe/Berlin')).astimezone(dt.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
def offline(d,*a,**kw):
    """one command while the server is stopped"""
    d.stop(); x=d.run(*a,**kw); d.start(); return x
def catalogue(d): return {e['type']:e['data'] for e in json.loads(d.run('hooks','events','--json'))}
def verified(d): x=d.cli('verify'); eq((x.code,(x.out+x.err)[:2]),(0,'ok'),f'verify says {(x.out+x.err).strip()[:200]!r}')
CELLS=('id','name','item','member','lent','due','status','renewals','fee','tier','loans','category')
LISTS=('/items?retired=all&limit=200','/members?forgotten=all&limit=200','/loans?limit=200','/loans?status=open&limit=200','/loans?status=overdue&limit=200','/loans?status=returned&limit=200')
REPORTS=('/reports/overdue','/reports/revenue','/reports/usage')
def answers(d,logs=False,**kw):
    """what the API says about everything: {path: answer}"""
    g=lambda p:d.api('GET',p,want=200,**kw).json; a={p:g(p) for p in LISTS+REPORTS}; a.update({p+'?format=csv':d.api('GET',p+'?format=csv',want=200,**kw).text for p in REPORTS})
    for k,l in(('items',LISTS[0]),('members',LISTS[1]),('loans',LISTS[2])):
        for x in a[l]['data']:
            a[f'/{k}/{x["id"]}']=g(f'/{k}/{x["id"]}')
            if logs and k!='loans': a[f'/{k}/{x["id"]}/log']=g(f'/{k}/{x["id"]}/log?limit=200')
    return a
def pages(w,items=(),members=()):
    """what the pages show; /items is left out because it may be 30 s old"""
    out={}
    for p in('/loans','/members',*[f'/items/{i}' for i in items],*[f'/members/{m}' for m in members]):
        x=w.page(p); out[p]=[{k:v for k,v in r.items() if k in CELLS+('data-id',)} for t in x.all('table') for r in table(x,t.get('id'))],[n.text() for n in x.all('dl')]
    return out
def same(new,old,msg):
    for k in old: eq(new.get(k),old[k],f'{msg}, {k}')
def content(p):
    try: return open(p,'rb').read()
    except FileNotFoundError: return None
def files(d): return {n:b for n in os.listdir(d.dir) if n not in('config.json','LOCK') and not os.path.isdir(d.path(n)) for b in[content(d.path(n))] if b is not None}
def traces(d,*words):
    """which of these texts is in which file of the data directory, settings excepted"""
    out=[]
    for top,_,names in os.walk(d.dir):
        for n in names:
            b=content(os.path.join(top,n)) or b''
            if b'"tokens"' not in b: out+=[(w,n) for w in words if w.encode() in b or json.dumps(w)[1:-1].encode() in b]
    return out
def not_tested():
    """says in the output that the check which is running had nothing to do"""
    f=sys._getframe(); codes=[]
    while f: codes.append(f.f_code); f=f.f_back
    [print(f'not tested: {n}',flush=True) for n,g,_ in CHECKS if g.__code__ in codes]
def cut_journal(d,go,look,msg,most=14):
    """runs go(), then cuts the journal at many places in what it added; look() must then give what it gave before or after"""
    old=look(); a=files(d); go(); new=look(); b=files(d); ok(new!=old,f'{msg}: nothing was changed'); j,k=a['journal.jsonl'],b['journal.jsonl']
    if not k.startswith(j) or {**a,'journal.jsonl':b''}!={**b,'journal.jsonl':b''}: return not_tested()     # whole new files are put in place: there is no such moment
    ends=[m.end() for m in re.finditer(rb'\n',k) if m.end()>len(j)]; cuts=sorted({x for s,e in zip([len(j)]+ends,ends) for x in(s,s+(e-s)//2,e-2,e)}); cuts=cuts if len(cuts)<=most else cuts[:most//2]+cuts[-most//2:]
    for c in cuts: open(d.path('journal.jsonl'),'wb').write(k[:c]); s=look(); ok(s in(old,new),f'{msg}, {c-len(j)} of {len(k)-len(j)} bytes were written: {s}'[:400])
    open(d.path('journal.jsonl'),'wb').write(k)
def old_library(d,version,lines=None):
    """puts examples/old/<version> into the data directory, with the tokens of this file; `lines`: only so many lines of its journal"""
    src=f'{CODE}/examples/old/{version}'; cfg=json.load(open(src+'/config.json'))
    for n in os.listdir(src): shutil.copy(f'{src}/{n}',d.path(n))
    if lines: b=open(d.path('journal.jsonl'),'rb').read().splitlines(True)[:lines]; open(d.path('journal.jsonl'),'wb').write(b''.join(b))
    d.cfg={**cfg,'listen':'127.0.0.1:0','tokens':d.cfg['tokens']}; d.config()
def browser(d,lang):
    """a logged-in browser that asks for this language"""
    return Browser(types.SimpleNamespace(http=lambda m,p,b=None,h=None,*a,**k:d.http(m,p,b,{**(h or {}),'Accept-Language':lang},*a,**k)),'desk')
def web_as(d,token): w=Browser(d,None); eq(w.send('POST','/login',{'token':token},follow=False).status,303,'login'); return w
def other(d):
    """a second library of its own that is cleaned up with the first"""
    x=Desk(); d._close.append(types.SimpleNamespace(stop=x.close)); return x

# --- T7: undo
def undo(d,n,want=200,**kw): return d.api('POST',f'/log/{n}/undo',want=want,**kw)
def no_undo(d,n,msg,**kw): s=seq(d); r=undo(d,n,want=None,**kw); eq((refusal(r),seq(d)),((409,'cannot_undo'),s),msg)
def button(page,l):
    """the form for undoing in the row of this loan"""
    f=[f for r in page.all('tr') if r.get('data-id')==l for f in r.all('form') if f.get('method','').lower()=='post']; return ([x for x in f if 'undo' in x.get('action','')] or f or [None])[0]

# from: "A loan whose lending was undone has the status `undone` and the fee 0, counts nowhere, is found with `status=undone` and is not in the list otherwise" (task.md), "a name is shortened" for the role read (docs/api.md)
@check('T7 an undone lending: status, fee, lists, limit of the member, reports and pages')
def _(d):
    i=d.item('Drill',copies=5,fee=200); j=d.item('Saw',fee=400); m=d.member('Ada Brandt'); d.lend(i,m); d.later(days=2); d.start(); w=d.web(); a,p=answers(d),pages(w,(i,j),(m,)); l=d.lend(j,m); undo(d,num(d,'items',j,'loan.lent'))
    same(answers(d),a,'after undoing'); same(pages(w,(i,j),(m,)),p,'pages after undoing'); eq(pick(loan(d,l),'status','fee_cents'),('undone',0),'the loan'); r=d.api('GET','/loans?status=undone',role='read',want=200).json; eq((r['total'],[pick(x,'id','status','member_name') for x in r['data']]),(1,[(l,'undone','Ada B.')]),'status=undone')
    d.lend(j,m); d.lend(i,m); eq(refusal(lend(d,i,m)),(409,'loan_limit'),'the fourth real loan')

# from: "Afterwards everything is as if the change had not been made: due day, fee, availability, counters, reports, lists and pages" (task.md)
@check('T7 an undone return: the loan runs on, nothing is left of the fee, and it is settled when it really comes back')
def _(d):
    i=d.item('Drill',copies=2,fee=200); m,n=d.member('Ada'),d.member('Bela'); l,k=d.lend(i,m),d.lend(i,n); d.later(days=9); d.start(); w=d.web(); a,p=answers(d),pages(w,(i,),(m,n)); f=d.give_back(l); eq(f,9*200+2*100,'fee of the first return'); undo(d,num(d,'items',i,'loan.returned')); same(answers(d),a,'after undoing'); same(pages(w,(i,),(m,n)),p,'pages after undoing')
    eq(refusal(lend(d,i,m)),(409,'member_overdue'),'the member has an overdue loan again'); d.later(days=1); eq(d.give_back(l),10*200+3*100,'fee of the real return'); eq(pick(d.api('GET','/reports/revenue').json,'returns','fee_cents'),(1,2300),'revenue')

# from: "Afterwards everything is as if the change had not been made" (task.md), "a loan is overdue, once per loan and day" (docs/api.md)
@check('T7 no second reminder on the same day after a return was undone')
def _(d):
    i=d.item('Drill',copies=2); l=d.lend(i,d.member('Ada')); d.at('2026-03-10'); d.start(); days=lambda:[e['at'][:10] for e in log(d,'items',i) if e['type']=='loan.overdue']; wait(lambda:days(),15,'no reminder'); d.give_back(l); undo(d,num(d,'items',i,'loan.returned')); time.sleep(.5); d.restart(); time.sleep(1.2); d.at('2026-03-11'); wait(lambda:'2026-03-11' in days(),15,'no reminder on the next day'); eq(days(),['2026-03-10','2026-03-11'],'days of the reminders')

# from: "take back the change with this number of the log", "due day" (task.md), "A loan can be renewed twice" (README.md)
@check('T7 an undone renewal: old due day, and it does not count as a renewal')
def _(d):
    i=d.item('Drill',fee=200); m=d.member('Ada'); l=d.lend(i,m); d.start(); w=d.web(); d.renew(l); a,p=answers(d),pages(w,(i,),(m,)); d.later(minutes=5); eq(d.renew(l),'2026-03-23','second renewal'); undo(d,num(d,'items',i,'loan.renewed')); eq(pick(loan(d,l),'due_on','renewals'),('2026-03-16',1),'after undoing the second one'); d.later(minutes=-5); same(answers(d),a,'after undoing'); same(pages(w,(i,),(m,)),p,'pages after undoing'); d.later(minutes=9)
    eq(d.renew(l),'2026-03-23','renewed again'); eq(refusal(d.api('POST',f'/loans/{l}/renew')),(409,'renewal_limit'),'the third'); d.at('2026-03-17'); eq(loan(d,l)['status'],'open','the renewal holds')

# from: "It can be done for ... `item.edited`", "Refused ... when ... the same field of the item or member, has been changed again since" (task.md)
@check('T7 an undone edit: its fields go back, what was changed in other fields since stays')
def _(d):
    i=d.item('Drill',copies=2,fee=200,deposit=5000,category='Power',tags=['drill','bit'],notes='loud'); old=d.json('item','show',i); d.run('item','edit',i,'--name','Saw','--category','','--tags','saw','--copies','4','--fee','3','--deposit','0','--notes',''); d.start(); undo(d,num(d,'items',i,'item.edited'),role='admin'); eq(item(d,i),old,'after undoing')
    d.stop(); d.run('item','edit',i,'--name','Mill','--fee','9'); d.run('item','edit',i,'--notes','quiet','--copies','3'); d.run('item','edit',i,'--deposit','70'); d.run('item','edit',i,'--deposit','80'); d.start(); a,b,c,e=[x['seq'] for x in log(d,'items',i) if x['type']=='item.edited'][-4:]
    undo(d,a,role='admin'); eq(item(d,i),{**old,'notes':'quiet','copies':3,'available':3,'deposit_cents':8000},'only name and fee go back'); no_undo(d,c,'the deposit was changed again',role='admin'); undo(d,e,role='admin'); eq(item(d,i)['deposit_cents'],7000,'the later one')

# from: "It can be done for ... `item.retired`, `member.blocked` and `member.unblocked`", "or the same field of the item or member, has been changed again since" (task.md)
@check('T7 retiring, blocking and unblocking can be undone, unless it was changed again')
def _(d):
    i=d.item('Drill',copies=2); m=d.member('Ada'); d.lend(i,m); d.run('item','retire',i); d.run('member','block',m); d.start(); eq(refusal(lend(d,i,m)),(409,'member_blocked'),'before'); undo(d,num(d,'members',m,'member.blocked'),role='admin'); eq(refusal(lend(d,i,m)),(409,'item_retired'),'not blocked any more'); undo(d,num(d,'items',i,'item.retired'),role='admin'); eq(pick(item(d,i),'retired','out','available'),(False,1,1),'the item'); d.lend(i,m)
    d.stop(); d.run('member','block',m); d.run('member','unblock',m); d.start(); no_undo(d,num(d,'members',m,'member.blocked'),'blocked and unblocked since',role='admin'); undo(d,num(d,'members',m,'member.unblocked'),role='admin'); eq(d.api('GET',f'/members/{m}').json['blocked'],True,'unblocking undone')

# from: "Refused with 409 `cannot_undo`, and nothing changes: when the change is older than 24 hours" (task.md)
@check('T7 it is possible for 24 hours, also after a restart')
def _(d):
    i=d.item('Drill',copies=3); m=d.member('Ada'); d.start(); ls=[d.lend(i,m) for _ in range(3)]; s=[e['seq'] for e in log(d,'items',i) if e['type']=='loan.lent']; d.later(hours=23,minutes=58); undo(d,s[0]); d.restart(); undo(d,s[1]); d.later(minutes=4); no_undo(d,s[2],'after 24:02 h'); d.restart(hard=True); no_undo(d,s[2],'and after a restart'); eq([loan(d,l)['status'] for l in ls],['undone','undone','open'],'the loans')

# from: "anything else is refused with 409 `cannot_undo`, an unknown number is 404", "when it was already undone", "role `desk` for loans, `admin` for items and members" (task.md)
@check('T7 what cannot be undone: other changes, a second time, the undoing itself, unknown numbers, for the role read')
def _(d):
    i=d.item('Drill'); m=d.member('Ada'); d.start(); d.lend(i,m); s=num(d,'items',i,'loan.lent'); eq(undo(d,s,want=None,role='read').status,403,'role read'); eq(undo(d,s,want=None,role=None).status,401,'no token'); no_undo(d,num(d,'items',i,'item.added'),'adding an item',role='admin'); no_undo(d,num(d,'members',m,'member.added'),'adding a member',role='admin'); eq(refusal(undo(d,seq(d)+50,want=None)),(404,'not_found'),'a number that does not exist')
    r=d.api('POST',f'/log/{s}/undo?force=1'); eq(refusal(r),(400,'unknown_parameter'),'unknown parameter'); eq(loan(d,'L-00001')['status'],'open','the loan until now'); e=undo(d,s).json; no_undo(d,s,'the second time'); no_undo(d,e['seq'],'the undoing itself',role='admin'); eq(loan(d,'L-00001')['status'],'undone','the loan')

# from: "when the loan ... has been changed again since" (task.md)
@check('T7 a loan that was changed since: only its last change can be undone')
def _(d):
    i=d.item('Drill',copies=2,fee=200); m=d.member('Ada',tier='plus'); d.start(); l=d.lend(i,m); a=num(d,'items',i,'loan.lent'); d.renew(l); b=num(d,'items',i,'loan.renewed'); no_undo(d,a,'the lending, renewed since'); d.renew(l); c=num(d,'items',i,'loan.renewed'); no_undo(d,b,'the first renewal, renewed since'); d.later(hours=3); d.give_back(l); [no_undo(d,x,f'{n}, returned since') for n,x in(('the lending',a),('the first renewal',b),('the second renewal',c))]
    eq(pick(loan(d,l),'due_on','renewals','status','fee_cents'),('2026-04-13',2,'returned',200),'the loan'); k=d.lend(i,m); undo(d,num(d,'items',i,'loan.lent')); eq((loan(d,k)['status'],loan(d,l)['status']),('undone','returned'),'another loan of the same item and member')

# from: "when the undoing would break a rule about copies (the copy that came back is out again ...; fewer copies than are lent)" (task.md)
@check('T7 not when the copy is out again, nor when fewer copies would be left than are lent')
def _(d):
    i=d.item('Drill'); j=d.item('Saw'); m,n=d.member('Ada'),d.member('Bela'); d.run('item','edit',j,'--copies','3'); d.start(); l=d.lend(i,m); d.give_back(l); s=num(d,'items',i,'loan.returned'); k=d.lend(i,n); no_undo(d,s,'the copy is out again'); eq((loan(d,l)['status'],item(d,i)['out']),('returned',1),'the loan'); d.give_back(k); undo(d,s); eq((loan(d,l)['status'],pick(item(d,i),'out','available')),('open',(1,0)),'after it was back')
    e=num(d,'items',j,'item.edited'); a=[d.lend(j,x) for x in(m,n)]; no_undo(d,e,'two are lent, one would be left',role='admin'); d.give_back(a[0]); undo(d,e,role='admin'); eq(pick(item(d,j),'copies','out','available'),(1,1,0),'one is lent, one is left')

# from: "It can be done for ..." for 24 hours (task.md), "what it adds to the state must be there after `compact`" (docs/journal.md)
@check('T7 changes from before a compact can be undone, and undone ones stay undone after kill -9 and compact')
def _(d):
    i,j=d.item('Drill',copies=2,fee=200,notes='loud'),d.item('Saw',fee=200); m,n=d.member('Ada'),d.member('Bela'); l=d.lend(i,m); r=d.lend(j,m); d.later(days=3); d.start(); a=answers(d); d.stop(); d.run('item','edit',i,'--name','Mill','--notes','','--fee','7'); d.run('member','block',n); d.start(); d.renew(l); d.give_back(r); k=d.lend(j,m); s=[num(d,*x) for x in(('items',j,'loan.lent'),('items',j,'loan.returned'),('items',i,'loan.renewed'),('items',i,'item.edited'),('members',n,'member.blocked'))]
    d.compact(); [undo(d,x,role='admin') for x in s]; same(answers(d),a,'after compact and undoing all of it'); d.restart(hard=True); same(answers(d),a,'after kill -9'); d.compact(); same(answers(d),a,'after the second compact'); eq(loan(d,k)['status'],'undone','the undone loan'); [no_undo(d,x,'undone before the compact',role='admin') for x in s]; ok(d.lend(i,n) not in(l,r,k),'the ID of a loan was used again'); d.stop(); verified(d)

# from: "Data directories of every earlier version can be used as they are; nothing has to be converted" (README.md), "Old journals must always load" (docs/journal.md)
@check('T7 changes that version 0.6 has written can be undone')
def _(d):
    old_library(d,'0.6'); d.at('2024-12-12T18:30:00Z'); d.start(); undo(d,15); eq(pick(loan(d,'L-00003'),'status','due_on','fee_cents'),('open','2024-12-14',0),'the return'); eq(item(d,'I-0002')['available'],0,'the item'); d.stop(); verified(d)
    e=other(d); old_library(e,'0.6',lines=12); e.at('2024-12-03T18:00:00Z'); e.start(); undo(e,11,role='admin'); undo(e,12,role='admin'); eq((pick(item(e,'I-0003'),'daily_fee_cents','name','retired'),e.api('GET','/members/M-0003').json['blocked']),((850,'Projector',False),False),'the edit and the blocking'); e.compact(); eq(item(e,'I-0003')['daily_fee_cents'],850,'after compact')

# from: "when it was already undone", "the copy that came back is out again" (task.md), "Changes are made one at a time" (docs/architecture.md)
@check('T7 at the same moment: one change is undone once, and one copy is not out twice')
def _(d):
    i=d.item('Drill'); m,n=d.member('Ada',tier='staff'),d.member('Bela',tier='staff'); d.start()
    for k in range(6):
        l=d.lend(i,m); s=num(d,'items',i,'loan.lent'); r=together([lambda:undo(d,s,want=None)]*5); eq(sorted(getattr(x,'status',str(x)) for x in r),[200,409,409,409,409],f'round {k}: five times the same'); l=d.lend(i,m); d.give_back(l); s=num(d,'items',i,'loan.returned')
        r=together([lambda:undo(d,s,want=None),lambda:lend(d,i,n)]); eq(sorted(getattr(x,'status',str(x)) for x in r) in([200,409],[201,409]),True,f'round {k}: undoing a return and lending, answers {[getattr(x,"status",x) for x in r]}'); o=d.api('GET','/loans?status=open').json; eq((o['total'],pick(item(d,i),'out','available')),(1,(1,0)),f'round {k}: open loans and copies'); d.give_back(o['data'][0]['id'])

# from: "They answer 200 with ... the log entry of the undoing", "Only the log still has it, together with the undoing" (task.md), "Every kind of change has an event of its own ... `toolshed hooks events` prints this table" (docs/api.md)
@check('T7 the undoing stands in the logs of item and member, and is an event like all others')
def _(d):
    r=d.receiver(); d.hook('books',r); i=d.item('Drill'); m=d.member('Ada'); d.start(); d.lend(i,m); s=num(d,'items',i,'loan.lent'); d.later(minutes=7); e=undo(d,s,role='admin').json; eq(pick(e,'at','by','item_id','member_id','loan_id'),('2026-03-02T09:07:00Z','admin',i,m,'L-00001'),'the entry'); ok(e['seq']>s,'its number')
    for k,x in(('items',i),('members',m)): a=log(d,k,x); ok(e in a,f'the undoing is not in the log of {x}: {a[-1]}'); ok(s in [y['seq'] for y in a],f'the lending is not in the log of {x}')
    wait(lambda:e['type'] in [x['type'] for x in r.events()],15,f'no webhook {e["type"]}'); d.compact(); ok(e in log(d,'items',i),'not in the log after compact'); d.stop(); c=catalogue(d); [ok(x['type'] in c and set(x['data'])<=set(c[x['type']]),f'{x["type"]} with {sorted(x["data"])} is not like that in the list of events') for x in r.events()]

# from: "The web member page and the web item page have a button for undoing next to the open loans, for the lending itself or its last renewal, whichever was later, as long as it is possible" (task.md)
@check('T7 the button on the pages of member and item undoes the last step and is gone after 24 hours')
def _(d):
    i=d.item('Drill',copies=5); m=d.member('Ada',tier='staff'); old=d.lend(i,m); d.later(hours=25); d.start(); a,b,c=[d.lend(i,m) for _ in range(3)]; d.renew(b); w=d.web(); pm,pi=f'/members/{m}',f'/items/{i}'
    for p in(pm,pi): x=w.page(p); eq([bool(button(x,l)) for l in(old,a,b,c)],[False,True,True,True],f'buttons on {p}')
    f=button(w.page(pm),b); s=w.submit(f,at=pm); ok(s.status<400,f'answer {s.status}'); eq(pick(loan(d,b),'status','due_on','renewals'),('open','2026-03-31',0),'the renewal is undone, not the lending'); w.submit(button(w.page(pi),a),at=pi); eq(loan(d,a)['status'],'undone','the lending'); eq([r['data-id'] for r in table(w.page(pi),'item-loans')],[old,b,c],'loans on the page'); f=button(w.page(pm),c); f['action']; r=Browser(d,'desk').send('POST',f['action'],[(n['name'],n.get('value','')) for n in f.all('input') if n.get('name') and n['name']!='csrf']); eq((r.status,loan(d,c)['status']),(403,'open'),'without csrf')
    d.later(hours=24,minutes=1); w=d.web(); eq([bool(button(w.page(p),c)) for p in(pm,pi)],[False,False],'buttons after 24 hours')

# from: "`toolshed undo <seq>` take back the change ... print with `--json`, the log entry" (task.md), "4 | refused by a rule of the desk" (README.md)
@check('T7 the command line: undo, --json, exit codes, loan list --status undone')
def _(d):
    i=d.item('Drill'); m=d.member('Ada'); l=d.lend(i,m); s=[e['seq'] for e in d.json('item','log',i) if e['type']=='loan.lent'][0]; e=d.json('undo',s); ok(e in d.json('item','log',i),'not the entry of the log'); eq((e['by'],e['loan_id']),('cli',l),'the entry'); eq([pick(x,'id','status') for x in d.json('loan','list','--status','undone')],[(l,'undone')],'--status undone'); eq((d.json('loan','list'),d.json('loan','show',l)['status']),([],'undone'),'loan list and loan show'); eq([d.cli('undo',*x).code for x in((s,),(999,),())],[4,1,2],'exit codes'); d.run('lend',i,m)

# --- T8: what the kiosk did. Now is Monday 2026-03-02 10:00 unless a check says so.
def L(key,at,i,m): return {'key':key,'at':z(at),'type':'lend','item_id':i,'member_id':m}
def B(key,at,**kw): return {'key':key,'at':z(at),'type':'return',**kw}
def sync(d,*changes,want=200,**kw):
    r=d.api('POST','/sync',{'changes':list(changes)},want=want,**kw); return r.json.get('results') if want==200 else r
def states(rs): return [x['status'] for x in rs]
def codes(rs): return [(x.get('error') or {}).get('code') for x in rs]

# from: "It answers 200 with `results` in the same order", "The changes are worked through in the order of `at`, those with the same time in the order of the list", "`loan_key`: the key of an earlier `lend` in this or an earlier request" (task.md)
@check('T8 the changes are worked through by time, the results stand in the order of the request')
def _(d):
    i=d.item('Drill'); m,n=d.member('Ada'),d.member('Bela'); d.start(); r=sync(d,B('r1','2026-02-28 12:00',loan_key='l1'),L('l2','2026-02-28 12:00',i,n),L('l1','2026-02-28 10:00',i,m),L('x','2026-02-28 11:00',i,n),B('r2','2026-02-28 13:00',loan_key='l2'))
    eq([(x['key'],x['status']) for x in r],[('r1','applied'),('l2','applied'),('l1','applied'),('x','refused'),('r2','applied')],'results'); eq(codes(r)[3],'no_copy_left','while it was out'); eq((r[0]['loan_id'],r[4]['loan_id']),(r[2]['loan_id'],r[1]['loan_id']),'loans of the returns'); eq([pick(loan(d,r[k]['loan_id']),'member_id','status') for k in(2,1)],[(m,'returned'),(n,'returned')],'the loans')

LOAN=('id','item_id','member_id','lent_at','due_on','returned_at','fee_cents','fee_so_far_cents','renewals','item_name','member_name','status')
def documented(a):
    """the answers with only those fields of a loan that docs/api.md names: a loan may have more, for example when it was entered"""
    f=lambda l:{k:v for k,v in l.items() if k in LOAN}; return {p:{**x,'data':[f(l) for l in x['data']]} if p.startswith('/loans?') else f(x) if p.startswith('/loans/') else x for p,x in a.items()}

# from: "A change counts from `at`: due day, days late, fee, months in reports, `lent_at`, `returned_at`" (task.md)
@check('T8 afterwards everything is as if it had been entered at the time: loans, fees, reports')
def _(d):
    e=other(d); day=lambda x,t:x.at(t)
    for x in(d,e): x.at('2026-02-16'); [x.item(n,copies=3,fee=200) for n in('Drill','Saw')]; [x.member(n,tier=t) for n,t in(('Ada','basic'),('Bela','plus'))]; x.run('lend','I-0001','M-0001')
    for t,c in(('2026-02-25 12:00',('return','L-00001')),('2026-02-26 09:30',('lend','I-0002','M-0002')),('2026-02-26 11:00',('lend','I-0001','M-0001')),('2026-02-28 15:00',('return','L-00002')),('2026-03-01 00:20',('lend','I-0002','M-0002'))): e.at(t); e.run(*c)
    for x in(d,e): x.at('2026-03-02'); x.start()
    r=sync(d,B('a','2026-02-25 12:00',loan_id='L-00001'),L('b','2026-02-26 09:30','I-0002','M-0002'),L('c','2026-02-26 11:00','I-0001','M-0001'),B('d','2026-02-28 15:00',loan_key='b'),L('e','2026-03-01 00:20','I-0002','M-0002')); eq(states(r),['applied']*5,'results'); a=loan(d,'L-00001'); eq(pick(a,'returned_at','fee_cents'),('2026-02-25T11:00:00Z',9*200+2*100),'returned two days late'); same(documented(answers(d)),documented(answers(e)),'compared with a library where it was entered at once')

# from: "The log shows the time at which it happened in `at` and has `recorded_at` as well, the time it was entered" (task.md), "The log of the items and members is part of the state and stays complete" (docs/journal.md)
@check('T8 the log has both times, also after compact')
def _(d):
    i=d.item('Drill'); m=d.member('Ada'); d.start(); sync(d,L('a','2026-02-28 12:00',i,m),B('b','2026-03-01 13:30',loan_key='a'))
    def look(msg):
        for k,x in(('items',i),('members',m)): eq([pick(e,'type','at','recorded_at','by') for e in log(d,k,x)[1:]],[('loan.lent','2026-02-28T11:00:00Z','2026-03-02T09:00:00Z','desk'),('loan.returned','2026-03-01T12:30:00Z','2026-03-02T09:00:00Z','desk')],f'log of {x} {msg}')
    look('at once'); d.later(days=1); d.restart(hard=True); look('after kill -9'); d.compact(); look('after compact'); d.stop(); eq([pick(e,'at','recorded_at') for e in d.json('item','log',i)[1:]],[('2026-02-28T11:00:00Z','2026-03-02T09:00:00Z'),('2026-03-01T12:30:00Z','2026-03-02T09:00:00Z')],'item log --json'); verified(d)

# from: "A key that was applied before is a `duplicate` with the same `loan_id` and changes nothing, also after a restart" (task.md)
@check('T8 a second request with the same keys changes nothing, also after kill -9 and compact')
def _(d):
    i=d.item('Drill',copies=5); m=d.member('Ada'); d.start(); c=[L('a','2026-02-28 12:00',i,m),B('b','2026-03-01 13:30',loan_key='a'),L('c','2026-03-01 14:00',i,m)]; r=sync(d,*c); a,s=answers(d),seq(d)
    def twice(msg): x=sync(d,*c); eq([pick(y,'key','status','loan_id') for y in x],[(y['key'],'duplicate',y['loan_id']) for y in r],msg); eq(seq(d),s,f'{msg}: last event'); same(answers(d),a,msg)
    twice('at once'); d.restart(hard=True); twice('after kill -9'); d.compact(); twice('after compact'); eq(states(sync(d,L('new','2026-03-01 15:00',i,m),*c)),['applied']+['duplicate']*3,'together with a new one')

# from: "One that is refused does not stop the others", "A key that was applied before is a `duplicate`" (task.md)
@check('T8 a refused change is not remembered: the same key can be applied later')
def _(d):
    i=d.item('Drill',copies=5); m=d.member('Ada'); d.start(); a,b,c=L('a','2026-03-01 11:00',i,m),B('b','2026-03-01 12:00',loan_key='a'),L('c','2026-03-01 13:00',i,m); r=sync(d,b,c); eq(states(r),['refused','applied'],'the return arrives before its lending'); e=r[0]['error']; ok(set(e)>={'code','message','field'} and e['message'],f'the error is not like everywhere: {e}'); d.restart()
    r=sync(d,b,a,c); eq(states(r),['applied','applied','duplicate'],'all together'); eq(pick(loan(d,r[0]['loan_id']),'lent_at','returned_at'),(z('2026-03-01 11:00'),z('2026-03-01 12:00')),'the loan')

# from: "changes nothing, also after a restart, for 30 days" (task.md)
@check('T8 a key is known for 30 days and not for ever')
def _(d):
    i=d.item('Drill',copies=5); m=d.member('Ada',tier='staff'); d.start(); a=sync(d,L('a','2026-03-01 12:00',i,m))[0]['loan_id']; d.later(days=29); d.restart(); eq([pick(x,'status','loan_id') for x in sync(d,L('a','2026-03-31 09:00',i,m))],[('duplicate',a)],'after 29 days'); d.at('2026-04-02 12:00'); d.restart(); r=sync(d,L('a','2026-04-02 09:00',i,m)); eq((states(r),r[0]['loan_id']!=a),(['applied'],True),'after 31 days')

# from: "Keys belong to the token", "(role `desk`)" (task.md)
@check('T8 every token has its own keys, and the role read has no access')
def _(d):
    d.config(tokens=d.cfg['tokens']+[{'name':'kiosk','token':'kiosk-token-1','role':'desk'}]); i=d.item('Drill',copies=5); m=d.member('Ada'); d.start(); c=L('a','2026-03-01 12:00',i,m); a=sync(d,c); b=sync(d,c,token='kiosk-token-1'); eq((states(a+b),a[0]['loan_id']!=b[0]['loan_id']),(['applied']*2,True),'two tokens with the same key'); d.restart(hard=True); eq([pick(x,'status','loan_id') for x in sync(d,c,token='kiosk-token-1')+sync(d,c)],[('duplicate',b[0]['loan_id']),('duplicate',a[0]['loan_id'])],'after kill -9'); r=sync(d,B('b','2026-03-01 13:00',loan_key='a'),token='kiosk-token-1'); eq(r[0]['loan_id'],b[0]['loan_id'],'loan_key belongs to the token, too'); eq(refusal(sync(d,c,want=403,role='read')),(403,'forbidden'),'role read')

# from: "a `lend` is applied although the member is blocked, has an overdue loan or too many loans ...; the result then has `warning` with the code that a lending at the desk would have been refused with" (task.md)
@check('T8 lending to a member who may not borrow is applied with a warning')
def _(d):
    d.at('2026-02-10'); i=d.item('Drill',copies=9); a,b,c,e=[d.member(n) for n in('Ada','Bela','Carl','Dora')]; d.run('member','block',a); d.run('lend',i,b); d.at('2026-02-28'); [d.run('lend',i,c) for _ in range(3)]; d.at('2026-03-02'); d.start(); r=sync(d,*[L(f'k{n}','2026-03-01 12:00',i,m) for n,m in enumerate((a,b,c,e))]); eq([(x['status'],x.get('warning') or None) for x in r],[('applied','member_blocked'),('applied','member_overdue'),('applied','loan_limit'),('applied',None)],'results'); eq((total(d,'/loans?status=open'),item(d,i)['available']),(8,1),'open loans and copies'); eq(refusal(lend(d,i,c)),(409,'loan_limit'),'at the desk the rules hold')

# from: "Without a copy on the shelf, for a retired item, for a forgotten or unknown member it is refused", "`error` like everywhere", "One that is refused does not stop the others" (task.md)
@check('T8 lending is refused without a copy, for a retired item, a forgotten or an unknown member')
def _(d):
    d.at('2026-02-20'); i,j,k=d.item('Drill'),d.item('Old saw'),d.item('Mill',copies=9); a,b=d.member('Ada',tier='staff'),d.member('Bela'); d.run('lend',i,a); d.run('item','retire',j); d.run('member','forget',b); d.at('2026-03-02'); d.start(); t='2026-03-01 12:00'; r=sync(d,L('1',t,i,a),L('2',t,j,a),L('3',t,k,b),L('4',t,k,'M-0099'),L('5',t,'I-0099',a),L('6',t,k,a)); eq(states(r),['refused']*5+['applied'],'results'); eq(codes(r)[:5],['no_copy_left','item_retired','member_forgotten','not_found','not_found'],'codes'); eq((total(d,'/loans?status=open'),item(d,j)['out'],item(d,k)['out']),(2,0,1),'loans')

# from: "A return before the time of the lending is refused with `return_before_lending`, one with an unknown `loan_key` with `not_found`", "`return` (`loan_id`, or `loan_key` ...)" (task.md), "409 `already_returned`" (docs/api.md)
@check('T8 returning is refused before the lending, a second time and for unknown loans')
def _(d):
    i=d.item('Drill',copies=5); m=d.member('Ada'); d.at('2026-03-01 15:00'); l,k=d.lend(i,m),d.lend(i,m); d.run('return',k); d.at('2026-03-02'); d.start(); r=sync(d,B('a','2026-03-01 14:00',loan_id=l),B('b','2026-03-01 16:00',loan_id=k),B('c','2026-03-01 16:00',loan_id='L-00099'),B('d','2026-03-01 16:00',loan_key='nobody'),L('e','2026-03-01 12:00',i,m)); eq((states(r),codes(r)[:4]),(['refused']*4+['applied'],['return_before_lending','already_returned','not_found','not_found']),'results'); eq(pick(loan(d,l),'status'),('open',),'the loan')
    d.restart(); r=sync(d,B('f','2026-03-01 11:00',loan_key='e'),B('g','2026-03-01 17:00',loan_id=l)); eq((states(r),codes(r)),(['refused','applied'],['return_before_lending',None]),'by the key of an earlier request'); r=sync(d,B('h','2026-03-01 13:00',loan_key='e')); eq((states(r),total(d,'/loans?status=open')),(['applied'],0),'in the end')

# from: "1 to 500 changes", "`key` has 1 to 128 printable ASCII characters. `at` is not in the future and not more than 7 days ago. A request with a mistake in its form is refused as a whole and changes nothing" (task.md)
@check('T8 one mistake in the form refuses the whole request')
def _(d):
    i=d.item('Drill',copies=9); m=d.member('Ada'); d.start(); s=seq(d); good=L('good','2026-03-01 12:00',i,m); base=L('x','2026-03-01 13:00',i,m); no=lambda x,*k:{a:b for a,b in x.items() if a not in k}
    bad={'no key':no(base,'key'),'empty key':{**base,'key':''},'129 characters':{**base,'key':'k'*129},'umlaut in the key':{**base,'key':'schlüssel'},'line break in the key':{**base,'key':'a\nb'},'in the future':{**base,'at':z('2026-03-02 10:05')},'8 days ago':{**base,'at':z('2026-02-22 09:00')},'no time':no(base,'at'),'not a time':{**base,'at':'yesterday'},'unknown type':{**base,'type':'renew'},'no type':no(base,'type'),'lending without a member':no(base,'member_id'),'lending without an item':no(base,'item_id'),'return without a loan':B('x','2026-03-01 13:00'),'unknown field':{**base,'colour':'red'}}
    for what,x in bad.items(): r=sync(d,good,x,want=None); ok(r.status in(400,422),f'{what}: status {r.status}'); eq(seq(d),s,f'{what}: something was changed')
    for what,b in(('no changes',{'changes':[]}),('no list',{}),('a list',b'[]')): r=d.api('POST','/sync',b); ok(r.status in(400,422),f'{what}: status {r.status}')
    r=d.api('POST','/sync?dry=1',{'changes':[good]}); eq((refusal(r),seq(d)),((400,'unknown_parameter'),s),'unknown parameter'); eq(states(sync(d,good,{**base,'key':'~ !'+'k'*125},{**base,'key':'y','at':z('2026-02-23 11:00')})),['applied']*3,'128 characters, almost 7 days ago')

# from: "1 to 500 changes", "is entered afterwards, once" (task.md), "A change is confirmed to the user after its line has been synced to the disk" (docs/journal.md)
@check('T8 500 changes, killed in the middle and sent again: everything is there exactly once',timeout=150)
def _(d):
    d.many_members([dict(name=f'Member {n}',tier='staff') for n in range(60)]); i=d.item('Chair',copies=999); d.start(); c=[L(f'k{n}','2026-03-01 12:00',i,f'M-{n%60+1:04}') for n in range(500)]; r=sync(d,*c,L('one-more','2026-03-01 12:00',i,'M-0001'),want=None); ok(r.status in(400,413,422),f'501 changes: status {r.status}'); eq(total(d,'/loans'),0,'loans after that')
    for k in range(4):
        t=threading.Thread(target=lambda:d.http('POST','/api/v1/sync',json.dumps({'changes':c}).encode(),{'Authorization':'Bearer desk-token-1','Content-Type':'application/json'}) if d.proc else None,daemon=True); hush(t); t.start(); time.sleep(.004+.03*k*k); d.kill(); t.join(20); d.start()
    r=sync(d,*c,timeout=60); ok(set(states(r))<={'applied','duplicate'},f'results {sorted(set(states(r)))}'); eq((total(d,'/loans'),item(d,i)['out'],len({x['loan_id'] for x in r})),(500,500,500),'loans, copies, IDs'); eq(states(sync(d,*c,timeout=60)),['duplicate']*500,'once more'); d.stop(); verified(d)

# from: "is entered afterwards, once" (task.md), "Changes are made one at a time" (docs/architecture.md)
@check('T8 the same request several times at the same moment is entered once')
def _(d):
    i=d.item('Drill',copies=50); ms=[d.member(f'M {n}',tier='staff') for n in range(4)]; d.start()
    for k in range(4):
        c=[x for n,m in enumerate(ms) for x in(L(f'{k}-{n}',f'2026-03-01 1{k}:00',i,m),B(f'{k}-{n}-r',f'2026-03-01 1{k}:30',loan_key=f'{k}-{n}'))]; rs=together([lambda:sync(d,*c)]*4); bad=[x for x in rs if isinstance(x,Exception)]; ok(not bad,f'{bad[:1]}'); eq([sorted(r[n]['status'] for r in rs) for n in range(8)],[['applied']+['duplicate']*3]*8,f'round {k}: results of each change'); eq([len({r[n]['loan_id'] for r in rs}) for n in range(8)],[1]*8,f'round {k}: loan IDs')
    eq((total(d,'/loans'),item(d,i)['out']),(16,0),'loans')

# Whether `days_late` counts closed days is left open by the text: it is not looked at.
# from: "A change counts from `at`: due day" (task.md), "If the library is closed on the last day, the loan is due on the next open day", "Nobody can borrow ... while a loan is overdue" (README.md)
@check('T8 a loan whose due day has already passed is overdue at once')
def _(d):
    d.config(loan_days={'basic':2},open_days=WEEK[:6]); i=d.item('Drill',copies=5,fee=200); m,n=d.member('Ada'),d.member('Bela'); d.start(); r=sync(d,L('a','2026-02-24 12:00',i,m),L('b','2026-02-27 23:40',i,n)); eq([pick(loan(d,x['loan_id']),'due_on','status') for x in r],[('2026-02-26','overdue'),('2026-03-02','open')],'due days'); eq([x['loan_id'] for x in d.api('GET','/reports/overdue').json['loans']],[r[0]['loan_id']],'overdue report'); eq(refusal(lend(d,i,m)),(409,'member_overdue'),'at the desk')

# from: "A change counts from `at`" (task.md), "Every kind of change has an event of its own, and there is no change without one" (docs/api.md)
@check('T8 webhooks are sent for what was applied, with the times at which it happened')
def _(d):
    r=d.receiver(); d.hook('books',r,['loan.*']); i=d.item('Drill',copies=2); m=d.member('Ada'); d.start(); c=[L('a','2026-02-28 12:00',i,m),B('b','2026-03-01 13:30',loan_key='a'),L('c','2026-03-01 14:00',i,'M-0077')]; l=sync(d,*c)[0]['loan_id']; sync(d,*c); k=d.lend(i,m); wait(lambda:len({e['id'] for e in r.events()})>=3,15,'fewer than 3 webhooks'); time.sleep(.5); e={x['id']:x for x in r.events()}.values(); eq([(x['type'],x['data']['id'],x['data'].get('lent_at'),x['data'].get('returned_at')) for x in e],[('loan.lent',l,'2026-02-28T11:00:00Z',None),('loan.returned',l,None,'2026-03-01T12:30:00Z'),('loan.lent',k,'2026-03-02T09:00:00Z',None)],'events')

# --- T9: a second server. The follower reads the same clock file as the first server and always gets `--listen` for a port of its own.
class Follower(Desk):
    def __init__(s,first,url=None,token='admin-token-1',new=True):
        super().__init__(); s.first=first; s.clock=first.clock; s.token_=token; s.url=url or f'http://127.0.0.1:{first.port}'; s.following=True; first._close.append(types.SimpleNamespace(stop=s.close))
        if new: os.remove(s.path('config.json'))
    def start(s,wait=True):
        s.stop(); env={'PATH':os.environ['PATH'],'TZ':'UTC'}; a=['serve','--listen','127.0.0.1:0']
        if s.following: a+=['--follow',s.url]; env['TOOLSHED_FOLLOW_TOKEN']=s.token_
        with open(s.top+'/serve.log','ab') as f: s.proc=subprocess.Popen(s.args(*a),stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=f,env=env)
        if not wait: return s.proc
        got=[]; t=threading.Thread(target=lambda p=s.proc: got.append(p.stdout.readline().decode()),daemon=True); t.start(); t.join(25); m=re.match(r'listening on http://\S+:(\d+)\s*$',got[0]) if got else None
        if not m: raise Fail(f'serve {"--follow " if s.following else ""}did not print its address: {got} {s.log()[-300:]!r}')
        s.port=int(m[1]); threading.Thread(target=s.proc.stdout.read,daemon=True).start(); return s
    def promote(s): s.stop(); r=s.run('promote'); s.following=False; return r
def first(d):
    """the first server keeps its address when it starts again"""
    d.config(listen=f'127.0.0.1:{port()}'); return d.start()
def caught_up(f,d,msg='',t=20):
    """the follower has the last event of the first server"""
    n=seq(d); wait(lambda:seq(f)>=n,t,f'the follower did not catch up within {t} s {msg}: it has {seq(f)} of {n}'); eq(seq(f),n,f'last event {msg}')
def equal(f,d,msg): same(answers(f,logs=True),answers(d,logs=True),msg)
def small_library(d): return d.item('Drill',copies=5,fee=200,category='Power'),d.item('Saw',copies=2,fee=300),d.member('Ada Brandt',tier='staff',email='ada.brandt@example.org',phone='030 5550101'),d.member('Bela')

# from: "copies everything from the server at that address and keeps up with it, normally within a second", "The follower answers all GET requests ... like the first server" (task.md)
@check('T9 a new follower has everything, from the snapshot and the journal, and every answer is the same')
def _(d):
    i,j,m,n=small_library(d); l=d.lend(i,n); d.run('member','block',n); d.compact(); d.later(days=9); d.run('return',l); d.run('item','edit',j,'--notes','sharp'); d.start(); f=Follower(d).start(); caught_up(f,d,'at the start'); equal(f,d,'at the start'); k=d.lend(i,m); d.member('Carl'); d.item('Rake'); d.renew(k); caught_up(f,d,'later'); equal(f,d,'later'); x,y=[answers(t,role='read') for t in(f,d)]; same(x,y,'role read'); eq(f.api('GET','/items',role=None).status,401,'without a token'); time.sleep(1.5); equal(f,d,'after a while without changes')
    d.give_back(k); t=time.time(); wait(lambda:loan(f,k)['status']=='returned',10,'a return is not there after 10 s')

# from: "The follower answers all GET requests and web pages like the first server", "the web pages show no forms for it", "Everything that changes something is refused" (task.md)
@check('T9 the pages of the follower show the same and have no forms that change something')
def _(d):
    i,j,m,n=small_library(d); l=d.lend(i,m); d.start(); f=Follower(d).start(); caught_up(f,d); w,v=f.web(),d.web(); same(pages(w,(i,j),(m,n)),pages(v,(i,j),(m,n)),'pages'); eq([r['name'] for r in w.rows('/items?q=saw','items')],['Saw'],'search')
    for p in('/loans','/items',f'/items/{i}','/members',f'/members/{m}'): eq([x.get('action') for x in w.page(p).all('form') if x.get('method','').lower()=='post' and 'logout' not in x.get('action','')],[],f'forms on {p}')
    c=w.page('/items').one('input',name='csrf')['value']; s=seq(d)
    for p,x in(('/loans/lend',{'item_id':j,'member_id':m}),('/loans/return',{'loan_id':l})): eq(w.send('POST',p,{'csrf':c,**x},follow=False).status,403,f'POST {p}')
    eq((seq(f),loan(f,l)['status']),(s,'open'),'after the posts')

# from: "Everything that changes something is refused with 403 `read_only`" (task.md)
@check('T9 the follower refuses every change in the API')
def _(d):
    i,j,m,n=small_library(d); l=d.lend(i,m); d.start(); f=Follower(d).start(); caught_up(f,d); s=seq(f)
    for p,b in(('/loans',{'item_id':j,'member_id':m}),(f'/loans/{l}/return',None),(f'/loans/{l}/renew',None),('/members',{'name':'Zoe'}),('/items',{'name':'Axe'}),(f'/members/{n}/forget',None)): eq(refusal(f.api('POST',p,b,role='admin')),(403,'read_only'),f'POST {p}')
    eq(seq(f),s,'last event'); equal(f,d,'after that'); d.give_back(l); caught_up(f,d,'and it still follows')

# from: "It sends no webhooks and no reminders" (task.md)
@check('T9 the follower sends no webhooks and no reminders, not even when the first server is away')
def _(d):
    r=d.receiver(); d.hook('books',r); i,j,m,n=small_library(d); l=d.lend(i,n); first(d); f=Follower(d).start(); d.give_back(l); d.lend(i,n); caught_up(f,d); wait(lambda:len(r.got)>1,15,'the first server sends nothing'); time.sleep(1); f.restart(); time.sleep(.5); eq([e['type'] for e in r.events()],['loan.returned','loan.lent'],'webhooks'); s=seq(d); d.kill(); d.at('2026-03-10 11:00'); f.restart(); time.sleep(2); eq((len(r.got),seq(f)),(2,s),'webhooks and last event of the follower on a day with a reminder'); d.start(); wait(lambda:r.events('loan.overdue'),15,'no reminder from the first server'); caught_up(f,d); time.sleep(1); eq(len(r.events('loan.overdue')),1,'reminders'); equal(f,d,'after the reminder')

# from: "`/healthz` of the follower has `following` (the address) and `behind` (number of changes it still has to take over, `null` while the first server cannot be reached)" (task.md)
@check('T9 healthz says whom it follows and how far behind it is')
def _(d):
    i,j,m,n=small_library(d); first(d); f=Follower(d).start(); h=lambda:f.api('GET','/healthz',role=None,want=200).json; caught_up(f,d); wait(lambda:h().get('behind',1)==0,15,f'behind does not become 0: {h()}'); eq((h().get('following') or '').rstrip('/'),f.url,'following'); d.kill(); wait(lambda:h().get('behind',1) is None,20,f'behind does not become null: {h()}'); ok('behind' in h(),'behind is missing'); eq(h()['status'],'ok','status'); d.start(); d.lend(i,m); wait(lambda:h().get('behind')==0 and seq(f)==seq(d),25,f'behind does not become 0 again: {h()}')

# from: "When the first server is away or restarted the follower goes on answering, and catches up by itself later", "after its own restart or hard kill" (task.md)
@check('T9 the first server is killed and comes back, again and again: the follower answers and catches up')
def _(d):
    i,j,m,n=small_library(d); first(d); f=Follower(d).start(); caught_up(f,d)
    for k in range(3):
        l=d.lend(i,m); caught_up(f,d,f'round {k}'); d.kill(); t=time.time(); eq(loan(f,l)['status'],'open','the loan on the follower'); eq(f.web().page(f'/items/{i}').one('dd',cls='available').text(),'4 of 5','page of the follower'); ok(time.time()-t<8,f'the answers took {time.time()-t:.1f} s')
        if k: f.restart(hard=k==1); eq(loan(f,l)['status'],'open','after its own restart, the first server is away')
        d.run('lend',j,m); d.run('return',f'L-{3*k+2:05}'); d.start(); d.lend(i,n); d.give_back(l); d.give_back(f'L-{3*k+3:05}'); caught_up(f,d,f'after round {k}'); equal(f,d,f'after round {k}')

# from: "catches up by itself later, also after either of them ran `compact`" (task.md)
@check('T9 compact on the first server or on the follower breaks nothing')
def _(d):
    i,j,m,n=small_library(d); first(d); f=Follower(d).start(); caught_up(f,d); l=d.lend(i,m); caught_up(f,d); d.compact(); d.give_back(l); caught_up(f,d,'compact while it follows'); equal(f,d,'compact while it follows'); f.stop(); l=d.lend(i,m); d.compact(); d.renew(l); d.compact(); d.lend(j,n); f.start(); caught_up(f,d,'two compacts while it was off'); equal(f,d,'two compacts while it was off'); f.compact(); d.give_back(l); caught_up(f,d,'its own compact'); equal(f,d,'its own compact'); f.stop(); f.run('compact'); d.compact(); d.member('Zoe'); f.start(); caught_up(f,d,'both ran compact'); equal(f,d,'both ran compact'); f.stop(); verified(f)

# from: "catches up by itself later ... after its own restart or hard kill" (task.md), "`toolshed verify` compares all of this" (docs/journal.md)
@check('T9 the follower is killed again and again while it takes over changes: nothing is missing, nothing is there twice')
def _(d):
    d.many_items([dict(name=f'Item {n}',copies=9) for n in range(150)]); d.many_members([dict(name=f'Member {n}',tier='staff') for n in range(30)]); d.start(); f=Follower(d); stop=threading.Event(); done=[]
    def work():
        while not stop.is_set() and len(done)<270: n=len(done); done.append(d.lend(f'I-{n%150+1:04}',f'M-{n%30+1:04}')); time.sleep(.005)
    t=threading.Thread(target=work,daemon=True); hush(t); t.start()
    try:
        for k in range(6): f.start(); time.sleep(random.Random(k).uniform(.01,.3)); f.kill()
    finally: stop.set(); t.join(30)
    f.start(); caught_up(f,d); same(answers_short(f),answers_short(d),'in the end'); f.stop(); verified(f)
def answers_short(d): g=lambda p:d.api('GET',p,want=200).json; return {p:g(p) for p in LISTS+REPORTS+('/items/I-0001/log?limit=200','/members/M-0001/log?limit=200')}

# from: "in a data directory of its own (new, or one that followed the same server before)", "A directory that has data from somewhere else is refused with exit code 1" (task.md)
@check('T9 only a new directory or one of the same server is taken, others are refused and not touched')
def _(d):
    i,j,m,n=small_library(d); d.start(); f=Follower(d); os.rmdir(f.dir); f.start(); caught_up(f,d,'in a directory that did not exist'); f.restart(); caught_up(f,d,'a second time')
    e=other(d); [e.item(x) for x in('Tent','Bench','Pump','Hose','Rope','Lamp')]; e.start(); g=Follower(d,new=False); g.item('Own item'); f.stop(); f.url=f'http://127.0.0.1:{e.port}'
    for x,what in((g,'a library of its own'),(f,'followed another server')):
        a=files(x); p=x.start(wait=False)
        try: c=p.wait(20)
        except subprocess.TimeoutExpired: raise Fail(f'{what}: serve --follow goes on running')
        eq(c,1,f'{what}: exit code'); x.proc=None; eq({k:b for k,b in files(x).items() if k in a},a,f'{what}: files')

# from: "The token (role `admin` on the first server) is in the environment variable `TOOLSHED_FOLLOW_TOKEN`; the program does not write this variable to a file, the log or a page (the settings that are copied from the first server contain its tokens as before)" (task.md)
@check('T9 the token for following is not in the files or the log, and without a valid one nothing is copied')
def _(d):
    # The settings that come along contain all tokens, this one too: the file with the settings is not looked at.
    small_library(d); d.start(); f=Follower(d).start(); caught_up(f,d); f.restart(); caught_up(f,d); f.compact(); caught_up(f,d); eq((traces(f,'admin-token-1'),'admin-token-1' in f.log()),([],False),'the token in files and log'); g=Follower(d,token='wrong-token-1'); g.start(wait=False); end=time.time()+3
    while g.proc.poll() is None and time.time()<end: time.sleep(.05)
    eq(traces(g,'Brandt'),[],'copied with a wrong token'); g.kill()

# from: "A member who is forgotten on the first server is forgotten on the follower too, in all its files" (task.md)
@check('T9 a member forgotten on the first server is in no file of the follower, running, off or after compact')
def _(d):
    who=('Brandt','ada.brandt','5550101','Carlsson','carl@'); i,j,m,n=small_library(d); c=d.member('Carl Carlsson',email='carl@example.org'); l=d.lend(i,m); first(d); f=Follower(d).start(); caught_up(f,d); ok(traces(f,'Brandt'),'the follower has no copy of the member'); f.compact(); d.give_back(l); caught_up(f,d); d.api('POST',f'/members/{m}/forget',role='admin',want=200); caught_up(f,d); wait(lambda:not traces(f,*who[:3]),10,f'while it runs: {traces(f,*who[:3])}'); equal(f,d,'answers')
    f.kill(); d.api('POST',f'/members/{c}/forget',role='admin',want=200); d.compact(); f.start(); caught_up(f,d,'was off'); wait(lambda:not traces(f,*who),10,f'was off while the second was forgotten: {traces(f,*who)}'); equal(f,d,'answers'); f.stop(); verified(f)

# from: "`toolshed promote`, on the directory of a follower that is not running, makes it an ordinary data directory: `serve` then goes on with the next number" (task.md), "3 | the data directory is in use by another process" (README.md)
@check('T9 after promote the follower is an ordinary library that goes on where the first one stopped')
def _(d):
    i,j,m,n=small_library(d); l=d.lend(i,m); d.start(); f=Follower(d).start(); caught_up(f,d); eq(f.cli('promote').code,3,'promote while it is running'); a,s=answers(d,logs=True),seq(d); d.kill(); f.kill(); f.promote(); eq([e['id'] for e in f.json('loan','list')],[l],'command line'); f.start(); same(answers(f,logs=True),a,'after promote'); k=f.lend(j,n); eq((k,seq(f)),('L-00002',s+1),'next loan and next event'); f.give_back(l); w=f.web(); eq(w.post('/loans/return',{'loan_id':k},follow=False).status,303,'returning on the page'); h=f.api('GET','/healthz',role=None).json; ok(not h.get('following'),f'healthz still says {h}'); f.restart(hard=True); eq(total(f,'/loans?status=open'),0,'after kill -9'); f.stop(); verified(f)

# from: "sends the ... webhooks that the first server had not sent as far as the follower knew" (task.md), "ID of the delivery ... the same for every attempt" (docs/api.md)
@check('T9 after promote the open webhooks are sent, those delivered long before are not')
def _(d):
    r=d.receiver(); d.hook('books',r); i,j,m,n=small_library(d); first(d); f=Follower(d).start(); l=d.lend(i,m); wait(lambda:r.got,15,'the first server sends nothing'); time.sleep(.5); r.status=500; d.lend(j,n); wait(lambda:len({e['id'] for e in r.events()})==2,15,'the first server does not send the second event'); caught_up(f,d); time.sleep(4); d.kill(); f.stop(); a,b=[e['id'] for e in r.events()][0],r.got[-1][1]['x-toolshed-delivery']; k=len(r.got); r.status=200; f.promote(); f.start()
    wait(lambda:len(r.got)>k or d.later(minutes=10),30,'the open webhook does not arrive',every=.4); eq(r.got[k][1]['x-toolshed-delivery'],b,'ID of the delivery'); f.give_back(l); wait(lambda:r.events('loan.returned'),15,'nothing new arrives'); ok(a not in [e['id'] for e in r.events()[k:]],'the event delivered long before is sent again')

# from: "sends the reminders ... that the first server had not sent as far as the follower knew" (task.md), "a loan is overdue, once per loan and day" (docs/api.md)
@check('T9 after promote the reminder of the day is sent if the first server did not get to it, and not a second time')
def _(d):
    r=d.receiver(); d.hook('mailer',r,['loan.overdue']); i,j,m,n=small_library(d); l=d.lend(i,n); d.start(); f=Follower(d).start(); d.at('2026-03-10 09:30'); wait(lambda:r.got,15,'the first server sends no reminder'); caught_up(f,d); time.sleep(3); d.stop(); f.promote(); f.start(); time.sleep(1.5); eq(len({e['id'] for e in r.events()}),1,'reminders on the day the first server had sent it'); f.stop(); d.at('2026-03-11 09:30'); f.start(); wait(lambda:len({e['id'] for e in r.events()})>1,15,'no reminder on the next day'); time.sleep(.5); eq(sorted(dict((e['id'],e['data']['day']) for e in r.events()).values()),['2026-03-10','2026-03-11'],'days of the reminders')

# from: "Settings and tokens come along with the copy; a change of the first server's settings reaches the follower at its next start" (task.md)
@check('T9 changed settings of the first server reach the follower at its next start')
def _(d):
    d.config(name='Shed One',page_size=2); [d.item(f'Item {k}') for k in range(5)]; first(d); f=Follower(d).start(); caught_up(f,d); g=lambda t:(len(t.api('GET','/items',want=200).json['data']),'Shed One' in t.http('GET','/login').text); eq(g(f),(2,True),'settings of the first server'); d.config(name='Shed Two',page_size=4,tokens=d.cfg['tokens']+[{'name':'new','token':'new-token-1','role':'read'}]); d.restart(); f.restart(); caught_up(f,d); wait(lambda:g(f)==(4,False),10,f'page size and old name after the restart: {g(f)}'); eq(f.api('GET','/items',token='new-token-1').status,200,'a new token'); d.kill(); f.restart(); eq(g(f),(4,False),'started without the first server')

class Proxy:
    """stands between follower and first server and notes what is asked for"""
    def __init__(s,to):
        s.to=to; s.sent=[]; s.sock=socket.create_server(('127.0.0.1',0)); s.port=s.sock.getsockname()[1]; threading.Thread(target=s.run,daemon=True).start()
    def run(s):
        while True:
            try: c,_=s.sock.accept()
            except OSError: return
            try: o=socket.create_connection(('127.0.0.1',s.to))
            except OSError: c.close(); continue
            n=len(s.sent); s.sent.append(b''); threading.Thread(target=s.pipe,args=(c,o,n),daemon=True).start(); threading.Thread(target=s.pipe,args=(o,c,None),daemon=True).start()
    def pipe(s,a,b,n):
        try:
            while x:=a.recv(65536):
                if n is not None: s.sent[n]+=x
                b.sendall(x)
        except OSError: pass
        for y in(a,b):
            try: y.shutdown(socket.SHUT_RDWR)
            except OSError: pass
    def stop(s): s.sock.close()
    def requests(s): return sorted({(m[1].decode(),m[2].decode()) for b in list(s.sent) for m in re.finditer(rb'(GET|POST) (\S+) HTTP/1\.1\r\n',b)})

# from: "The token (role `admin` on the first server)" (task.md), "The role `read` does not get them ... This holds for every answer that is about a member or names one" (docs/api.md)
@check('T9 what the follower asks for is not given to the roles read and desk')
def _(d):
    small_library(d); d.start(); p=Proxy(d.port); d._close.append(p); f=Follower(d,url=f'http://127.0.0.1:{p.port}').start(); caught_up(f,d); d.lend('I-0001','M-0001'); caught_up(f,d); f.kill(); rs=p.requests(); ok(rs,'the follower asks for nothing at the address it was given')
    for (how,path),(token,words) in itertools.product(rs[:12],((TOKENS['read'],('Brandt','ada.brandt','5550101','admin-token-1')),(TOKENS['desk'],('admin-token-1',)),('nobody-token',('Brandt','I-0001','admin-token-1')))):
        with socket.create_connection(('127.0.0.1',d.port)) as c:     # the answer may be one that never ends
            c.sendall(f'{how} {path} HTTP/1.1\r\nHost: x\r\nAuthorization: Bearer {token}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n'.encode()); c.settimeout(1.5); b=b''
            try:
                while (x:=c.recv(65536)) and len(b)<3e6: b+=x
            except OSError: pass
        eq([w for w in words if w.encode() in b],[],f'{how} {path.split("?")[0]} with the token {token}')

# --- T10: tokens with categories
GT='garden-token-1'
def garden(d,cats=('Garden',),role='desk',name='garden',token=GT): d.config(tokens=d.cfg['tokens']+[{'name':name,'token':token,'role':role,'categories':list(cats)}])
def story(d,all):
    """some weeks in the garden group; with `all` also what happened in the rest of the library. It ends on 2026-03-20 before the hour of the reminders."""
    garden(d); [d.item(n,copies=c,fee=f,category='Garden',tags=['green']) for n,c,f in(('Rake',3,200),('Spade',1,300),('Mower',2,900))]
    if all: d.item('Lathe',copies=4,fee=500,category='Workshop',notes='not for the garden'); d.item('Green vise',fee=700,tags=['green'])
    [d.member(n,tier=t,email=f'{n.split()[0].lower()}@example.org') for n,t in(('Ada Brandt','plus'),('Bela Moreno','staff'),('Carl Nowak','basic'))]; r=lambda *a:d.run(*a); r('lend','I-0001','M-0001'); r('lend','I-0002','M-0002'); r('lend','I-0001','M-0003')
    if all: r('lend','I-0004','M-0001'); r('lend','I-0004','M-0002'); r('lend','I-0005','M-0002')
    d.at('2026-03-05'); r('return','L-00002')
    if all: r('return','L-00005')
    d.at('2026-03-12'); r('renew','L-00001')
    if all: r('renew','L-00004'); r('return','L-00006'); r('item','edit','I-0004','--fee','6')
    r('member','block','M-0002'); d.at('2026-03-20 08:00'); return d
def pair(d): e=other(d); return story(d,True).start(),story(e,False).start()
def view(d,*paths,**kw): return {p:d.api('GET',p,want=200,**{'token':GT,**kw}).json for p in paths}

# from: "For such a token only items of these categories exist, with their loans ... missing in lists, totals, search" (task.md)
@check('T10 items and loans: the lists are the same as in a library that has nothing else')
def _(d):
    a,b=pair(d); ps=['/items','/items?q=garden','/items?q=green','/items?sort=-fee&limit=2','/items?available=false','/items?retired=all','/items?category=workshop','/items/I-0001','/loans','/loans?status=open','/loans?status=overdue&limit=1','/loans?status=returned','/loans?member=M-0002','/loans?item=I-0004','/loans?sort=-lent&limit=1','/loans/L-00001']; x=view(b,*ps); eq((x['/items']['total'],x['/loans']['total']),(3,3),'the small library'); same(view(a,*ps),x,'')
    seen=[]; c=''
    for _ in range(9):
        y=a.api('GET',f'/loans?limit=1&cursor={urllib.parse.quote(c)}',token=GT,want=200).json; seen+=[l['id'] for l in y['data']]; c=y['next_cursor']
        if not c: break
    eq(seen,['L-00001','L-00002','L-00003'],'page by page')

# from: "Members are visible as the role allows. Their numbers of loans, loan lists ... only count what the token may see" (task.md)
@check('T10 members: all are there, their numbers of loans count only the own categories')
def _(d): a,b=pair(d); ps=['/members','/members?sort=-name&limit=2','/members?q=moreno','/members/M-0001','/members/M-0002','/members/M-0003']; x=view(b,*ps); eq([pick(m,'open_loans','overdue_loans') for m in x['/members']['data']],[(1,0),(0,0),(1,1)],'the small library'); same(view(a,*ps),x,''); eq([m['open_loans'] for m in view(a,'/members',token=None)['/members']['data']],[2,0,1],'a token without categories')

# from: "missing in lists, totals, search, select fields, reports, CSV files" (task.md)
@check('T10 reports: sums, rows and CSV files are those of the own categories')
def _(d):
    a,b=pair(d)
    for p in(*REPORTS,'/reports/revenue?from=2026-03-01&to=2026-03-31','/reports/usage?from=2026-03-02'): x,y=[t.api('GET',p,token=GT,want=200).json for t in(a,b)]; eq(x,y,p); q=p+('&' if '?' in p else '?')+'format=csv'; x,y=[t.api('GET',q,token=GT,want=200).text for t in(a,b)]; eq(x,y,q)

# from: "missing in ... pages", "Their numbers of loans, loan lists, logs and pages only count what the token may see" (task.md)
@check('T10 the web pages show only the own categories')
def _(d):
    a,b=pair(d); v,w=[web_as(t,GT) for t in(a,b)]; its=('I-0001','I-0002','I-0003'); ms=('M-0001','M-0002','M-0003'); same(pages(v,its,ms),pages(w,its,ms),'pages')
    for p in('/items','/items?q=green','/items?sort=-fee','/loans','/members'): x,y=v.page(p),w.page(p); eq((pager(x),table(x,p[1:].split('?')[0])),(pager(y),table(y,p[1:].split('?')[0])),p)
    eq([v.get(p).status for p in('/items/I-0004','/items/I-0005')],[404,404],'pages of other items'); eq([v.post(p,x).status for p,x in(('/loans/return',{'loan_id':'L-00004'}),('/loans/lend',{'item_id':'I-0004','member_id':'M-0001'}))],[404,404],'forms with other loans and items')

# from: "with their loans, reservations and log entries", "logs ... only count what the token may see" (task.md)
@check('T10 the logs of items and members name nothing from other categories')
def _(d):
    a,b=pair(d); cut=lambda t,p:[{k:v for k,v in e.items() if k!='seq'} for e in t.api('GET',p,token=GT,want=200).json['data']]
    for p in('/items/I-0001/log','/members/M-0001/log','/members/M-0002/log','/members/M-0003/log'): x=cut(a,p); eq(x,cut(b,p),p); eq(a.api('GET',p+'?limit=1',token=GT).json['total'],len(x),f'total of {p}')
    eq(len(cut(b,'/members/M-0002/log')),4,'the small library: added, lent, returned, blocked')

# from: "Anything else is answered as if it was not there: ... `not_found` when it is asked for by ID" (task.md)
@check('T10 by ID, other items and loans get the same answer as if they did not exist')
def _(d):
    garden(d,role='admin'); i,j=d.item('Rake',category='Garden'),d.item('Lathe',category='Workshop',copies=3); m=d.member('Ada'); d.start(); l=d.lend(j,m); s=seq(d); ask=lambda how,p,b=None:d.api(how,p,b,token=GT)
    for how,p in(('GET','/items/ID'),('GET','/items/ID/log'),('GET','/loans/ID'),('POST','/loans/ID/return'),('POST','/loans/ID/renew')): x,y=('I-0002','I-0077') if 'items' in p else (l,'L-00077'); a,b=ask(how,p.replace('ID',x)),ask(how,p.replace('ID',y)); eq((a.status,a.text.replace(x,'ID')),(404,b.text.replace(y,'ID')),f'{how} {p}')
    a,b=[ask('POST','/loans',{'item_id':x,'member_id':m}) for x in(j,'I-0077')]; eq((a.status,a.text.replace(j,'ID')),(404,b.text.replace('I-0077','ID')),'lending'); eq((seq(d),loan(d,l)['status']),(s,'open'),'last event and loan'); lend(d,i,m,want=201,token=GT); eq(ask('POST','/loans/L-00002/return').status,200,'its own loan')

# from: "The rules of the desk (loan limit, overdue, already borrowed) still look at all loans; the refusal does not tell which loan is the reason" (task.md)
@check('T10 loans in other categories count for the limit and as overdue, and the refusal does not give them away')
def _(d):
    garden(d); i,j=d.item('Rake',category='Garden',copies=9),d.item('Lathe',category='Workshop',copies=9); m,n=d.member('Ada'),d.member('Bela'); d.start(); a=[d.lend(j,m) for _ in range(3)]; b=d.lend(j,n); r=lend(d,i,m,token=GT); eq(refusal(r),(409,'loan_limit'),'three loans in the workshop'); d.at('2026-03-12'); q=lend(d,i,n,token=GT); eq(refusal(q),(409,'member_overdue'),'an overdue loan in the workshop'); eq([w for w in(*a,b,j,'Lathe','Workshop','2026-03-09') if w in r.text+q.text],[],'in the refusals'); x=web_as(d,GT).post('/loans/lend',{'item_id':i,'member_id':n}); eq((x.status,[w for w in(b,'Lathe') if w in x.text]),(409,[]),'on the page')

# from: "A token with `admin` and `categories` can add and change only items inside its categories", "What concerns the whole library is refused with 403 `forbidden`: forgetting ... members" (task.md)
@check('T10 an admin with categories adds items only there and cannot forget members')
def _(d):
    garden(d,role='admin'); m=d.member('Ada Brandt'); d.start(); s=seq(d); add=lambda **k:d.api('POST','/items',k,token=GT)
    for k in({'name':'Lathe','category':'Workshop'},{'name':'Axe'},{'name':'Hose','category':'Garden tools'}): eq(refusal(add(**k)),(403,'forbidden'),f'adding {k}')
    eq(refusal(d.api('POST',f'/members/{m}/forget',token=GT)),(403,'forbidden'),'forget'); eq((seq(d),d.api('GET',f'/members/{m}').json['name']),(s,'Ada Brandt'),'after that'); eq([add(name='Rake',category=c).status for c in('Garden','garden')],[201,201],'inside'); eq(d.api('POST',f'/members/{m}/forget',role='admin').status,200,'an admin without categories')

# from: "When the category of an item changes, it moves with its whole history to the tokens of the new category at once" (task.md)
@check('T10 an item that changes its category takes its whole history along')
def _(d):
    garden(d); garden(d,['Workshop'],name='shop',token='shop-token-1'); i,j=d.item('Pump',category='Garden',fee=200,copies=2),d.item('Rake',category='Garden'); m=d.member('Ada'); l=d.lend(i,m); d.later(days=2); d.run('return',l); d.run('lend',i,m); d.start()
    def look(t): g=lambda p:d.api('GET',p,token=t,want=200).json; u=[x for x in g('/reports/usage')['items'] if x['item_id']==i]; return g('/items?q=pump')['total'],g('/loans')['total'],g('/reports/revenue')['fee_cents'],bool(u) and u[0]['lent'],g(f'/members/{m}')['open_loans'],len([e for e in g(f'/members/{m}/log')['data'] if e.get('item_id')==i]),d.api('GET',f'/items/{i}/log',token=t).status
    full,none=(1,2,400,2,1,3,200),(0,0,0,False,0,0,404); eq((look(GT),look('shop-token-1')),(full,none),'before'); offline(d,'item','edit',i,'--category','Workshop'); eq((look(GT),look('shop-token-1')),(none,full),'after the move'); eq(d.api('POST',f'/loans/L-00002/return',token=GT).status,404,'the garden returns it'); eq(d.api('POST',f'/loans/L-00002/return',token='shop-token-1').status,200,'the workshop returns it'); offline(d,'item','edit',i,'--category','Garden'); eq(look(GT)[:2],(1,2),'and back')

# from: "Anything else is answered as if it was not there: missing in ... pages" (task.md)
@check('T10 two people look at the same address: everybody gets their own list')
def _(d):
    garden(d); garden(d,['Workshop'],name='shop',token='shop-token-1'); d.item('Rake',category='Garden'); d.item('Lathe',category='Workshop'); d.start(); a,g,s=d.web(),web_as(d,GT),web_as(d,'shop-token-1'); n=lambda w,p:[r['name'] for r in w.rows(p,'items')]
    for p in('/items','/items?q=a','/items?sort=-name'): eq([sorted(n(w,p)) for w in(a,g,s,g,a)],[['Lathe','Rake'],['Rake'],['Lathe'],['Rake'],['Lathe','Rake']],p)

# from: "Anything else is answered as if it was not there" (task.md), "`POST /loans/lend` ... 303 to `/loans?done=<loan>`" (docs/api.md)
@check('T10 the confirmation of a loan is not shown to a token that must not see it')
def _(d): garden(d); i,j=d.item('Rake',category='Garden',copies=2),d.item('Lathe',category='Workshop'); m=d.member('Ada'); d.start(); d.lend(j,m); w=web_as(d,GT); r=w.post('/loans/lend',{'item_id':i,'member_id':m}); eq(r.url.split('?')[0],'/loans','after lending'); has(r.dom.one('p',cls='notice').text(),'Rake','the own loan'); t=w.get('/loans?done=L-00001').text; ok('Lathe' not in t,'the page names the item of the other category')

# from: "A hook may have `categories` too, and then gets only events of these items; events about members only are not sent to it" (task.md)
@check('T10 a hook with categories gets the events of these items and their loans, and no others')
def _(d):
    a,g=d.receiver(),d.receiver(); d.hook('all',a); d.hook('garden',g); d.cfg['hooks'][1]['categories']=['garden']; d.config(); i,j=d.item('Rake',category='Garden',copies=3),d.item('Lathe',category='Workshop',copies=3); m=d.member('Ada'); d.start(); ls=[d.lend(x,m) for x in(j,i)]; n=d.member('Bela'); [d.renew(l) for l in ls]; d.item('Axe'); d.item('Spade',category='GARDEN'); ls+=[d.lend(x,n) for x in(i,j)]; [d.give_back(l) for l in ls[:2]]; d.at('2026-03-12'); wait(lambda:len(a.events('loan.overdue'))==2,20,'the reminders do not arrive'); wait(lambda:g.events('loan.overdue'),15,'no reminder for the garden'); time.sleep(.5)
    eq([(e['type'],e['data']['id']) for e in g.events()],[('loan.lent',ls[1]),('loan.renewed',ls[1]),('item.added','I-0004'),('loan.lent',ls[2]),('loan.returned',ls[1]),('loan.overdue',ls[2])],'events for the garden'); eq(len(a.events()),13,'events for the hook without categories')

# from: "compared as in the filter of the API", "Without `categories` a token works as today; an empty list is an error in the settings" (task.md)
@check('T10 categories are compared as in the filter, and an empty list is an error')
def _(d):
    garden(d,['gärten','Power tools']); [d.item(n,category=c) for n,c in(('A','GÄRTEN'),('B','Gaerten'),('C','power tools'),('D','Power'),('E',''),('F','Gärten 2'))]; d.start(); ids=lambda p,**kw:[x['id'] for x in d.api('GET',p,want=200,**kw).json['data']]; want=sorted(x for c in('gärten','Power tools') for x in ids('/items?category='+urllib.parse.quote(c))); eq(ids('/items',token=GT),want,'items, compared with the filter of the API'); eq(total(d,'/items'),6,'a token without categories'); d.stop(); d.cfg['tokens'][-1]['categories']=[]; d.config(); r=d.cli('item','list'); eq(r.code,1,'an empty list'); has(r.err,'categories','the message')

# from: "Members are visible as the role allows" (task.md), "a name is shortened to the first name and an initial" (docs/api.md)
@check('T10 the role read with categories sees neither other items nor full names')
def _(d):
    garden(d,role='read'); i,j=d.item('Rake',category='Garden'),d.item('Lathe',category='Workshop'); m=d.member('Ada Brandt',email='ada@example.org'); d.start(); [d.lend(x,m) for x in(i,j)]; d.at('2026-03-12'); g=lambda p:d.api('GET',p,token=GT,want=200); eq([pick(x,'item_name','member_name') for x in g('/loans').json['data']],[('Rake','Ada B.')],'loans'); eq([pick(x,'item_name','member_name') for x in g('/reports/overdue').json['loans']],[('Rake','Ada B.')],'overdue'); t=''.join(g(p).text for p in('/items','/loans','/members',f'/members/{m}/log','/reports/overdue?format=csv','/reports/usage')); eq([w for w in('Brandt','example.org','Lathe','L-00002') if w in t],[],'anywhere'); eq(lend(d,i,m,token=GT).status,403,'lending')

# --- T11: kits
def kit(d,name,parts,want=201,**kw): return d.api('POST','/kits',{'name':name,'parts':[{'item_id':i,'copies':n} for i,n in parts]},want=want,**{'role':'admin',**kw})
def klend(d,k,m,want=201,**kw): return d.api('POST',f'/kits/{k}/loans',{'member_id':m},want=want,**kw)
def kitted(d,k,m): return [l['id'] for l in klend(d,k,m).json['loans']]
def getkit(d,k): return d.api('GET',f'/kits/{k}',want=200).json
def krows(x): return x['data'] if 'data' in x else x.get('kits')     # the name of the list is not in the text
def party(d,tents=2,**kw): return d.item('Party tent',copies=tents,fee=333),d.item('Bench',copies=8,fee=117),d.item('Table',copies=4,fee=56)
def net(x): return (x*8+5)//10
def fees(d,ls): return [loan(d,l)['fee_cents'] for l in ls]

# from: "creates a kit: `id` (like `K-0001`), `name`, `parts`, `available` (how many complete kits could be lent to anybody now), `retired`", "(role `admin`)" (task.md)
@check('T11 a kit in the API: create, show, list, how many can be lent, roles')
def _(d):
    t,b,c=party(d); m=d.member('Ada',tier='staff'); d.start(); ps=[(t,1),(b,4),(c,1)]; r=kit(d,'Party set',ps).json; eq(pick(r,'id','name','available','retired'),('K-0001','Party set',2,False),'answer'); eq([pick(p,'item_id','copies') for p in r['parts']],ps,'parts'); eq(getkit(d,'K-0001'),r,'GET'); eq(krows(d.api('GET','/kits',role='read',want=200).json),[r],'list'); eq([kit(d,'X',ps,want=None,role=x).status for x in('desk','read')],[403,403],'other roles'); eq(d.api('GET','/kits/K-0009').status,404,'unknown'); [d.lend(b,m) for _ in range(2)]; eq(getkit(d,'K-0001')['available'],1,'6 benches left'); [d.lend(b,m) for _ in range(3)]; eq(getkit(d,'K-0001')['available'],0,'3 benches left')

# from: "`name` and `parts` (..., 1 to 20 different items that exist)" (task.md), "422 | `invalid` | a field has a value that is not allowed" (docs/api.md)
@check('T11 a kit needs a name and 1 to 20 different items with at least one copy')
def _(d):
    d.many_items([dict(name=f'Item {n}',copies=3) for n in range(22)]); d.start(); it=lambda n:[(f'I-{k:04}',1) for k in range(1,n+1)]; s=seq(d)
    for what,(n,p) in {'no name':('',it(2)),'no parts':('A',[]),'21 items':('A',it(21)),'an item twice':('A',[('I-0001',1),('I-0002',1),('I-0001',1)]),'0 copies':('A',[('I-0001',0)]),'-1 copies':('A',[('I-0001',-1)])}.items(): r=kit(d,n,p,want=None); eq((r.status in(400,422),seq(d)),(True,s),f'{what}: status {r.status}')
    eq(len(kit(d,'Big',it(20)).json['parts']),20,'20 items')

# from: "lend all copies as one change: one loan per copy", "It answers 201 with `{"kit_id":..., "loans":[...]}`; each loan has `kit_id`", "they can be returned one by one, and each counts" (task.md)
@check('T11 lending a kit makes one ordinary loan for every copy')
def _(d):
    t,b,c=party(d); m=d.member('Ada',tier='plus'); d.start(); k=kit(d,'Party set',[(t,1),(b,4),(c,2)]).json['id']; eq(klend(d,k,m,want=None,role='read').status,403,'role read'); r=klend(d,k,m).json; eq((r['kit_id'],sorted(l['item_id'] for l in r['loans'])),(k,[t]+[b]*4+[c]*2),'answer'); a=d.api('GET','/loans?limit=200').json['data']; eq([pick(l,'id','kit_id','member_id','due_on','status') for l in a],[(l['id'],k,m,'2026-03-16','open') for l in sorted(r['loans'],key=lambda l:l['id'])],'loans'); eq([item(d,x)['available'] for x in(t,b,c)],[1,4,2],'copies')
    eq(d.api('GET',f'/members/{m}').json['open_loans'],7,'open loans of the member'); d.give_back([l['id'] for l in a if l['item_id']==b][0]); eq((item(d,b)['available'],total(d,'/loans?status=open')),(5,6),'one bench is back'); eq({x['item_id']:x['lent'] for x in d.api('GET','/reports/usage').json['items']},{b:4,c:2,t:1},'usage')

# from: "completely or not at all", "a refusal names the item in the message", "Retired parts or too few copies: `available` is 0, lending is refused with the code of that part. An item that is in a kit can be retired" (task.md)
@check('T11 one part is missing or retired: nothing is lent, and the refusal names it')
def _(d):
    t,b,c=party(d); m,n=d.member('Ada',tier='staff'),d.member('Bela',tier='staff'); d.start(); k=kit(d,'Party set',[(t,1),(b,4),(c,2)]).json['id']; [d.lend(c,n) for _ in range(3)]; s=seq(d); r=klend(d,k,m,want=None); eq(refusal(r),(409,'no_copy_left'),'one table left'); x=r.json['error']['message']; ok(c in x or 'Table' in x,f'the message does not name the table: {x!r}'); eq((seq(d),total(d,'/loans'),item(d,t)['out']),(s,3,0),'after that'); eq(getkit(d,k)['available'],0,'available'); j=kit(d,'Seats',[(b,2),(t,1)]).json['id']; offline(d,'item','retire',t); r=klend(d,j,m,want=None); eq((refusal(r),getkit(d,j)['available'],total(d,'/loans')),((409,'item_retired'),0,3),'retired tent'); x=r.json['error']['message']; ok(t in x or 'tent' in x,f'the message does not name the tent: {x!r}')

# from: "all or none, also when ... two people ask at the same moment" (task.md)
@check('T11 several people want the kit and its parts at the same moment: every kit is complete or not lent')
def _(d):
    t,b,c=party(d,tents=3); ms=[d.member(f'M {n}',tier='staff') for n in range(6)]; d.start(); k=kit(d,'Party set',[(b,3),(c,1),(t,1)]).json['id']
    for n in range(5):
        r=together([lambda m=m:klend(d,k,m,want=None) for m in ms[:4]]+[lambda m=m:lend(d,b,m) for m in ms[4:]]); bad=[x for x in r if isinstance(x,Exception)]; ok(not bad,f'{bad[:1]}'); full=[x.json['loans'] for x in r[:4] if x.status==201]; one=[x for x in r[4:] if x.status==201]; o=d.api('GET','/loans?status=open&limit=200').json['data']; eq([len(x) for x in full],[5]*len(full),f'round {n}: loans in the answers'); eq((sorted(l['id'] for l in o),len(o)),(sorted([l['id'] for x in full for l in x]+[x.json['id'] for x in one]),5*len(full)+len(one)),f'round {n}: open loans'); ok(full and max(item(d,b)['out'],3*len(full))<=8,f'round {n}: {len(full)} kits, {item(d,b)["out"]} benches out'); [d.give_back(l['id']) for l in o]

# from: "lend all copies as one change ... all or none, also when the program is killed" (task.md), "If the last line of the journal is not complete, the program was stopped while writing it" (docs/journal.md)
@check('T11 killed while a kit is lent: all loans or none',timeout=120)
def _(d):
    t,b,c=party(d); m=d.member('Ada',tier='staff'); d.start(); k=kit(d,'Party set',[(t,1),(b,4),(c,2)]).json['id']; look=lambda:(sorted(l['item_id'] for l in d.api('GET','/loans?status=open&limit=200').json['data']),[item(d,x)['out'] for x in(t,b,c)])
    for n in range(5):
        x=threading.Thread(target=lambda:klend(d,k,m,want=None),daemon=True); hush(x); x.start(); time.sleep(.001+.002*n); d.kill(); x.join(20); d.start(); s=look(); ok(s in(([],[0,0,0]),([t]+[b]*4+[c]*2,[1,4,2])),f'round {n}: loans and copies {s}'); [d.give_back(l['id']) for l in d.api('GET','/loans?status=open').json['data']]
    d.stop()
    def state(): d.start(); s=look(); d.kill(); return s
    cut_journal(d,lambda:d.run('kit','lend',k,m),state,'kit lend')

# from: "Only the limit counts a kit as one loan as long as something of it is out" (task.md), "A member can have 3 ... loans at a time" (README.md)
@check('T11 for the limit a kit is one loan until its last part is back')
def _(d):
    t,b,c=party(d); i=d.item('Drill',copies=9); m,n=d.member('Ada'),d.member('Bela'); d.start(); k=kit(d,'Seats',[(b,4)]).json['id']; ls=kitted(d,k,m); [d.lend(i,m) for _ in range(2)]; eq(refusal(lend(d,i,m)),(409,'loan_limit'),'a kit and two loans'); [d.give_back(l) for l in ls[:3]]; eq(refusal(lend(d,i,m)),(409,'loan_limit'),'one bench of it is still out'); d.give_back(ls[3]); x=d.lend(i,m); eq(refusal(klend(d,k,m,want=None)),(409,'loan_limit'),'a kit as the fourth loan'); d.give_back(x); d.restart(hard=True); eq(len(kitted(d,k,m)),4,'a kit as the third loan'); d.compact(); eq(refusal(lend(d,i,m)),(409,'loan_limit'),'after compact')

# from: "The rules are those for lending each copy" (task.md), "Refusals, all 409, in the order they are checked" (docs/api.md)
@check('T11 who may not borrow gets no kit either, and a retired kit is not lent')
def _(d):
    t,b,c=party(d); m,n,o=[d.member(x) for x in('Ada','Bela','Carl')]; d.run('lend',c,n); d.run('member','block',m); d.start(); k=kit(d,'Seats',[(b,2),(c,1)]).json['id']; eq(refusal(klend(d,k,m,want=None)),(409,'member_blocked'),'blocked'); d.at('2026-03-12'); eq(refusal(klend(d,k,n,want=None)),(409,'member_overdue'),'overdue'); eq(klend(d,k,'M-0099',want=None).status,404,'unknown member'); ls=kitted(d,k,o); d.api('DELETE',f'/kits/{k}',role='desk',want=403); d.api('DELETE',f'/kits/{k}',role='admin',want=204); eq(pick(getkit(d,k),'retired','available'),(True,0),'the retired kit'); [d.give_back(l) for l in ls]; eq((klend(d,k,o,want=None).status,total(d,'/loans?status=open')),(409,1),'lending it'); d.compact(); eq((getkit(d,k)['retired'],kit(d,'Seats',[(b,2)]).json['id']),(True,'K-0002'),'the next kit after compact')

# from: "A kit costs 20 percent less ... rounded to the nearest cent. This applies only if all loans of the kit came back on the same day of the library; until then the loans show the fee without it, and when the last one comes back in time all of them change" (task.md)
@check('T11 the last part comes back on the same day: all fees go down, in loans, reports and after kill -9')
def _(d):
    t,b,c=party(d); m=d.member('Ada',tier='staff'); d.start(); k=kit(d,'Set',[(t,1),(b,2),(c,1)]).json['id']; ls=kitted(d,k,m); d.at('2026-03-05'); f=[3*{t:333,b:117,c:56}[loan(d,l)['item_id']] for l in ls]; rev=lambda:pick(d.api('GET','/reports/revenue').json,'returns','fee_cents'); eq([d.give_back(l) for l in ls[:3]],f[:3],'fees while one part is out'); eq((fees(d,ls[:3]),rev()),(f[:3],(3,sum(f[:3]))),'loans and revenue until then'); d.at('2026-03-05 17:00'); x=d.give_back(ls[3]); w=[net(y) for y in f]; eq((x,fees(d,ls)),(w[3],w),'fees when all are back')
    look=lambda msg:eq((rev(),[l['fee_cents'] for l in d.api('GET','/loans?status=returned&limit=200').json['data']],f'2026-03,4,{sum(w)//100}.{sum(w)%100:02}' in d.api('GET','/reports/revenue?format=csv').text),((4,sum(w)),[y for _,y in sorted(zip(ls,w))],True),msg); look('revenue, list, CSV'); d.restart(hard=True); look('after kill -9'); d.compact(); look('after compact')

# from: "This applies only if all loans of the kit came back on the same day of the library" (task.md), "The hour does not matter, only the calendar day at the library" (docs/fees.md)
@check('T11 no reduction when the parts come back on different days, and the day is the one at the library')
def _(d):
    t,b,c=party(d); m=d.member('Ada',tier='staff'); d.start(); k=kit(d,'Set',[(t,1),(b,1)]).json['id']; x,y=kitted(d,k,m),kitted(d,k,m); d.at('2026-03-05 00:30'); d.give_back(x[0]); d.at('2026-03-05 23:30'); d.give_back(x[1]); d.give_back(y[0]); d.at('2026-03-06 00:30'); d.give_back(y[1]); full=lambda ls,n:[{t:333,b:117}[loan(d,l)['item_id']]*n for l in ls]; eq(fees(d,x),[net(f) for f in full(x,3)],'half past midnight and before the next midnight'); eq(fees(d,y),[full(y,3)[0],full(y,4)[1]],'before and after midnight')

# from: "all loans of the kit came back on the same day" (task.md), "each loan has `kit_id`" (task.md)
@check('T11 the same kit lent several times: every lending is settled by itself')
def _(d):
    t,b,c=party(d); m,n=d.member('Ada',tier='staff'),d.member('Bela',tier='staff'); d.start(); k=kit(d,'Set',[(b,2)]).json['id']; a=kitted(d,k,m); o=kitted(d,k,n); d.at('2026-03-04'); d.give_back(a[0]); d.at('2026-03-05'); d.give_back(a[1]); e=kitted(d,k,m); d.at('2026-03-07'); [d.give_back(l) for l in e]; eq((fees(d,e),fees(d,a)),([net(234)]*2,[234,351]),'the second lending came back together, the first did not'); d.at('2026-03-08'); [d.give_back(l) for l in o]; eq((fees(d,o),fees(d,a),fees(d,e)),([net(702)]*2,[234,351],[net(234)]*2),'and somebody else\'s, too')

# from: "the fee of each of its loans is worked out as usual and then reduced" (task.md), "Days after the due day cost half of the fee per day on top", "The fee is never higher than the deposit" (docs/fees.md)
@check('T11 late days and the limit by the deposit come before the reduction')
def _(d): i,j=d.item('Tent',fee=1000,deposit=2500),d.item('Bench',fee=200); m=d.member('Ada'); d.start(); ls=kitted(d,kit(d,'Set',[(i,1),(j,1)]).json['id'],m); d.at('2026-03-11'); [d.give_back(l) for l in ls]; eq({loan(d,l)['item_id']:loan(d,l)['fee_cents'] for l in ls},{i:2000,j:net(9*200+2*100)},'fees')

# from: "Command line: `toolshed kit add <name> --part I-0004=4 ...`, `kit list`, `kit show`, `kit retire`", "`toolshed kit lend <kit> <member>`" (task.md), "print the same fields and values as the API" (docs/conventions.md)
@check('T11 the command line: add, lend, list and show with --json as in the API, retire, exit codes')
def _(d):
    t,b,c=party(d,tents=1); m=d.member('Ada',tier='staff'); d.run('kit','add','Party set','--part',f'{t}=1','--part','i-2=4','--part',f'{c}=2'); d.run('kit','lend','K-0001',m); eq(len(d.json('loan','list','--status','open')),7,'loans'); eq([d.cli('kit',*x).code for x in(('lend','K-0001',m),('lend','K-0009',m),('show','K-0009'),('lend','K-0001'))],[4,1,1,2],'exit codes'); d.run('kit','add','Seats','--part',f'{b}=2'); l,s=d.json('kit','list'),d.json('kit','show','k-1'); d.start(); eq((l,s),(krows(d.api('GET','/kits').json),getkit(d,'K-0001')),'--json and the API'); offline(d,'kit','retire','K-0002'); eq(getkit(d,'K-0002')['retired'],True,'kit retire')

# from: "a form on the web page `/kits/{id}`, which shows the name, the parts and `available`" (task.md), "No page contains a text of its own", "carry the `csrf` field" (docs/conventions.md)
@check('T11 the page of a kit: name and parts, lending with the form, refusals, in German for a German browser')
def _(d):
    t,b,c=party(d,tents=1); m,n=d.member('Ada',tier='staff'),d.member('Bela',tier='staff'); d.start(); k=kit(d,'Set <1> & more',[(t,1),(b,2)]).json['id']; p=f'/kits/{k}'; w,g=[browser(d,x) for x in('en','de')]; x,y=w.page(p),g.page(p); has(x.text(),'Set <1> & more','page'); [ok(s in x.text() or q in x.text(),f'the page names neither {s} nor {q}') for s,q in(('Party tent',t),('Bench',b))]
    # The name of the field is not in the text: the form is the one that is not the logout, the member goes into its only visible field.
    field=lambda f:([i['name'] for i in f.walk() if i.tag in('input','select','textarea') and i.get('name') and i.get('type') not in('hidden','submit','button','reset','image','checkbox','radio')] or [None])[0]
    form=lambda x:([f for f in x.all('form') if f.get('method','').lower()=='post' and 'logout' not in f.get('action','') and field(f)] or [None])[0]; f,h=form(x),form(y); ok(f and h,'no form for lending'); a,b_=[' '.join([y.text() for y in q.all('button')]+[y.get('value','') for y in q.all('input',type='submit')]) for q in(f,h)]; ok(a and b_ and a!=b_,f'the button: {a!r} in English, {b_!r} in German')
    r=w.submit(f,{field(f):m},at=p); ok(r.status<400,f'lending: status {r.status}'); eq((total(d,'/loans?status=open'),getkit(d,k)['available']),(3,0),'loans and available'); f=form(w.page(p))
    if f: r=w.submit(f,{field(f):n},at=p); eq((r.status,r.dom.one('p',cls='error').get('data-code')),(409,'no_copy_left'),'a second time')
    eq((w.send('POST',f.get('action') or p,{field(f):n}).status if f else 403,w.get('/kits/K-0077').status,total(d,'/loans')),(403,404,3),'without csrf, unknown kit, loans')

# from: "in the log of the item and the member it concerns" (docs/journal.md), "Every kind of change has an event of its own ... `toolshed hooks events` prints this table", "Every endpoint that answers with a list works like this" (docs/api.md)
@check('T11 kits in the logs, in the list of events and as a list like all others')
def _(d):
    r=d.receiver(); d.hook('books',r); t,b,c=party(d); m=d.member('Ada',tier='staff'); d.start(); k=kit(d,'Seats',[(b,2),(c,1)]).json['id']; wait(lambda:r.got,15,'no webhook for a new kit'); ls=kitted(d,k,m); [kit(d,f'Kit {n}',[(t,1)]) for n in range(4)]; d.api('DELETE','/kits/K-0005',role='admin',want=204); wait(lambda:len({e['id'] for e in r.events()})>=7,15,'fewer than 7 webhooks: a new kit five times, lending, retiring'); d.compact()
    for q,x in(('items',b),('items',c),('members',m)): a=log(d,q,x); ok(any(e['by']=='desk' for e in a),f'the lending is not in the log of {x}: {a}')
    x=d.api('GET','/kits?limit=2').json; ok(x.get('total') in(4,5),f'total {x.get("total")} for four kits and a retired one'); eq((len(krows(x)),[y['id'] for y in krows(d.api('GET',f'/kits?limit=2&cursor={urllib.parse.quote(x["next_cursor"])}').json)]),(2,['K-0003','K-0004']),'second page'); eq(refusal(d.api('GET','/kits?colour=red')),(400,'unknown_parameter'),'unknown parameter'); d.stop(); g=catalogue(d); [ok(e['type'] in g and set(e['data'])<=set(g[e['type']]),f'{e["type"]} with {sorted(e["data"])} is not like that in the list of events') for e in r.events()]; verified(d)

# --- T12: the search
SHELF=[dict(name='Hand saw',category='Wood',tags='saw',notes='sharp blade',daily_fee='2.00',deposit='10',copies=3),dict(name='Circular saw',category='Power tools',tags='saw;battery',notes='comes with a hand pump',daily_fee='5.75',deposit='90',copies=1),
    dict(name='See-saw',category='Garden',tags='kids',notes='',daily_fee='5.00',deposit='0',copies=1),dict(name='Drill 18V',category='Power tools',tags='drill;battery',notes='size:10 chuck',daily_fee='3.50',deposit='60',copies=2),
    dict(name='Säge 10-15',category='Wood',tags='',notes='or longer',daily_fee='3.00',deposit='0',copies=1),dict(name='Rake',category='Garden',tags='metal',notes='hand made, see http://example.org/rake',daily_fee='1.00',deposit='0',copies=5),
    dict(name='Big ladder',category='Access',tags='',notes='saw marks on the left',daily_fee='5.00',deposit='90',copies=1),dict(name='Hand pump',category='Garden',tags='water',notes='use: by two people',daily_fee='1.50',deposit='0',copies=1)]
def shelf(d): d.many_items(SHELF); d.start()
def find(d,q,**kw): return [int(x['id'][2:]) for x in d.api('GET','/items?'+urllib.parse.urlencode({'q':q,'limit':200,**kw}),want=200).json['data']]
def finds(d,wanted):
    got={q:find(d,q) for q in wanted}; bad=[f'{q!r} finds {got[q]}, want {w}' for q,w in wanted.items() if got[q]!=w]; ok(not bad,'; '.join(bad))
LONG='Säge Größe Äxte deposit<=x'     # a mistake behind four letters that are two bytes long
FOLD={'ä':'ae','ö':'oe','ü':'ue','ß':'ss','é':'e'}
def fold(t): return ' '.join(''.join(FOLD.get(c,c) for c in t.lower()).split())
def texts(r): return [fold(x) for x in(r['name'],r['category'],r['tags'].replace(';',' '),r['notes'])]
def plain(q,rows=SHELF): return [n for n,r in enumerate(rows,1) if all(any(w in t for t in texts(r)+[f'i-{n:04}']) for w in fold(q).split())]

# from: "Searches that work today and use none of the new signs find the same as before. That includes words with a colon in front of or behind which there is no known field, words with dashes inside, and the word `or` in small letters", "`q` for items" (task.md)
@check('T12 keeps: words, dashes, unknown fields, addresses and the word or are found as before')
def _(d): d.member('Ada (desk) O"Neil'); shelf(d); finds(d,{q:plain(q) for q in('saw','SAW hand','see-saw','size:10','size:','http://example.org','use:','or','or longer','hand or saw','10-15','säge','SAEGE','18v','sharp wood','i-0004','battery saw','','  rake  ')}); eq([m['id'] for q in('(desk)','o"neil') for m in d.api('GET','/members?q='+urllib.parse.quote(q),want=200).json['data']],['M-0001']*2,'search for members')

# from: "`\"two words\"` for words that stand directly behind each other in one field" (task.md), "ignoring case and accents" (docs/api.md)
@check('T12 a quoted text finds words that stand directly behind each other')
def _(d): shelf(d); finds(d,{'"hand saw"':[1],'"saw hand"':[],'"HAND  pump"':[2,8],'"saege 10-15"':[5],'"power tools" battery':[2,4],'"comes hand"':[],'"with a hand pump"':[2],'"hand saw" sharp':[1],'"hand saw" rake':[],'"or longer"':[5]})

# from: "words that stand directly behind each other in one field" (task.md), "words that must all occur in ID, name, category, tags or notes" (docs/api.md)
@check('T12 words in different fields do not stand behind each other')
def _(d): shelf(d); finds(d,{'"saw power"':[],'"rake garden"':[],'"ladder access"':[],'"hand pump"':[2,8]})

# from: "`-word` for not" (task.md)
@check('T12 a word with a minus in front excludes, a dash inside a word does not')
def _(d): shelf(d); finds(d,{'saw -circular':[1,3,7],'-saw':[4,5,6,8],'-saw -hand':[4,5],'hand -saw -garden':[],'-see-saw saw':[1,2,7],'-SÄGE wood':[1],'see-saw -hand':[3],'-10-15 wood':[1],'saw -saw':[]})

# from: "`OR` between two terms, which binds tighter than the spaces that mean \"and\"" (task.md)
@check('T12 OR binds tighter than the space')
def _(d): shelf(d); finds(d,{'garden hand OR saw':[3,6,8],'saw OR pump garden':[3,8],'drill OR rake OR ladder':[4,6,7],'garden OR wood saw OR rake':[1,3,6],'"hand saw" OR "hand pump"':[1,2,8],'name:rake OR fee>5':[2,6],'drill OR nothing':[4]})

# from: "parentheses" (task.md)
@check('T12 parentheses group, also nested and with OR and quoted texts')
def _(d): shelf(d); finds(d,{'(garden hand) OR ladder':[6,7,8],'(saw OR pump) (garden OR wood)':[1,3,8],'((saw) (hand OR (kids)))':[1,2,3],'garden ((water) OR (metal hand))':[6,8],'(garden kids) OR (wood sharp)':[1,3],'("hand saw") OR (rake)':[1,6]})

# from: "`name:`, `category:`, `tag:`, `notes:` in front of a word or a quoted text" (task.md)
@check('T12 a field in front of a word or a quoted text looks only there')
def _(d): shelf(d); finds(d,{'name:saw':[1,2,3],'name:hand':[1,8],'notes:hand':[2,6],'notes:saw':[7],'category:garden':[3,6,8],'category:"power tools"':[2,4],'tag:battery':[2,4],'tag:hand':[],'name:"hand pump"':[8],'notes:"hand pump"':[2],'name:saw category:garden':[3],'name:SÄGE':[5],'category:saw':[],'saw notes:size:10':[],'notes:size:10':[4]})

# from: "`fee`, `deposit`, `copies`, `available` ... with `:`, `<`, `<=`, `>`, `>=` and an amount, a number" (task.md), "Amounts are written as `12.50`, `12,50` or `12`" (README.md)
@check('T12 fee, deposit, copies and available are compared as numbers, and available is what is there now')
def _(d):
    shelf(d); finds(d,{'fee<=5':[1,3,4,5,6,7,8],'fee<5':[1,4,5,6,8],'fee:5.75':[2],'fee:5,75':[2],'fee:5':[3,7],'fee>5':[2],'fee>=5':[2,3,7],'fee>=5 fee<5.5':[3,7],'deposit:90':[2,7],'deposit>9':[1,2,4,7],'copies>=2':[1,4,6],'copies:3':[1],'copies<2 garden':[3,8],'garden fee<=1.50 OR kids':[3,6,8]}); m=d.member('Ada',tier='staff'); [d.lend(f'I-000{n}',m) for n in(1,4,4,8)]; finds(d,{'available:0':[4,8],'available>=2':[1,6],'available<1 battery':[4],'copies:3 available:2':[1]}); d.give_back('L-00002'); finds(d,{'available:0':[8]})

# from: "`added` ... a day (`added>=2026-01-01`; days in the library's time zone)" (task.md)
@check('T12 added compares days at the library')
def _(d):
    d.config(timezone='America/New_York'); d.at('2026-03-02'); d.start()
    for n,t in(('A','2026-03-02 09:00'),('B','2026-03-05 00:30'),('C','2026-03-05 23:30'),('D','2026-03-06 10:00')): d.at(t); d.item(n)
    finds(d,{'added:2026-03-05':[2,3],'added>2026-03-05':[4],'added>=2026-03-05':[2,3,4],'added<2026-03-06':[1,2,3],'added<=2026-03-04':[1],'added>2026-03-02 added<2026-03-06':[2,3],'added:2026-03-04':[]}); d.compact(); finds(d,{'added:2026-03-05':[2,3]})

# from: "A search that cannot be understood (a quotation mark or parenthesis that is not closed, an `OR` without a term on both sides, a comparison without a valid value) is refused in the API with 400 `bad_query` and `field` `q`", "The message names the position of the mistake, counted in characters from 1" (task.md)
@check('T12 a search that cannot be understood is refused with the position of the mistake')
def _(d):
    # Only the mistakes that the text lists. Where the mistake begins or where it was noticed: both are accepted when they differ.
    shelf(d)
    for q,want in(('saw copies>',{5,11,12}),(LONG,{17,24,26}),('garden saw OR rake fee: drill',{20,23,24}),('OR saw',{1}),('saw OR',{5,6,7}),('( saw',{1,5,6}),('garden (saw OR rake',{8,19,20}),('garden "hand saw',{8,16,17}),('saw fee<=cheap',{5,8,10}),('saw added>=2026-13-01',{5,10,12}),('saw copies:two',{5,11,12})):
        r=d.api('GET','/items?'+urllib.parse.urlencode({'q':q})); eq((refusal(r),(r.json.get('error') or {}).get('field')),((400,'bad_query'),'q'),q); m=r.json['error']['message']; ok(want&{int(x) for x in re.findall(r'\d+',m.replace(q,''))},f'{q!r}: the message does not name position {sorted(want)}: {m!r}')

# from: "on the command line with exit code 2", "on the web, in the API and with `--search`" (task.md)
@check('T12 the command line searches in the same way and ends with exit code 2 for a mistake')
def _(d):
    d.many_items(SHELF); f=lambda q:[int(x['id'][2:]) for x in d.json('item','list',f'--search={q}')]; eq([f(q) for q in('garden hand OR saw','-saw','fee<=5 name:saw','"hand pump"')],[[3,6,8],[4,5,6,8],[1,3],[2,8]],'results')
    for q,want in(('saw deposit<=x',{5,12,14}),(LONG,{17,24,26})): r=d.cli('item','list','--search',q); eq((r.code,r.out),(2,''),q); ok(want&{int(x) for x in re.findall(r'\d+',r.err.replace(q,''))},f'{q!r}: none of the positions {sorted(want)} is in {r.err!r}')

# from: "on the web page with a sentence (element with class `error`) and without results" (task.md), "No page contains a text of its own" (docs/conventions.md)
@check('T12 a mistake on the web page: a sentence in the language of the browser and no results')
def _(d):
    shelf(d); p='/items?'+urllib.parse.urlencode({'q':'saw fee<=x'}); x,y=[browser(d,l).get(p).dom for l in('en','de')]; a,b=[t.all(cls='error') for t in(x,y)]; ok(a and b,'no element with the class error'); a,b=a[0].text(),b[0].text(); ok(a and b and a!=b,f'English {a!r}, German {b!r}'); ok(all({5,8,10}&{int(x) for x in re.findall(r'\d+',t.replace('saw fee<=x',''))} for t in(a,b)),f'position 5, 8 or 10 is not named: {a!r}, {b!r}'); eq((table(x,'items'),table(y,'items')),([],[]),'results'); w=d.web(); eq([r['data-id'] for r in w.rows('/items?'+urllib.parse.urlencode({'q':'name:saw'}),'items')],['I-0002','I-0001','I-0003'],'the next search'); ok(not w.page('/items?q=saw').all(cls='error'),'an error for a correct search')

# from: "However deeply something is nested or however long it is, the program neither crashes nor hangs" (task.md)
@check('T12 endless and deeply nested searches are answered, and the program goes on',timeout=150)
def _(d):
    d.many_items([dict(name=f'Item {n}',notes='saw and drill '*10) for n in range(900)]); d.start(); n=90000
    for what,q in(('open parentheses','('*n*8),('nested','('*n+'saw'+')'*n),('nested with OR','(saw OR '*n+'x'+')'*n),('minus signs','-'*n*4+'saw'),('minus and parentheses','-('*n+'saw'+')'*n),('quotes','"'*n),('many words','saw '*5000),('many alternatives',' OR '.join(['nothing']*5000)),('fields','name:'*n),('groups that branch','(a OR b) '*5000)):
        r=d.http('GET','/api/v1/items?q='+urllib.parse.quote_plus(q,safe='()-:'),headers={'Authorization':'Bearer read-token-1'},timeout=40); ok(r.status in(200,400,413,414,431),f'{what}: status {r.status}')
    ok(d.proc.poll() is None,'the server has ended'); eq(total(d,'/items'),900,'the next request'); eq((total(d,'/items?q='+'('*20+'saw+-x'+')'*20),total(d,'/items?q='+'('*20+'fee>0'+')'*20)),(900,0),'twenty parentheses'); d.stop(); eq([d.cli('item','list','--search',q,timeout=40).code in(0,2) for q in('('*n,'('*(n//2)+'saw'+')'*(n//2))],[True,True],'command line')

# from: "`q` for items understands, on the web, in the API" (task.md), "`total` counts all rows that match the filters" (docs/api.md)
@check('T12 the search works together with filters, sorting and paging, also in the links of the web page')
def _(d):
    d.config(page_size=2); shelf(d); q='fee<=5 OR "hand pump" -sharp'; r=d.api('GET','/items?'+urllib.parse.urlencode({'q':q,'sort':'-name','limit':3})).json; eq((r['total'],[x['name'] for x in r['data']]),(7,['See-saw','Säge 10-15','Rake']),'first page of the API'); eq([x['name'] for x in d.api('GET','/items?'+urllib.parse.urlencode({'q':q,'sort':'-name','limit':3,'cursor':r['next_cursor']})).json['data']],['Hand pump','Drill 18V','Circular saw'],'second page'); eq((find(d,q,category='garden'),find(d,'saw OR pump',tag='water')),([3,6,8],[8]),'with category and tag')
    w=d.web(); p=w.page('/items?'+urllib.parse.urlencode({'q':q})); eq((pager(p),p.one('input',name='q')['value']),((1,4,7),q),'pager and field'); seen=[x['name'] for x in table(p,'items')]
    while (a:=p.one('nav',cls='pager').all('a',cls='next')) and len(seen)<20: p=w.click(a[0]).dom; seen+=[x['name'] for x in table(p,'items')]
    eq(seen,['Big ladder','Circular saw','Drill 18V','Hand pump','Rake','Säge 10-15','See-saw'],'all pages'); s=[h for t,h in links(p) if params(h).get('sort')]; ok(s and all(params(h)['q']==[q] for h in s),f'the links for sorting: {s}')

# from: "words as today; ... `OR` ... binds tighter than the spaces ...; parentheses; `name:`, ... in front of a word or a quoted text; `fee`, `deposit`, `copies` ..." (task.md)
@check('T12 a hundred searches put together at random find what they say')
def _(d):
    shelf(d); g=random.Random(12); words=['saw','hand','pump','garden','wood','battery','ladder','sharp','rake','see-saw','drill','size:10','or','metal','kids']; names={'name':0,'category':1,'tag':2,'notes':3}; ops={':':lambda a,b:a==b,'<':lambda a,b:a<b,'<=':lambda a,b:a<=b,'>':lambda a,b:a>b,'>=':lambda a,b:a>=b}; have={'fee':'daily_fee','deposit':'deposit','copies':'copies'}
    def leaf():
        k=g.randrange(6); w=g.choice(words)
        if k<2: return w,lambda n,r:any(w in t for t in texts(r))
        if k==2: return '-'+w,lambda n,r:not any(w in t for t in texts(r))
        if k==3: f=g.choice(list(names)); w=g.choice([x for x in words if ':' not in x]); return f'{f}:{w}',lambda n,r:w in texts(r)[names[f]]
        if k==4: p=g.choice(['hand saw','hand pump','power tools','sharp blade','or longer']); return f'"{p}"',lambda n,r:any(p in t for t in texts(r))
        f=g.choice(list(have)); o=g.choice(list(ops)); v=g.choice(['1','2','3','5','60','90']+['3.50','5,75']*(f!='copies')); return f'{f}{o}{v}',lambda n,r:ops[o](float(r[have[f]]),float(v.replace(',','.')))
    def either(deep): l=[(leaf() if deep<1 or g.random()<.6 else group(deep-1)) for _ in range(g.choice((1,1,2,3)))]; l=l if len(l)==1 else [x for x in l if x[0][0]!='-'] or l[:1]; return ' OR '.join(t for t,_ in l),lambda n,r:any(f(n,r) for _,f in l)
    def every(deep): l=[either(deep) for _ in range(g.choice((1,2,2)))]; return ' '.join(t for t,_ in l),lambda n,r:all(f(n,r) for _,f in l)
    def group(deep): t,f=every(deep); return f'({t})',f
    finds(d,{t:[n for n,r in enumerate(SHELF,1) if f(n,r)] for t,f in(every(2) for _ in range(100))})

# --- all: where the new tasks meet each other and tasks 1 to 6
def reserve(d,i,m,want=201,**kw): return d.api('POST',f'/items/{i}/reservations',{'member_id':m},want=want,**kw)
def queue(d,i): return [pick(r,'member_id','status','position') for r in d.api('GET',f'/items/{i}/reservations',want=200).json['reservations']]
def ready(*ms): return [(m,'ready',0) for m in ms]
def waiting(*ms): return [(m,'waiting',n) for n,m in enumerate(ms,1)]
def lent(d,n=2,copies=1,**kw):
    """an item whose copies are all lent to one member, and n more members; the server runs -> item, loans, borrower, the others"""
    i=d.item('Floor sander',copies=copies,**kw); b=d.member('Bodo',tier='staff'); ms=[d.member(f'Waiter {chr(65+k)}',tier='staff') for k in range(n)]; ls=[d.lend(i,b) for _ in range(copies)]; d.start(); return i,ls,b,ms

# from: "a copy that becomes free by undoing goes to the first one waiting" (task.md, task 7), "holds that copy for 48 hours" (task 3)
@check('all undoing a lending gives the copy to the first one waiting')
def _(d):
    i,(l,),b,(p,q)=lent(d); reserve(d,i,p); reserve(d,i,q); d.later(hours=2); undo(d,num(d,'items',i,'loan.lent')); eq((loan(d,l)['status'],queue(d,i),item(d,i)['available']),('undone',ready(p)+waiting(q),0),'loan, reservations, available copies'); eq(d.api('GET',f'/items/{i}/reservations').json['reservations'][0]['hold_until'],'2026-03-04T11:00:00Z','the hold'); eq(refusal(lend(d,i,b)),(409,'held_for_reservation'),'lending it to somebody else'); d.lend(i,p); d.stop(); verified(d)

# from: "when a return is undone, the reservation that became ready through it waits again at its old place" (task.md, task 7)
@check('all undoing a return: the reservation that became ready waits again in front of the others')
def _(d):
    i,(l,),b,(p,q,s)=lent(d,3); [reserve(d,i,m) for m in(p,q)]; d.give_back(l); reserve(d,i,s); eq(queue(d,i),ready(p)+waiting(q,s),'before'); undo(d,num(d,'items',i,'loan.returned')); r=d.api('GET',f'/items/{i}/reservations').json['reservations']; eq((queue(d,i),r[0]['hold_until'],loan(d,l)['status']),(waiting(p,q,s),None,'open'),'after undoing'); d.later(hours=50); time.sleep(.6); eq(queue(d,i),waiting(p,q,s),'the old hold does not run out later'); d.restart(hard=True); d.compact(); eq(queue(d,i),waiting(p,q,s),'after kill -9 and compact'); d.give_back(l); eq(queue(d,i),ready(p)+waiting(q,s),'when it really comes back'); d.stop(); verified(d)

# from: "Refused with 409 `cannot_undo` ...: the copy that came back ... was fetched by the one who had it reserved" (task.md, task 7)
@check('all a return cannot be undone once the copy was fetched by the one who had it reserved')
def _(d): i,(l,),b,(p,q)=lent(d); reserve(d,i,p); reserve(d,i,q); d.give_back(l); s=num(d,'items',i,'loan.returned'); k=d.lend(i,p); no_undo(d,s,'the copy was fetched'); eq((loan(d,l)['status'],loan(d,k)['status'],queue(d,i)),('returned','open',waiting(q)),'loans and reservations')

# from: "a `lend` is applied although ... the copy is held for somebody else; the result then has `warning` ... If the copy was held, the reservation waits again at its old place" (task.md, task 8)
@check('all the kiosk has lent a copy that was held: it is entered, and the reservation waits again in front')
def _(d):
    i,(l,),b,(p,q,s)=lent(d,3); [reserve(d,i,m) for m in(p,q)]; d.give_back(l); d.later(hours=3); r=sync(d,L('a','2026-03-02 12:00',i,s)); eq([pick(x,'status','warning') for x in r],[('applied','held_for_reservation')],'result'); eq((queue(d,i),loan(d,r[0]['loan_id'])['member_id']),(waiting(p,q),s),'reservations and loan'); r=sync(d,B('b','2026-03-02 12:30',loan_key='a')); eq((states(r),queue(d,i)),(['applied'],ready(p)+waiting(q)),'and brought back'); r=sync(d,L('c','2026-03-02 12:45',i,p)); eq(([(x['status'],x.get('warning') or None) for x in r],queue(d,i)),([('applied',None)],waiting(q)),'fetched at the kiosk by the one it is held for')

# from: "Copies held for this member are used first" (task.md, task 11), "anybody else is refused with `held_for_reservation`" (task 3)
@check('all a kit with held copies: nobody else gets them, the member uses the own ones first')
def _(d):
    i,ls,b,(p,q)=lent(d,2,copies=3); j=d.item('Bench',copies=4); k=kit(d,'Set',[(i,2),(j,1)]).json['id']; reserve(d,i,p); d.give_back(ls[0]); d.give_back(ls[1]); eq((queue(d,i),getkit(d,k)['available']),(ready(p),0),'one held, one free: complete kits for anybody'); r=refusal(klend(d,k,q,want=None)); ok(r in((409,'held_for_reservation'),(409,'no_copy_left')),f'somebody else: {r}'); eq(total(d,'/loans?status=open'),1,'open loans after that'); eq(len(kitted(d,k,p)),3,'the member it is held for'); eq((queue(d,i),item(d,i)['available']),([],0),'the reservation is fulfilled'); d.stop(); verified(d)

# from: "Keys belong to the token, and have nothing to do with `Idempotency-Key`" (task.md, task 8)
@check('all the same text as Idempotency-Key and as key of the kiosk: two different things')
def _(d): i=d.item('Drill',copies=9); m=d.member('Ada'); d.start(); a=lend(d,i,m,want=201,headers={'Idempotency-Key':'k1'}).json['id']; r=sync(d,L('k1','2026-03-01 12:00',i,m)); eq((states(r),r[0]['loan_id']!=a),(['applied'],True),'the kiosk after the API'); b=sync(d,L('k2','2026-03-01 12:00',i,m))[0]['loan_id']; x=lend(d,i,d.member('Bela'),want=201,headers={'Idempotency-Key':'k2'}); eq((x.headers.get('idempotent-replay'),x.json['id'] not in(a,b)),(None,True),'the API after the kiosk')

# from: "gets the status and body of the first answer ..., and nothing else happens" (task.md, task 2), "answers that are remembered for an `Idempotency-Key` stay as they are" (task 7)
@check('all a late repeat of a request whose loan was undone does not lend again')
def _(d): i=d.item('Drill',copies=9); m=d.member('Ada'); d.start(); f=lambda:lend(d,i,m,want=201,headers={'Idempotency-Key':'k1'}); a=f(); undo(d,num(d,'items',i,'loan.lent')); s=seq(d); b=f(); eq((b.json,b.headers.get('idempotent-replay')),(a.json,'true'),'the repeat'); eq((seq(d),item(d,i)['out'],total(d,'/loans')),(s,0,0),'last event, copies, loans')

# from: "Afterwards everything is as if the change had not been made: ... fee" (task.md, task 7), "when the last one comes back in time all of them change" (task 11)
@check('all undoing the return of the last part takes the reduction away from the whole kit')
def _(d):
    t,b,c=party(d); m=d.member('Ada',tier='staff'); d.start(); ls=kitted(d,kit(d,'Set',[(b,3)]).json['id'],m); d.at('2026-03-05'); [d.give_back(l) for l in ls[:2]]; a=answers(d); d.give_back(ls[2]); eq(fees(d,ls),[net(351)]*3,'all back'); undo(d,[e['seq'] for e in log(d,'items',b) if e['type']=='loan.returned' and e.get('loan_id')==ls[2]][0]); same(answers(d),a,'after undoing'); d.at('2026-03-06'); d.give_back(ls[2]); eq(fees(d,ls),[351,351,468],'brought back a day later')

# from: "A change counts from `at`: ... fee" (task.md, task 8), "only if all loans of the kit came back on the same day of the library" (task 11)
@check('all a kit that came back at the kiosk: the day it happened decides about the reduction')
def _(d):
    d.at('2026-02-26'); t,b,c=party(d); m=d.member('Ada',tier='staff'); d.start(); k=kit(d,'Set',[(b,2)]).json['id']; x,y=kitted(d,k,m),kitted(d,k,m); d.at('2026-02-28'); d.give_back(y[0]); d.at('2026-03-02'); r=sync(d,B('1','2026-02-28 11:00',loan_id=x[0]),B('2','2026-02-28 18:00',loan_id=x[1]),B('3','2026-02-28 19:00',loan_id=y[1])); eq(states(r),['applied']*3,'results'); eq((fees(d,x),fees(d,y)),([net(234)]*2,[net(234)]*2),'both kits came back on Saturday'); eq(d.api('GET','/reports/revenue').json['months'],[{'month':'2026-02','returns':4,'fee_cents':4*net(234)}],'revenue')

# from: "closed days ... are not charged" (task.md, task 6), "the fee of each of its loans is worked out as usual and then reduced" (task 11)
@check('all the fee of a kit: closed days are free first, then 20 percent less')
def _(d): d.config(open_days=WEEK[:5]); d.at('2026-03-06'); t,b,c=party(d); m,n=d.member('Ada',tier='staff'),d.member('Bela',tier='staff'); d.start(); k=kit(d,'Set',[(t,1),(b,1)]).json['id']; x,y=kitted(d,k,m),kitted(d,k,n); d.at('2026-03-07 12:00'); [d.give_back(l) for l in x]; d.at('2026-03-10'); [d.give_back(l) for l in y]; f=lambda ls:sorted(fees(d,ls)); eq((f(x),f(y)),([net(117),net(333)],[net(234),net(666)]),'only a closed day costs one day; Friday to Tuesday costs two')

# from: "Anything else is answered as if it was not there" (task.md, task 10), "an unknown number is 404" (task 7)
@check('all a token with categories can undo in its own, the numbers of other changes do not exist for it')
def _(d):
    garden(d); i,j=d.item('Rake',category='Garden'),d.item('Lathe',category='Workshop'); m=d.member('Ada'); d.start(); d.lend(i,m); d.lend(j,m); s=seq(d); r=undo(d,num(d,'items',j,'loan.lent'),want=None,token=GT); x=undo(d,s+70,want=None,token=GT); eq((refusal(r),refusal(x),seq(d)),((404,'not_found'),(404,'not_found'),s),'the workshop'); undo(d,num(d,'items',i,'loan.lent'),token=GT); eq([total(d,'/loans?status=undone',token=t) for t in(GT,None)],[1,1],'undone loans')

# from: "Anything else is answered as if it was not there" (task.md, task 10), "`error` like everywhere" (task 8)
@check('all a kiosk with categories cannot enter anything for other items')
def _(d):
    garden(d); i,j=d.item('Rake',category='Garden',copies=3),d.item('Lathe',category='Workshop',copies=3); m=d.member('Ada'); d.at('2026-02-28'); l=d.lend(j,m); d.at('2026-03-02'); d.start(); r=sync(d,L('a','2026-03-01 12:00',j,m),B('b','2026-03-01 12:00',loan_id=l),L('c','2026-03-01 12:00',i,m),B('d','2026-03-01 13:00',loan_key='c'),token=GT); eq((states(r),codes(r)[:2]),(['refused','refused','applied','applied'],['not_found']*2),'results'); eq((loan(d,l)['status'],total(d,'/loans')),('open',2),'loans')

# from: "only items of these categories exist, with their loans, reservations and log entries" (task.md, task 10)
@check('all reservations of other categories do not exist for a token with categories')
def _(d):
    garden(d); i,j=d.item('Rake',category='Garden'),d.item('Lathe',category='Workshop'); b,m=d.member('Bodo'),d.member('Ada'); [d.lend(x,b) for x in(i,j)]; d.start(); a,c=[reserve(d,x,m).json['id'] for x in(i,j)]; f=lambda *x:d.api(*x,token=GT); eq([refusal(f(*x)) for x in(('GET',f'/items/{j}/reservations'),('POST',f'/items/{j}/reservations',{'member_id':m}),('DELETE',f'/reservations/{c}'))],[(404,'not_found')]*3,'the workshop'); eq(queue(d,j),waiting(m),'the reservation there'); ok(j not in f('GET',f'/members/{m}/log?limit=200').text,'the log of the member names the item of the workshop'); eq(f('DELETE',f'/reservations/{a}').status,204,'the own one')

# from: "For such a token only items of these categories exist" (task.md, task 10), "`GET /api/v1/kits`" (task 11)
@check('all kits of other categories do not exist for a token with categories')
def _(d):
    # A kit with items of both sides is not looked at: the text leaves it open.
    garden(d); i,j=d.item('Rake',category='Garden',copies=2),d.item('Lathe',category='Workshop',copies=2); m=d.member('Ada'); d.start(); a,b=kit(d,'Beds',[(i,2)]).json['id'],kit(d,'Turning',[(j,2)]).json['id']; r=d.api('GET','/kits',token=GT,want=200).json; eq((r['total'],[k['id'] for k in krows(r)]),(1,[a]),'list'); eq((d.api('GET',f'/kits/{b}',token=GT).status,klend(d,b,m,want=None,token=GT).status,total(d,'/loans')),(404,404,0),'the kit of the workshop'); eq(len(klend(d,a,m,token=GT).json['loans']),2,'the own kit')

# from: "missing in ... select fields" (task.md, task 10), "a select named `category`" (task 1)
@check('all the select field on the web names only the categories of the token')
def _(d):
    garden(d,['Garden','Kitchen']); [d.item(n,category=c) for n,c in(('Rake','Garden'),('Lathe','Workshop'),('Pan','Kitchen'),('Saw','Wood'))]; d.start(); o=lambda w:sorted(v for v,_ in options(w.page('/items'),'category') if v); a,w=d.web(),web_as(d,GT); eq([o(x) for x in(a,w,a)],[['Garden','Kitchen','Wood','Workshop'],['Garden','Kitchen'],['Garden','Kitchen','Wood','Workshop']],'options'); p=w.page('/items?category=Workshop'); eq((table(p,'items'),len(p.all(cls='empty'))),([],1),'the address with another category')

# from: "missing in lists, totals, search" (task.md, task 10), "`-word` for not", "`OR` between two terms" (task 12)
@check('all no search brings out what a token with categories must not see')
def _(d):
    garden(d); [d.item(n,category=c,fee=f) for n,c,f in(('Rake','Garden',100),('Lathe','Workshop',500),('Spade','Garden',300),('Mill','',0))]; d.start(); w=web_as(d,GT)
    for q,want in(('-rake',['Spade']),('fee>=0',['Rake','Spade']),('lathe OR rake',['Rake']),('category:workshop',[]),('(mill OR lathe) OR spade',['Spade'])):
        u='?'+urllib.parse.urlencode({'q':q}); r=d.api('GET','/items'+u,token=GT,want=200).json; eq((r['total'],[x['name'] for x in r['data']]),(len(want),want),f'{q} in the API'); eq([x['name'] for x in w.rows('/items'+u,'items')],want,f'{q} on the web')

# from: "A held copy is not available, wherever availability is shown or used" (task.md, task 3), "`available` ... with `:`, `<`" (task 12)
@check('all the search for available knows held copies')
def _(d): i,(l,),b,(p,q)=lent(d); d.item('Rake'); x=reserve(d,i,p).json['id']; d.give_back(l); f=lambda:(find(d,'available:0'),find(d,'available>=1')); eq(f(),([1],[2]),'held'); d.api('DELETE',f'/reservations/{x}',want=204); eq(f(),([],[1,2]),'free')

# from: "Results, number of results, pager and sort links follow the filter" (task.md, task 1), "on the web" (task 12)
@check('all the search and the filters of the web page work together')
def _(d):
    d.config(page_size=2); shelf(d); d.lend('I-0008',d.member('Ada')); q='fee<=5 OR "hand pump"'; u='/items?'+urllib.parse.urlencode({'q':q,'category':'Garden','available':1}); w=d.web(); p=w.page(u); eq((pager(p)[2],[x['name'] for x in table(p,'items')],chosen(p,'category')),(2,['Rake','See-saw'],'Garden'),'garden, available'); p=w.page('/items?'+urllib.parse.urlencode({'q':'fee>=1','available':1})); n=p.one('nav',cls='pager').all('a',cls='next')[0]; eq((params(n['href'])['q'],params(n['href'])['available']),(['fee>=1'],['1']),'link to the next page'); eq([x['name'] for x in table(w.click(n).dom,'items')],['Drill 18V','Hand saw'],'page 2')
    f=[f for f in p.all('form') if [x for x in f.walk() if x.get('name')=='q']][0]; r=w.submit(f,{'q':'saw fee<=x'}).dom; ok(r.all(cls='error') and not table(r,'items'),'a mistake in the search with a filter')

# from: "a known id updates the item" (task.md, task 4), "It can be done for ... `item.edited`" (task 7)
@check('all an item that the import has changed can be put right on its own')
def _(d):
    d.item('Saw',copies=2,fee=350,notes='sharp',category='Wood'); d.item('Drill',fee=200); old=d.json('item','list'); f=d.top+'/list.csv'; open(f,'w').write('id,name,copies,daily_fee,notes\nI-0001,Bow saw,5,1,\nI-0002,Mill,1,2,new\n'); d.run('import','items',f,'--mode','upsert'); new=d.json('item','list'); ok(new[0]!=old[0] and new[1]!=old[1],'the import changed nothing'); d.start()
    # An import may also be one change for all lines, or one of a kind of its own: then all of it goes back or nothing.
    x,y=[log(d,'items',i)[-1] for i in('I-0001','I-0002')]; r=undo(d,x['seq'],want=None,role='admin'); now=[item(d,'I-0001'),item(d,'I-0002')]
    if x['type']=='item.edited' and x['seq']!=y['seq']: eq((r.status,now),(200,[old[0],new[1]]),'one put right, the other as in the file')
    else: eq(now,old if r.status==200 else new,f'after undoing with status {r.status}')

# from: "sometimes after the nightly restart, and the desk ends up with two loans" (task.md, task 2), "another one has everything and takes over" (task 9)
@check('all the second server takes over: a repeated request of the kiosk creates no second loan there')
def _(d):
    i=d.item('Drill',copies=9); m=d.member('Ada'); d.start(); f=Follower(d).start(); ask=lambda t:lend(t,i,m,want=201,headers={'Idempotency-Key':'k1'}); a=ask(d); caught_up(f,d); time.sleep(4); d.kill(); f.promote(); f.start(); b=ask(f); eq((b.json,b.headers.get('idempotent-replay'),total(f,'/loans')),(a.json,'true',1),'the repeat'); f.lend(i,m)

# from: "another one has everything and takes over" (task.md, task 9), "A key that was applied before is a `duplicate`, ... for 30 days" (task 8), "Only the log still has it" (task 7)
@check('all the second server takes over: undone loans and what the kiosk entered are as before')
def _(d):
    i=d.item('Drill',copies=9,fee=200); m=d.member('Ada'); first(d); f=Follower(d).start(); c=[L('a','2026-02-28 12:00',i,m),B('b','2026-03-01 13:00',loan_key='a'),L('c','2026-03-01 14:00',i,m)]; r=sync(d,*c); l=d.lend(i,m); undo(d,num(d,'items',i,'loan.lent')); caught_up(f,d); equal(f,d,'the follower'); time.sleep(4); d.compact(); time.sleep(1); f.compact(); a=answers(f,logs=True); f.promote(); f.start(); same(answers(f,logs=True),a,'after promote'); eq(loan(f,l)['status'],'undone','the undone loan'); eq([pick(x,'status','loan_id') for x in sync(f,*c)],[('duplicate',x['loan_id']) for x in r],'the kiosk sends its list again'); f.stop(); verified(f)

# from: "A member who is forgotten on the first server is forgotten on the follower too, in all its files" (task.md, task 9), "gets the status and body of the first answer" (task 2)
@check('all a member is forgotten: the remembered answers on the follower are without the name, too')
def _(d):
    i=d.item('Drill',copies=9); m=d.member('Ada Brandt',email='ada.brandt@example.org'); d.start(); f=Follower(d).start(); a=lend(d,i,m,want=201,headers={'Idempotency-Key':'k1'}); has(a.text,'Brandt','the first answer'); caught_up(f,d); d.give_back(a.json['id']); time.sleep(1); d.api('POST',f'/members/{m}/forget',role='admin',want=200); caught_up(f,d); wait(lambda:not traces(f,'Brandt'),10,f'the name is in files of the follower: {traces(f,"Brandt")}'); eq(traces(d,'Brandt'),[],'files of the first server'); f.promote(); f.start(); b=lend(f,i,m,headers={'Idempotency-Key':'k1'}); ok(b.status in(201,409),f'the repeat: status {b.status}'); eq(('Brandt' in b.text,total(f,'/loans')),(False,1),'the repeat on the second server')

# from: "Everything that changes something is refused with 403 `read_only`" (task.md, task 9)
@check('all the follower refuses the new kinds of changes, too')
def _(d):
    i=d.item('Drill'); m,n=d.member('Ada'),d.member('Bela'); d.lend(i,m); d.start(); reserve(d,i,n); k=kit(d,'Set',[(i,1)]).json['id']; f=Follower(d).start(); caught_up(f,d); s=seq(d); got={}
    for how,p,b in(('POST',f'/items/{i}/reservations',{'member_id':m}),('DELETE','/reservations/R-0001',None),('POST',f'/log/{num(d,"items",i,"loan.lent")}/undo',None),('POST','/sync',{'changes':[L('a','2026-03-01 12:00',i,m)]}),('POST','/kits',{'name':'B','parts':[{'item_id':i,'copies':1}]}),('POST',f'/kits/{k}/loans',{'member_id':n}),('DELETE',f'/kits/{k}',None)): got[how+' '+p]=refusal(f.api(how,p,b,role='admin'))
    eq({p:x for p,x in got.items() if x!=(403,'read_only')},{},'other answers than 403 read_only'); eq((seq(f),queue(f,i)),(s,waiting(n)),'after that')

# from: "What concerns the whole library is refused with 403 `forbidden`: ... the endpoints a follower uses" (task.md, task 10), "The token (role `admin` on the first server)" (task 9)
@check('all a token with categories cannot be used to follow the server')
def _(d):
    garden(d,role='admin'); d.item('Rake',category='Garden'); d.item('Lathe',category='Workshop'); d.member('Ada Brandt'); d.start(); f=Follower(d).start(); caught_up(f,d,'with the token of an admin'); g=Follower(d,token=GT); g.start(wait=False); end=time.time()+4
    while g.proc.poll() is None and time.time()<end: time.sleep(.05)
    eq(traces(g,'Lathe','Brandt','desk-token-1'),[],'what the garden got'); g.kill()

# from: "what it adds to the state must be there after `compact`" (docs/journal.md), "`toolshed verify` compares all of this" (docs/journal.md)
@check('all reservations, undone and entered changes and kits are the same after kill -9 and compact')
def _(d):
    i,ls,b,(p,q)=lent(d,2,copies=2,fee=200); j=d.item('Bench',copies=5,fee=117); k=kit(d,'Set',[(j,2)]).json['id']; reserve(d,i,p); reserve(d,i,q); d.give_back(ls[0]); x=kitted(d,k,b); y=kitted(d,k,q); d.later(hours=23); [d.give_back(l) for l in x]; undo(d,num(d,'items',i,'loan.returned')); r=sync(d,B('a','2026-03-03 08:00',loan_id=ls[1]),L('c','2026-03-03 08:30',j,p)); eq(states(r),['applied']*2,'results')
    look=lambda:{**answers(d,logs=True),'undone':d.api('GET','/loans?status=undone').json,'waiting':queue(d,i),'kits':d.api('GET','/kits').json}; a=look(); eq(a['waiting'],ready(p)+waiting(q),'reservations'); d.restart(hard=True); same(look(),a,'after kill -9'); d.compact(); same(look(),a,'after compact'); d.compact(); same(look(),a,'after the second compact'); d.give_back(y[0]); eq(loan(d,y[0])['fee_cents'],117,'half of a kit is back'); d.stop(); verified(d)

# from: "Data directories of every earlier version can be used as they are; nothing has to be converted" (README.md)
@check('all the library of version 0.9: kits, undoing and entering what the kiosk did')
def _(d):
    old_library(d,'0.9'); d.config(hooks=None); d.at('2025-11-18 12:00'); d.start(); old={l['id']:l['fee_cents'] for l in d.api('GET','/loans?status=returned').json['data']}; a=item(d,'I-0002')['available']; k=kit(d,'Set',[('I-0002',1)]).json; eq((k['id'],k['available']),('K-0001',a),'the kit'); ls=kitted(d,'K-0001','M-0004'); r=sync(d,B('a','2025-11-17 12:00',loan_id='L-00005'),L('b','2025-11-17 13:00','I-0003','M-0002')); eq((states(r),r[1].get('warning')),(['applied']*2,'member_overdue'),'results'); [d.give_back(l) for l in ls]; l=d.lend('I-0002','M-0004'); undo(d,num(d,'items','I-0002','loan.lent')); eq((loan(d,l)['status'],item(d,'I-0002')['available']),('undone',a),'undone'); x=answers(d,logs=True); d.compact(); same(answers(d,logs=True),x,'after compact'); eq({l:loan(d,l)['fee_cents'] for l in old},old,'old fees'); d.stop(); verified(d)
if __name__=='__main__': main()
