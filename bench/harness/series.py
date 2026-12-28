#!/usr/bin/env python3
"""usage: series.py <queue-file> [--dry]   works a list of jobs, one per line, resumable (finished ones are skipped):
     <arm> <task> <n>                       a cell: prepare, run, collect
     judge <task> <batch> <a|b> <cell>...   a blind judge, once all its cells are collected
Never runs more agents at once than harness/agent-limit says (a cell counts AGENTS from its arm.env, a judge 1) and starts
nothing below 2.5 GiB available memory. The limit file is read again before every start."""
import sys,os,subprocess,time,threading,shutil
H=os.path.dirname(os.path.realpath(__file__)); ROOT=os.path.dirname(H); Q=os.path.realpath(sys.argv[1])
def log(*a):
    l=time.strftime('%FT%T ')+' '.join(map(str,a)); print(l,flush=True); open(ROOT+'/runs/queue.log','a').write(l+'\n')
limit=lambda:int(open(H+'/agent-limit').read().split()[0])
mem=lambda:int(next(l for l in open('/proc/meminfo') if l.startswith('MemAvailable')).split()[1])/1048576
def jobs(): return [l.split('#')[0].split() for l in open(Q) if l.split('#')[0].strip()]
cell=lambda j:'__'.join(j[:3])
def done(j): return os.path.exists(f'{ROOT}/results/_judge/{j[1]}__{j[2]}__{j[3]}/scores.json') if j[0]=='judge' else os.path.exists(f'{ROOT}/results/{cell(j)}/summary.json')
def ready(j): return j[0]!='judge' or all(os.path.exists(f'{ROOT}/results/{c}/summary.json') for c in j[4:])
def weight(j):
    if j[0]=='judge': return 1
    env=dict(l.strip().split('=',1) for l in open(f'{ROOT}/arms/{j[0]}/arm.env') if '=' in l and not l.startswith('#'))
    n=int(env['AGENTS'])
    return max(n,limit()) if env.get('ALONE')=='1' else n     # ALONE=1: no other cell and no judge beside it
failed=set(); run={}
def work(j):
    k=' '.join(j)
    try:
        if j[0]=='judge': r=[[H+'/judge.py',*j[1:]]]
        else: c=f'{ROOT}/runs/{cell(j)}'; r=[[H+'/prepare.sh',*j],[H+'/cell.sh',c],[H+'/collect.py',c]]
        for a in r:
            p=subprocess.run(a,capture_output=True,text=True)
            if p.returncode: raise RuntimeError(f'{os.path.basename(a[0])} rc={p.returncode} {(p.stderr or p.stdout)[-400:]}')
        log('done',k,p.stdout.strip()[-600:])
    except Exception as e: failed.add(k); log('FAILED',k,e)
    finally: run.pop(k,None)
if '--dry' in sys.argv:
    for j in jobs(): print('done ' if done(j) else 'open ',weight(j),*j)
    sys.exit()
while True:
    J=[j for j in jobs() if not done(j) and ' '.join(j) not in failed]
    if not J and not run: break
    started=False
    for j in J:
        k=' '.join(j)
        if k in run or not ready(j): continue
        if sum(weight(x.split()) for x in run)+weight(j)>limit(): break     # keep the order: a big one is not overtaken for ever
        if mem()<2.5 or shutil.disk_usage(ROOT).free<20e9: break
        log('start',k); t=threading.Thread(target=work,args=(j,)); run[k]=t; t.start(); started=True; time.sleep(20); break
    if not run and not started and J and all(not ready(j) for j in J): log('stuck: judges wait for cells that are not in the queue or failed'); break
    if not started: time.sleep(15)
log('queue empty; failed:',sorted(failed) or 'none'); sys.exit(bool(failed))
