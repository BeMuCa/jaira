#!/usr/bin/env python3
"""usage: series.py <queue-file> [--dry]   works a list of jobs, one per line, resumable (finished ones are skipped):
     <arm> <task> <n>                       a cell: prepare, run, collect
     judge <task> <batch> <a|b> <cell>...   a blind judge, once all its cells are collected
Never runs more agents at once than harness/agent-limit says (a cell counts AGENTS from its arm.env, a judge 1) and starts
nothing below 2.5 GiB available memory. The limit file is read again before every start.
Ctrl-C or SIGTERM ends the jobs this queue started, agents included; the same command goes on later."""
import sys,os,signal,subprocess,time,threading,shutil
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
def problem(j):
    """why this job can never run, or None"""
    if len(j)<(5 if j[0]=='judge' else 3): return 'not a job: see the usage'
    if not os.path.exists(f'{ROOT}/tasks/{j[1]}/task.md'): return f'no task set {j[1]}'
    if j[0]=='judge': return next((f'the code of {c} is not in runs/ on this computer, only its result' for c in j[4:] if os.path.exists(f'{ROOT}/results/{c}/summary.json') and not os.path.isdir(f'{ROOT}/runs/{c}/final')),None)
    if not os.path.exists(f'{ROOT}/arms/{j[0]}/arm.env'): return f'no arm {j[0]}'
    if weight(j)>limit(): return f'needs {weight(j)} agents at once, harness/agent-limit allows {limit()}'
failed=set(); run={}; procs=set()
def stop(*_):     # each step runs in a session of its own, so this reaches the queue's own steps with their sandbox and nothing else
    log('stopped; jobs that were running:',sorted(run) or 'none')
    for p in list(procs):
        try: os.killpg(p.pid,signal.SIGKILL)
        except ProcessLookupError: pass
    os._exit(130)
def work(j):
    k=' '.join(j)
    try:
        if j[0]=='judge': r=[[H+'/judge.py',*j[1:]]]
        else: c=f'{ROOT}/runs/{cell(j)}'; r=[[H+'/prepare.sh',*j],[H+'/cell.sh',c],[H+'/collect.py',c]]
        for a in r:
            p=subprocess.Popen(a,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,start_new_session=True); procs.add(p); out,err=p.communicate(); procs.discard(p)
            if p.returncode: raise RuntimeError(f'{os.path.basename(a[0])} rc={p.returncode} {(err or out)[-400:]}')
        log('done',k,out.strip()[-600:])
    except Exception as e: failed.add(k); log('FAILED',k,e)
    finally: run.pop(k,None)
if '--dry' in sys.argv:
    for j in jobs(): print('done ' if done(j) else 'open ',*j,'' if done(j) else problem(j) or '')
    sys.exit()
bad=[(j,problem(j)) for j in jobs() if not done(j) and problem(j)]
if bad: sys.exit('nothing started:\n'+'\n'.join(f"  {' '.join(j)}: {p}" for j,p in bad))     # said before anything is paid for
os.makedirs(ROOT+'/runs',exist_ok=True); signal.signal(signal.SIGINT,stop); signal.signal(signal.SIGTERM,stop); waits=False
while True:
    J=[j for j in jobs() if not done(j) and ' '.join(j) not in failed]
    if not J and not run: break
    started=False
    for j in J:
        k=' '.join(j)
        if k in run or not ready(j): continue
        if problem(j): failed.add(k); log('FAILED',k,problem(j)); continue
        if sum(weight(x.split()) for x in run)+weight(j)>limit(): break     # keep the order: a big one is not overtaken for ever
        if mem()<2.5 or shutil.disk_usage(ROOT).free<20e9:
            if not waits: log(f'waiting with {k}: {mem():.1f} GiB of memory available, 2.5 needed; {shutil.disk_usage(ROOT).free/1e9:.0f} GB of disk free, 20 needed')
            waits=True; break
        waits=False
        log('start',k); t=threading.Thread(target=work,args=(j,)); run[k]=t; t.start(); started=True; time.sleep(20); break
    if not run and not started and J and all(not ready(j) for j in J): log('stuck: judges wait for cells that are not in the queue or failed'); break
    if not started: time.sleep(15)
log('queue empty; failed:',sorted(failed) or 'none'); sys.exit(bool(failed))
