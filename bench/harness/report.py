#!/usr/bin/env python3
"""usage: report.py <set>|all [--batch <prefix>] [--base A0] [--md out.md] [--pilots]    set: a comma list of task sets.
Grades per run and arm as GRADING.md says, permutation test inside the sets against the baseline (one-sided).
`all` prints one table with every run in results/, calibration included; that is what RESULTS.md is made of."""
import sys,os,json,glob,random,argparse
from collections import defaultdict
ROOT=os.path.dirname(os.path.dirname(os.path.realpath(__file__)))
a=argparse.ArgumentParser(); a.add_argument('set'); a.add_argument('--batch',default=''); a.add_argument('--base',default='A0'); a.add_argument('--md'); a.add_argument('--results',default=ROOT+'/results'); a.add_argument('--pilots',action='store_true',help='show only the runs that do not count (label not a number)'); A=a.parse_args()
want=lambda t:A.set=='all' or t in A.set.split(',')
mean=lambda x:sum(x)/len(x) if x else float('nan')
def checks(f,k):     # read from hidden.json, not from the copy in summary.json: checking a run again replaces it
    c=json.load(open(f))[k] or {}; return dict(passed=sum(v=='pass' for v in c.values()),total=len(c),failed=[n for n,v in c.items() if v!='pass'])
sc=defaultdict(list)
for f in glob.glob(A.results+'/_judge/*/scores.json'):
    t,b,o=os.path.basename(os.path.dirname(f)).split('__')
    if b.startswith(A.batch):
        for c,s in json.load(open(f)).items(): sc[c].append(s)
rows=[]
for f in sorted(glob.glob(A.results+'/*__*/summary.json')):
    d=json.load(open(f))
    if not want(d['task']): continue
    if A.set!='all' and str(d['run']).isdigit()==A.pilots: continue     # calibration runs (p1, ...) never count
    hj=os.path.dirname(f)+'/hidden.json'; h=checks(hj,'task'); share=h['passed']/h['total'] if h['total'] else float('nan'); J=sc.get(d['cell'],[])
    FK=[k for k in(J[0] if J else {}) if k[0]=='F']; J=[{**s,'F':mean([s[k] for k in FK])} for s in J]; W=(3,1,.25)     # deductions per severe, medium and minor defect
    m=lambda k:mean([s[k] for s in J]); g=lambda p,n:mean([mean([s[f'{p}{i}'] for i in range(1,n+1)]) for s in J])
    r=dict(cell=d['cell'],end=d['finished'],arm=d['arm'],task=d['task'],share=share,F=m('F'),S=g('S',5),E=g('E',4),T=g('T',5),R=m('R'),schwer=m('schwer'),mittel=m('mittel'),leicht=m('leicht'),
      cost=d['cost_usd'],tok=d['tokens_total']/1e6,min=d['wall_minutes'],push=d['pushes'],base=checks(hj,'base')['failed'],more=d.get('processes_without_cost'),failed=h.get('failed'),lines=d['lines'],judges=len(J),sub={k:m(k) for k in(J[0] if J else {}) if k not in('defects',)},lanes=list(dict.fromkeys(l for l in d['lane_path'] if l!='todo')),h=h,
      kind='calibration' if not str(d['run']).isdigit() else 'confirmed' if d['task']=='SH' else 'exploratory',
      models=', '.join([d['model']]+[m for m in d['tokens_by_model'] if m!=d['model'].split()[0]]))
    r['err']=mean([max(0,10-W[0]*s['schwer']-W[1]*s['mittel']-W[2]*s['leicht']) for s in J])
    r['note']=40*share+2*r['F']+r['err']+r['S']+r['E']+.8*r['T']+.2*r['R']; rows.append(r)
out=[]; P=out.append; f1=lambda x:'-' if x!=x else f'{x:.1f}'
if A.set=='all': P("""# Results

Written by `harness/report.py all --md RESULTS.md` from the files in `results/`; do not edit it by hand.
How a grade is made: [GRADING.md](GRADING.md). What an arm is: `arms/<arm>/`, described in [README.md](README.md).

- **exploratory**: a run on a public set. It shows a direction and proves nothing.
- **confirmed**: a run on the held-back set, under the rule in GRADING.md.
- **calibration**: a trial (its name has a letter). It never counts.
- **gave-up**, **land-failed** beside the kind: the run did not reach its end; its grade is for what was there.
- `-`: not graded, because no judge has read it or the set has no hidden checks.
- Cost with `≥`: a process of this run was stopped or crashed, and what it cost is not known.
- Lanes: in the order in which the tickets first reached them. `none` is the baseline, one agent without a board.
""")
P('| Run | Kind | Models | Lanes | **Grade** (100) | Hidden tests (40) | Function (20) | Defects (10) | Cleanliness (10) | Simplicity (10) | Tests (8) | Docs (2) | Checks passed | Defects severe/medium/minor | Judges | M tokens | Cost $ | Minutes | Pushes |\n|'+'---|'*19)
for r in sorted(rows,key=lambda r:(r['task'],r['arm'],r['cell'])):
    P(f"| {r['cell']} | {r['kind']}{'' if r['end']=='ok' else ', **'+r['end']+'**'} | {r['models']} | {' '.join(r['lanes']) or 'none'} | **{f1(r['note'])}** | {f1(40*r['share'])} | {f1(2*r['F'])} | {f1(r['err'])} | {f1(r['S'])} | {f1(r['E'])} | {f1(.8*r['T'])} | {f1(.2*r['R'])} | {r['h']['passed']}/{r['h']['total']} | {f1(r['schwer'])}/{f1(r['mittel'])}/{f1(r['leicht'])} | {r['judges']} | {r['tok']:.1f} | {'≥ ' if r['more'] else ''}{r['cost']:.2f} | {r['min']:.0f} | {r['push']} |")
by=defaultdict(lambda:defaultdict(list))
for r in rows:
    if r['judges']: by[r['arm']][r['task']].append(r)     # a run nobody has judged has no grade to compare
def arm_mean(arm,k): return mean([mean([r[k] for r in v]) for v in by[arm].values()])
def perm(arm,k='note',N=200000):
    T=[t for t in by[arm] if t in by[A.base]]; X=[([r[k] for r in by[arm][t]],[r[k] for r in by[A.base][t]]) for t in T]
    if not X or any(v!=v for x in X for y in x for v in y): return None,None,T
    obs=mean([mean(x)-mean(y) for x,y in X]); rnd=random.Random(1); n=0; pools=[(x+y,len(x)) for x,y in X]
    for _ in range(N):
        s=0
        for p,l in pools: q=rnd.sample(p,l); a_=sum(q); s+=a_/l-(sum(p)-a_)/(len(p)-l)
        n+=s/len(pools)>=obs-1e-9
    return obs,(n+1)/(N+1),T
if A.set!='all': P('\n| Arm | Runs | Sets | Grade | Distance to '+A.base+' | p | Checks % | F | Defect points | severe (sum) | medium (mean) | minor (mean) | S | E | T | R | Cost $/run | M tokens/run | Min/run |\n|'+'---|'*19)
for arm in [] if A.set=='all' else sorted(by,key=lambda x:-arm_mean(x,'note') if arm_mean(x,'note')==arm_mean(x,'note') else 0):
    al=[r for v in by[arm].values() for r in v]; o,p,T=perm(arm) if arm!=A.base else (0,None,[])
    P(f"| {arm} | {len(al)} | {len(by[arm])} | {f1(arm_mean(arm,'note'))} | {'-' if o is None else f'{o:+.1f}'} | {'-' if p is None else f'{p:.4f}'} | {100*arm_mean(arm,'share'):.1f} | {f1(arm_mean(arm,'F'))} | {f1(arm_mean(arm,'err'))} | {f1(sum(r['schwer'] for r in al))} | {arm_mean(arm,'mittel'):.2f} | {arm_mean(arm,'leicht'):.2f} | {f1(arm_mean(arm,'S'))} | {f1(arm_mean(arm,'E'))} | {f1(arm_mean(arm,'T'))} | {f1(arm_mean(arm,'R'))} | {arm_mean(arm,'cost'):.2f} | {arm_mean(arm,'tok'):.1f} | {arm_mean(arm,'min'):.0f} |")
NF=max([sum(k[0]=='F' and len(k)>1 for k in r['sub']) for r in rows] or [0]); FS=['F']+[f'F{i}' for i in range(1,NF+1)]
P('\nSingle grades, 0 to 10, mean of the judges:\n\n| Run | '+' | '.join(FS+[f'S{i}' for i in range(1,6)]+[f'E{i}' for i in range(1,5)]+[f'T{i}' for i in range(1,6)]+['R'])+' | Lines src/tests |\n|'+'---|'*(17+len(FS)))
for r in rows:
    ks=FS+[f'S{i}' for i in range(1,6)]+[f'E{i}' for i in range(1,5)]+[f'T{i}' for i in range(1,6)]+['R']; L=r['lines']
    P(f"| {r['cell']} | "+' | '.join(f1(r['sub'].get(k,float('nan'))) for k in ks)+f" | +{L.get('src',{}).get('added',0)}/+{L.get('tests',{}).get('added',0)} |")
P('\nHidden checks that failed:\n')
for r in rows:
    if r['failed'] or r['base']: P(f"- {r['cell']}: {', '.join(r['failed'] or [])}"+(f" | old functions: {', '.join(r['base'])}" if r['base'] else ''))
s='\n'.join(out)+'\n'; open(A.md,'w').write(s) if A.md else print(s)
