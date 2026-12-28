#!/usr/bin/env python3
"""usage: series.py <queue-file> [--dry]   works a list of jobs, one per line, resumable (finished ones are skipped):
     <arm> <task> <n>                       a cell: prepare, run, collect
     judge <task> <batch> <a|b> <cell>...   a blind judge, once all its cells are collected
Never runs more agents at once than harness/agent-limit says (a cell counts AGENTS from its arm.env, a judge 1) and starts
nothing below 2.5 GiB available memory. The limit file is read again before every start.
Ctrl-C, SIGTERM or closing the terminal (without nohup) ends the jobs this queue started, agents included; the same command goes on later.
Only one queue runs in a clone at a time."""
import sys,os,re,signal,subprocess,time,threading,shutil,fcntl
H=os.path.dirname(os.path.realpath(__file__)); ROOT=os.path.dirname(H); Q=os.path.realpath(sys.argv[1])
def log(*a):
    l=time.strftime('%FT%T ')+' '.join(map(str,a)); open(ROOT+'/runs/queue.log','a').write(l+'\n')
    try: print(l,flush=True)
    except OSError: pass     # nobody reads the output any more
def limit():
    try: limit.last=int(open(H+'/agent-limit').read().split()[0])
    except (OSError,ValueError,IndexError): pass     # being edited just now: the last good number stays
    return limit.last
limit.last=0
mem=lambda:int(next(l for l in open('/proc/meminfo') if l.startswith('MemAvailable')).split()[1])/1048576
def jobs(): return [l.split('#')[0].split() for l in open(Q) if l.split('#')[0].strip()]
cell=lambda j:'__'.join(j[:3])
def done(j): return len(j)>3 and os.path.exists(f'{ROOT}/results/_judge/{j[1]}__{j[2]}__{j[3]}/scores.json') if j[0]=='judge' else os.path.exists(f'{ROOT}/results/{cell(j)}/summary.json')
def ready(j): return j[0]!='judge' or all(os.path.exists(f'{ROOT}/results/{c}/summary.json') for c in j[4:])
def agents(j):
    """how many agents a job needs, and whether nothing may run beside it (ALONE=1)"""
    if j[0]=='judge': return 1,False
    env=dict(l.split('#')[0].strip().split('=',1) for l in open(f'{ROOT}/arms/{j[0]}/arm.env') if '=' in l.split('#')[0])
    return int(env['AGENTS']),env.get('ALONE')=='1'
weight=lambda a:max(a[0],limit()) if a[1] else a[0]
def problem(j):
    """why this job can never run, or None"""
    judge=j[0]=='judge'; name=r'[A-Za-z0-9.-]+'     # __ separates the parts of a run's name
    if judge and (len(j)<5 or j[3] not in('a','b')): return 'must be: judge <set> <group> <a|b> <run>...'
    if not judge and len(j)!=3: return 'must be: <arm> <set> <run>'
    if not all(re.fullmatch(name,x) for x in j[:3]): return 'names may hold letters, digits, dot and hyphen only'
    if not os.path.exists(f'{ROOT}/tasks/{j[1]}/task.md'): return f'no task set {j[1]}'
    if not judge:
        try: agents(j); return
        except OSError: return f'no arm {j[0]}'
        except (KeyError,ValueError): return f'arms/{j[0]}/arm.env has no line AGENTS=<number>'
    for c in j[4:]:
        if not re.fullmatch(f'{name}__{re.escape(j[1])}__{name}',c): return f'{c} is not a run of the set {j[1]}'
        if os.path.exists(f'{ROOT}/results/{c}/summary.json') and not os.path.isdir(f'{ROOT}/runs/{c}/final'): return f'the code of {c} is not in runs/ on this computer, only its result'
def short():
    """what the computer is short of, or None"""
    m=mem(); d=shutil.disk_usage(ROOT).free/1e9
    return f'{m:.1f} GiB of memory available, 2.5 needed' if m<2.5 else f'{d:.0f} GB of disk free, 20 needed' if d<20 else None
failed=set(); run={}; procs=set()
def stop(*_):     # each step runs in a session of its own, so this reaches the queue's own steps with their sandbox and nothing else
    for p in list(procs):
        try: os.killpg(p.pid,signal.SIGKILL)
        except ProcessLookupError: pass
    try: log('stopped; jobs that were running:',sorted(run) or 'none')
    finally: os._exit(130)
def work(j):
    k=' '.join(j)
    try:
        if j[0]=='judge': r=[[H+'/judge.py',*j[1:]]]
        else: c=f'{ROOT}/runs/{cell(j)}'; r=[[H+'/prepare.sh',*j],[H+'/cell.sh',c],[H+'/collect.py',c]]
        for a in r:
            p=subprocess.Popen(a,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,start_new_session=True,pass_fds=[lock.fileno()]); procs.add(p); out,err=p.communicate(); procs.discard(p)
            if p.returncode: raise RuntimeError(f'{os.path.basename(a[0])} rc={p.returncode} {(err or out)[-400:]}')
        log('done',k,out.strip()[-600:])
    except Exception as e: failed.add(k); log('FAILED',k,e)
    finally: run.pop(k,None)
if '--dry' in sys.argv:
    for j in jobs(): print('done ' if done(j) else 'open ',*j,'' if done(j) else problem(j) or '')
    sys.exit()
bad=[(j,problem(j)) for j in jobs() if not done(j) and problem(j)]
if bad: sys.exit('nothing started:\n'+'\n'.join(f"  {' '.join(j)}: {p}" for j,p in bad))     # said before anything is paid for
os.makedirs(ROOT+'/runs',exist_ok=True); told=None
lock=open(ROOT+'/runs/queue.lock','w')     # every step holds it too, so no queue starts while something of an earlier one still works
try: fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
except OSError: sys.exit('nothing started: another queue, or a step it left behind, is still running in this clone')
for n in(signal.SIGINT,signal.SIGTERM,signal.SIGHUP):
    if n!=signal.SIGHUP or signal.getsignal(n)!=signal.SIG_IGN: signal.signal(n,stop)     # nohup: closing the terminal is meant to change nothing
while True:
    J=[j for j in jobs() if not done(j) and ' '.join(j) not in failed]
    if not J and not run: break
    started=False
    for j in J:
        k=' '.join(j)
        if k in run or not ready(j): continue
        if problem(j): failed.add(k); log('FAILED',k,problem(j)); continue
        a=agents(j); full=sum(map(weight,list(run.values())))+weight(a)>limit()     # keep the order: a big one is not overtaken for ever
        why=f'it needs {weight(a)} agents at once, harness/agent-limit allows {limit()}' if full and not run else None if full else short()
        if why and not told: log(f'waiting with {k}: {why}')
        told=why
        if full or why: break
        log('start',k); t=threading.Thread(target=work,args=(j,)); run[k]=a; t.start(); started=True; time.sleep(20); break
    if not run and not started and J and all(not ready(j) for j in J): log('stuck: judges wait for cells that are not in the queue or failed'); break
    if not started: time.sleep(15)
log('queue empty; failed:',sorted(failed) or 'none'); sys.exit(bool(failed))
