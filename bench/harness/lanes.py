#!/usr/bin/env python3
"""usage: lanes.py <cell>   what each lane of a board run cost and what it changed. Writes results/<cell>/lanes.json and prints tables.
Cost: tokens of every message, weighted like the price list (input 1, cache write 1.25, cache read 0.1, output 5), scaled per model to the
cost the run reported. A message belongs to the lane its ticket is in at that moment; a subagent to the lane it was started for; a bug hunt
is shown apart. Changed lines: commits made after a lane sent the ticket back, until the next lane begins (tests and docs counted apart)."""
import sys,json,glob,os,re,subprocess
from collections import defaultdict,Counter
from datetime import datetime
B=os.path.dirname(os.path.dirname(os.path.realpath(__file__))); C=sys.argv[1]; R=f'{B}/runs/{C}'; O=f'{B}/results/{C}'
ts=lambda s:datetime.fromisoformat(s.replace('Z','+00:00')).timestamp()
S=json.load(open(O+'/summary.json')); ids=json.load(open(R+'/start.json'))['ids']; low={i.lower():i for i in ids}
def jl(p):
    for l in open(p,errors='ignore'):
        try: yield json.loads(l)
        except ValueError: pass
MV=re.compile(r'\bjaira\b[^\n;&|]*?\bmove\b\s+(\S+)[^\n;&|]*?--to[ =]([a-z-]+)|\bjaira\b[^\n;&|]*?\bmove\b[^\n;&|]*?--to[ =]([a-z-]+)[^\n;&|]*')
files=sorted(glob.glob(R+'/claude-projects/**/*.jsonl',recursive=True)); moves=[]; T={}
for p in files:
    txt=''; msgs={}; calls={}; load=[]
    for d in jl(p):
        m=d.get('message') if isinstance(d.get('message'),dict) else {}; c=m.get('content')
        if not txt and d.get('type')=='user': txt=c if isinstance(c,str) else ' '.join(x.get('text','') for x in c or [] if isinstance(x,dict))
        if d.get('type')=='assistant':
            if m.get('usage') and m.get('model')!='<synthetic>': msgs[m['id']]=(ts(d['timestamp']),m['model'],m['usage'])
            for x in c or []:
                if x.get('type')=='tool_use' and x['name']=='Bash': calls[x['id']]=x['input'].get('command','')
        elif d.get('type')=='user' and isinstance(c,list):
            for x in c:
                if x.get('type')=='tool_result' and x.get('tool_use_id') in calls:
                    cmd=calls[x['tool_use_id']]; load+=re.findall(r'--for-lane[ =]([a-z-]+)',cmd); out=str(x.get('content'))
                    for a in re.finditer(r'\bmove\b[^\n;&|]*?--to[ =]"?([a-z-]+)',cmd):
                        t=[low[w.lower()] for w in re.findall(r'\b[A-Za-z0-9]{6}\b',cmd) if w.lower() in low]
                        # the move counts when jaira confirms it
                        if re.search(r'→ '+a[1],out): moves.append((ts(d['timestamp']),(t or [None])[0],a[1],os.path.basename(p)))
    meta={}
    if os.path.exists(p[:-6]+'.meta.json'): meta=json.load(open(p[:-6]+'.meta.json'))
    T[p]=dict(msgs=msgs,desc=meta.get('description',''),first=txt,load=load,sub='/subagents/' in p,start=min([v[0] for v in msgs.values()] or [0]))
mains=sorted([p for p in T if not T[p]['sub']],key=lambda p:T[p]['start'])
def ticket(p):
    x=T[p]['desc']+' '+T[p]['first'][:3000]; f=[low[w.lower()] for w in re.findall(r'\b[A-Za-z0-9]{6}\b',x) if w.lower() in low]
    if f: return f[0]
    q=[m for m in mains if os.path.basename(m)[:-6] in p]; return ticket(q[0]) if q and q[0]!=p else None
mv=defaultdict(list)
for t,i,l,by in sorted(moves,key=lambda x:x[0]):
    if i is None:
        c=[x for x in ids if x]; i=next((ticket(p) for p in T if os.path.basename(p)==by),None)
    if not mv[i] or mv[i][-1][1]!=l: mv[i].append((t,l,by))
def lane_at(i,t):
    l='start'
    for a,x,_ in mv[i]:
        if a<=t: l=x
    return {'start':'in-progress','todo':'in-progress','signoff':'after-signoff'}.get(l,l)     # building often starts before the ticket is moved
W=lambda u:(u.get('input_tokens') or 0)+1.25*(u.get('cache_creation_input_tokens') or 0)+.1*(u.get('cache_read_input_tokens') or 0)+5*(u.get('output_tokens') or 0)
tot=lambda u:sum(u.get(k) or 0 for k in('input_tokens','cache_creation_input_tokens','cache_read_input_tokens','output_tokens'))
raw=Counter(); rows=[]
for p,x in T.items():
    i=ticket(p); hunt=re.search(r'hunt',x['desc'],re.I) or 'jaira-role-bughunt' in x['first'][:400]
    dl=re.search(r'\b(critique|optimize|testing|review|pre-process|brainstorm|in-progress)\b',x['desc'])
    for t,m,u in x['msgs'].values():
        l='bughunt' if hunt else (dl[1] if x['sub'] and dl else lane_at(i,t)); raw[m]+=W(u); rows.append((i,l,m,W(u),tot(u),x['sub'],os.path.basename(p)))
bm={m:u.get('costUSD') or 0 for m,u in (S.get('by_model') or S.get('models_usage') or {}).items()}
if not bm:
    for f in glob.glob(R+'/stream.*.jsonl'):
        last=None
        for d in jl(f):
            if d.get('type')=='result': last=d
        for m,u in ((last or {}).get('modelUsage') or {}).items(): bm[m]=bm.get(m,0)+(u.get('costUSD') or 0)
norm=lambda m:re.sub(r'-\d{8}$','',m.split('[')[0]); cost=defaultdict(float)
for m,c in bm.items(): cost[norm(m)]+=c
rw=defaultdict(float)
for m,w in raw.items(): rw[norm(m)]+=w
A=defaultdict(lambda:dict(cost=0,tokens=0,agents=set(),models=Counter()))
for i,l,m,w,n,sub,f in rows:
    for k in((None,l),(i,l)):
        a=A[k]; a['cost']+=w/rw[norm(m)]*cost[norm(m)]; a['tokens']+=n; a['agents'].add(f); a['models'][norm(m)]+=1
# commits on every branch, with the lane that caused them
G=R+'/home/toolshed'; log=subprocess.run(['git','-C',G,'log','--all','--no-merges','--numstat','--format=@%ct %h %s','--',':!.jaira'],capture_output=True,text=True).stdout
com=[]
for l in log.splitlines():
    if l.startswith('@'): a=l[1:].split(' ',2); com.append(dict(t=int(a[0]),h=a[1],s=a[2],src=0,test=0,doc=0))
    elif l.strip():
        a,d,f=l.split('\t'); n=(int(a)+int(d)) if a!='-' else 0; com[-1]['test' if f.endswith('_test.go') or '/testdata/' in f else 'doc' if f.endswith('.md') else 'src']+=n
back=defaultdict(lambda:dict(times=0,src=0,test=0,doc=0,commits=0)); trips=[]
for i in ids:
    v=mv[i]
    for n,(t,l,by) in enumerate(v):
        if l!='in-progress' or n==0 or v[n-1][1] in('todo','backlog','pre-process','brainstorm','start'): continue
        src=v[n-1][1]; e=v[n+1][0] if n+1<len(v) else 9e12; b=back[src]; b['times']+=1; cs=[c for c in com if t-1<=c['t']<=e+1]
        for c in cs:
            b['commits']+=1
            for k in('src','test','doc'): b[k]+=c[k]
        trips.append(dict(ticket=i,lane=src,by=by,commits=[c['h']+' '+c['s'] for c in cs]))
    # commits made while the ticket is in a checking lane
    for c in com:
        l=lane_at(i,c['t'])
        if i.lower() in c['s'].lower() and l in('critique','optimize','testing','review'): b=back[l]; b['commits']+=1; [b.__setitem__(k,b[k]+c[k]) for k in('src','test','doc')]
for l in {x for v in mv.values() for _,x,_ in v}-{'todo','signoff','backlog','done'}: A[(None,l)]
out=dict(cell=C,lanes={l:dict(cost=round(a['cost'],2),tokens=a['tokens'],agents=len(a['agents']),models=dict(a['models'])) for (i,l),a in A.items() if i is None},
 tickets={i:{l:round(a['cost'],2) for (j,l),a in A.items() if j==i} for i in ids},paths={i:[l for _,l,_ in mv[i]] for i in ids},sent_back=dict(back),trips=trips)
json.dump(out,open(O+'/lanes.json','w'),indent=1)
print('| Lane | $ | M tokens | Agents | Models | sent back | lines changed after that, code/tests/docs |\n|---|---|---|---|---|---|---|')
for l,a in sorted(out['lanes'].items(),key=lambda x:-x[1]['cost']):
    b=back.get(l) or dict(times=0,src=0,test=0,doc=0); print(f"| {l} | {a['cost']:.2f} | {a['tokens']/1e6:.1f} | {a['agents']} | {', '.join(a['models'])} | {b['times']} | {b['src']}/{b['test']}/{b['doc']} |")
print('Sum',round(sum(a['cost'] for a in out['lanes'].values()),2),'of',S['cost_usd']); [print(i,'→'.join(v)) for i,v in out['paths'].items()]
