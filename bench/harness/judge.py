#!/usr/bin/env python3
"""usage: judge.py <task> <batch> <order a|b> <cell>...   one blind judge over the given cells of one task (its instructions: judging.md).
The judge runs in the same sandbox as the runs and sees only TASK.md, base/ and v1..vN. Order b is the reverse of order a.
Writes results/_judge/<task>__<batch>__<order>/{map.json,scores.json,report.md,scrub.json}. Resumable."""
import sys,os,re,json,shutil,subprocess,random,glob,hashlib
H=os.path.dirname(os.path.realpath(__file__)); ROOT=os.path.dirname(H)
task,batch,order,*cells=sys.argv[1:]; name=f'{task}__{batch}__{order}'; R=f'{ROOT}/runs/_judge__{name}'; O=f'{ROOT}/results/_judge/{name}'
if os.path.exists(O+'/scores.json'): sys.exit(0)
cells=sorted(cells); random.Random(hashlib.sha256(f'{task}/{batch}'.encode()).hexdigest()).shuffle(cells)
if order=='b': cells.reverse()
SET=sum(l.startswith('## Task ') for l in open(f'{ROOT}/tasks/{task}/task.md')); FK=[f'F{i}' for i in range(1,SET+1)] or ['F']     # a set has one function grade per task
KEYS=FK+[f'S{i}' for i in range(1,6)]+[f'E{i}' for i in range(1,5)]+[f'T{i}' for i in range(1,6)]+['R','schwer','mittel','leicht']
if not os.path.exists(R+'/prepared'):
    shutil.rmtree(R,ignore_errors=True); D=R+'/home/blind'; os.makedirs(D); os.makedirs(O,exist_ok=True)
    shutil.copy(f'{ROOT}/tasks/{task}/task.md',D+'/TASK.md')
    SK=shutil.ignore_patterns('.git','.jaira','.claude','.agents','CLAUDE.md','AGENTS.md','.gitattributes')
    shutil.copytree(ROOT+'/'+open(f'{ROOT}/tasks/{task}/base').read().strip(),D+'/base',ignore=SK); m={}; scrub={}
    for i,c in enumerate(cells,1):
        v=f'v{i}'; m[v]=c; shutil.copytree(f'{ROOT}/runs/{c}/final',f'{D}/{v}',ignore=SK)
        sj=json.load(open(f'{ROOT}/runs/{c}/start.json')); tids=sj.get('ids') or ([sj['id']] if sj.get('id') else []); hits=[]
        for dp,_,fs in os.walk(f'{D}/{v}'):
            for f in fs:
                p=os.path.join(dp,f)
                try: s=open(p,encoding='utf-8').read()
                except UnicodeDecodeError: continue
                n=s
                for tid in tids:
                    n=re.sub(r'[ \t]*[(\[](?:ticket |jaira )?#?'+tid+r'[)\]]','',n,flags=re.I); n=re.sub(r'\b(?:ticket )?#?'+tid+r'\b:?[ \t]?','',n,flags=re.I)
                if n!=s: hits.append(os.path.relpath(p,D)); open(p,'w',encoding='utf-8').write(n)
                if re.search(r'jaira',n,re.I): hits.append('STILL NAMES JAIRA: '+os.path.relpath(p,D))
        scrub[v]=hits
    json.dump(m,open(O+'/map.json','w'),indent=1); json.dump(scrub,open(O+'/scrub.json','w'),indent=1)
    t=open(H+'/judging.md').read().replace('VARIANTS',', '.join(m))
    if SET: t=t.replace('implemented the same task',f'implemented the same {SET} tasks').replace('- F function: complete against TASK.md and works on the real path.',f'- F1..F{SET} function, one grade per task of TASK.md: complete against the text and the house rules in docs/, works on the real path and together with the other tasks.').replace('"F":n',', '.join(f'"F{i}":n' for i in range(1,SET+1))); assert f'"F{SET}":n' in t and f'- F1..F{SET}' in t
    open(R+'/prompt.txt','w').write(t)
    if os.path.isdir(ROOT+'/cache/go-build'): shutil.copytree(ROOT+'/cache/go-build',R+'/home/.cache/go-build')
    open(R+'/model','w').write('claude-opus-5-6 high\n'); open(R+'/want','w').write('scores.json'); open(R+'/prepared','w').close()
def bad():
    try: s=json.load(open(R+'/home/scores.json'))
    except (OSError,ValueError) as e: return repr(e)
    m=json.load(open(O+'/map.json'))
    for v in m:
        for k in KEYS:
            x=s.get(v,{}).get(k)
            if not isinstance(x,(int,float)): return f'{v}.{k} missing'
            if x<0 or x>10 and k not in('schwer','mittel','leicht'): return f'{v}.{k} is {x}, not 0 to 10'
        if not isinstance(s[v].get('defects'),list): return f'{v}.defects missing'
        for q in('schwer','mittel','leicht'):
            if sum(d.get('severity')==q for d in s[v]['defects'])!=s[v][q]: return f'{v}: number of {q} defects does not match the list'
for k in range(3):
    subprocess.run([H+'/cell.sh',R],check=True); b=bad()
    if not b: break
    print(name,'invalid:',b,file=sys.stderr); f=R+'/home/scores.json'
    if os.path.exists(f): os.replace(f,f+f'.bad{k}')
    if os.path.exists(R+'/finished'): os.remove(R+'/finished')
else: sys.exit(f'{name}: no valid scores')
m=json.load(open(O+'/map.json')); s=json.load(open(R+'/home/scores.json'))
json.dump({m[v]:s[v] for v in m},open(O+'/scores.json','w'),indent=1,ensure_ascii=False)
c=0; rep=''
for f in sorted(glob.glob(R+'/stream.*.jsonl')):
    last=None
    for l in open(f,errors='ignore'):
        if '"type":"result"' in l: last=json.loads(l)
    if last: c+=last['total_cost_usd']; rep=last.get('result') or rep
open(O+'/report.md','w').write(rep+f'\n\ncost_usd {c:.2f}\n'); shutil.rmtree(R+'/home/.cache/go-build',ignore_errors=True)
print(name,'done, cost',round(c,2))
