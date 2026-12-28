#!/usr/bin/env python3
"""usage: collect.py <cell-dir> [results-dir]   after the run: final code, diff, line counts, hidden checks, tokens and cost per model,
lanes really run, ticket. Small things go to results/<cell>/, the exported code stays in <cell>/final."""
import sys,os,json,glob,re,subprocess,shutil
from collections import defaultdict,Counter
from datetime import datetime
H=os.path.dirname(os.path.realpath(__file__)); ROOT=os.path.dirname(H)
R=os.path.realpath(sys.argv[1]); cell=os.path.basename(R); O=sys.argv[2] if len(sys.argv)>2 else f'{ROOT}/results/{cell}'
arm,task,n=cell.split('__'); os.makedirs(O,exist_ok=True)
BASE=ROOT+'/'+open(f'{ROOT}/tasks/{task}/base').read().strip(); SKIP=('.git','.jaira','.claude','.agents','CLAUDE.md','AGENTS.md','.gitattributes')
def jl(p):
    for l in open(p,errors='ignore'):
        try: yield json.loads(l)
        except ValueError: pass
# --- final code
b=R+'/home/.bench'; os.makedirs(b,exist_ok=True); shutil.copy(R+'/start.json',b)
subprocess.run([H+'/sandbox.sh',R,'python3','-c',open(H+'/inner/export.py').read()],check=True)
for d in('final','board-end'):
    shutil.rmtree(f'{R}/{d}',ignore_errors=True)
    if os.path.isdir(f'{b}/{d}'): shutil.move(f'{b}/{d}',f'{R}/{d}')
exp=json.load(open(b+'/export.json')); shutil.rmtree(b)
for p in SKIP:
    q=f'{R}/final/{p}'
    shutil.rmtree(q,ignore_errors=True) if os.path.isdir(q) else os.path.exists(q) and os.remove(q)
gi=R+'/final/.gitignore'
if os.path.exists(gi):   # jaira init adds its own lines
    x=[l for l in open(gi).read().splitlines() if 'jaira' not in l]
    while x and not x[-1].strip(): x.pop()
    open(gi,'w').write('\n'.join(x)+'\n') if x else os.remove(gi)
# --- diff
tmp=R+'/_d'; shutil.rmtree(tmp,ignore_errors=True); os.makedirs(tmp); shutil.copytree(BASE,tmp+'/a',ignore=shutil.ignore_patterns(*SKIP)); os.symlink('../final',tmp+'/x'); shutil.copytree(R+'/final',tmp+'/b')
g=['git','-c','core.quotepath=off','diff','--no-index']
open(O+'/diff.patch','w').write(subprocess.run(g+['a','b'],cwd=tmp,capture_output=True,text=True,errors='replace').stdout)
L=defaultdict(lambda:[0,0,0])
for l in subprocess.run(g+['--numstat','--no-renames','a','b'],cwd=tmp,capture_output=True,text=True).stdout.splitlines():
    a,d,f=l.split('\t'); k='tests' if f.endswith('_test.go') or '/testdata/' in f else 'src' if f.endswith(('.go','.html','.css','.tmpl')) else 'docs' if f.endswith('.md') else 'other'
    if a=='-': a=d=0
    L[k][0]+=int(a); L[k][1]+=int(d); L[k][2]+=1
shutil.rmtree(tmp)
# --- tokens: per model and per transcript
K=('input_tokens','cache_creation_input_tokens','cache_read_input_tokens','output_tokens')
ts=lambda s:datetime.fromisoformat(s.replace('Z','+00:00')).timestamp()
models=defaultdict(Counter); agents=[]; lanes=[]; spawned=[]; peak_par=[]
for p in sorted(glob.glob(R+'/claude-projects/**/*.jsonl',recursive=True)):
    seen={}; model=Counter(); names={}; first=None; t0=t1=None; laneload=[]
    for d in jl(p):
        if d.get('timestamp'): t=ts(d['timestamp']); t0=t0 or t; t1=t
        m=d.get('message') if isinstance(d.get('message'),dict) else {}
        if first is None and d.get('type')=='user': c=m.get('content'); first=(c if isinstance(c,str) else ' '.join(x.get('text','') for x in c or [] if isinstance(x,dict)))[:200]
        if d.get('type')=='assistant':
            if m.get('usage') and m.get('model')!='<synthetic>': seen[m['id']]=(m['model'],m['usage'])
            for x in m.get('content') or []:
                if x.get('type')!='tool_use': continue
                i=x['input']; names[x['id']]=(x['name'],i,d['timestamp'])
                if x['name'] in('Agent','Task'): spawned.append(dict(at=d['timestamp'],by=os.path.basename(p),model=i.get('model'),effort=i.get('effort'),type=i.get('subagent_type'),prompt=str(i.get('prompt'))[:160]))
        elif d.get('type')=='user' and isinstance(m.get('content'),list):
            for x in m['content']:
                if x.get('type')=='tool_result' and x.get('tool_use_id') in names:
                    nme,i,at=names[x['tool_use_id']]; c=i.get('command','') if nme=='Bash' else ''
                    for y in re.findall(r'--for-lane[ =]([a-z-]+)',c): laneload.append(y)
                    mv=re.findall(r'\bjaira\b[^\n;&|]*?\bmove\b[^\n;&|]*?--to[ =]([a-z-]+)',c)
                    for y in mv: lanes.append(dict(at=at,to=y,by=os.path.basename(p),ok=not x.get('is_error')))
    for mo,u in seen.values():
        model[mo]+=1
        for k in K: models[mo][k]+=u.get(k) or 0
        models[mo]['calls']+=1
    if seen: agents.append(dict(file=os.path.basename(p),models=dict(model),start=t0,end=t1,minutes=round((t1-t0)/60,1),tokens=sum(sum(u.get(k) or 0 for k in K) for _,u in seen.values()),lanes_loaded=sorted(set(laneload)),first=first))
lanes.sort(key=lambda x:x['at']); spawned.sort(key=lambda x:x['at'])
ev=sorted([(a['start'],1) for a in agents]+[(a['end'],-1) for a in agents]); c=0; par=0
for _,x in ev: c+=x; par=max(par,c)
# --- result events: one process = the last result (modelUsage is cumulative within a process)
cost=0; no_result=0; mu=defaultdict(Counter); wall=0; results=[]
for f in sorted(glob.glob(R+'/stream.*.jsonl')):
    last=None
    for d in jl(f):
        if d.get('type')=='result': last=d
    if last:
        cost+=last.get('total_cost_usd') or 0
        for m,u in (last.get('modelUsage') or {}).items():
            for k in('inputTokens','outputTokens','cacheReadInputTokens','cacheCreationInputTokens','costUSD'): mu[m][k]+=u.get(k) or 0
        results.append(dict(file=os.path.basename(f),subtype=last.get('subtype'),is_error=last.get('is_error'),turns=last.get('num_turns'),cost=last.get('total_cost_usd')))
        open(O+'/last-report.md','w').write(str(last.get('result'))+'\n')
    else: no_result+=1     # stopped or crashed: what it cost is not known
st=None; T='%Y-%m-%dT%H:%M:%S'
def cut():     # a start without an end: it ran at least until its last output
    return max(0,os.path.getmtime(f'{R}/stream.{k}.jsonl')-st.timestamp()) if st else 0
for l in open(R+'/times') if os.path.exists(R+'/times') else []:
    a=l.split()
    if a[1]=='start': wall+=cut(); st=datetime.strptime(a[0],T); k=a[2]
    elif a[1]=='end' and st: wall+=(datetime.strptime(a[0],T)-st).total_seconds(); st=None
wall+=cut()
rd=lambda f:open(f'{R}/{f}').read().strip() if os.path.exists(f'{R}/{f}') else ''
start=json.load(open(R+'/start.json')); tid=start.get('id'); tick=None
tickets={}
if tid:
    for f in glob.glob(R+'/board-end/**/*.md',recursive=True):
        x=open(f,errors='ignore').read()
        for t in start.get('ids') or [tid]:
            if 'id: ' in x[:200] and re.search(r'^id: \S*'+t+r'\s*$',x,re.M): shutil.copy(f,f'{O}/ticket-{t}.md'); tickets[t]=(re.search(r'^status: (.*)$',x,re.M) or [None,None])[1]
    shutil.rmtree(O+'/lanes',ignore_errors=True)
    if os.path.isdir(R+'/board-at-start/lanes'): shutil.copytree(R+'/board-at-start/lanes',O+'/lanes')
S=dict(cell=cell,arm=arm,task=task,run=n,finished=rd('finished'),pushes=len(rd('pushes').splitlines()),restarts=len(rd('restarts').splitlines()),
 wall_minutes=round(wall/60,1),cost_usd=round(cost,3),processes_without_cost=no_result,
 tokens_total=int(sum(sum(v for k,v in c.items() if k in K) for c in models.values())),tokens_by_model={m:dict(c) for m,c in models.items()},model_usage={m:dict(c) for m,c in mu.items()},
 lines={k:dict(added=v[0],removed=v[1],files=v[2]) for k,v in L.items()},processes=results,agents=agents,max_parallel_agents=par,spawned=spawned,
 lanes_moved=lanes,lane_path=[x['to'] for x in lanes if x['ok']],ticket=tid,ticket_status=tickets,
 export=exp,versions=rd('versions').splitlines(),model=rd('model'))
if subprocess.run([H+'/hidden.sh',R+'/final',task,O]).returncode: sys.exit(f'{cell}: the hidden checks gave no result, see {O}/hidden.log')
h=json.load(open(O+'/hidden.json')); S['build']=h['build']; S['own_tests_ok']=h['own_tests']['ok']; S['own_race_ok']=h['own_tests_race']['ok']
for k in('base','task'):
    c=h[k] or {}; S['hidden_'+k]=dict(passed=sum(v=='pass' for v in c.values()),total=len(c),failed=[x for x,v in c.items() if v!='pass'])
json.dump(S,open(O+'/summary.json','w'),indent=1,ensure_ascii=False)
shutil.rmtree(R+'/home/.cache/go-build',ignore_errors=True)
print(cell,S['finished'],'cost',S['cost_usd'],'min',S['wall_minutes'],'tok',S['tokens_total'],'hidden',S.get('hidden_task'),'base',S.get('hidden_base'),'lanes',S['lane_path'],'pushes',S['pushes'])
