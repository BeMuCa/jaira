"""Runs inside the sandbox before the run: first commit, board, ticket, prompt."""
import subprocess, json, os, re, shutil, sys
B='/home/dev/.bench'; R='/home/dev/toolshed'; os.chdir(R)
def sh(*a, **k):
    r=subprocess.run(a, capture_output=True, text=True, **k)
    print('$', *[x if len(x)<80 else x[:77]+'...' for x in a]); print(r.stdout[-1500:], r.stderr[-1500:])
    if r.returncode: sys.exit(f'failed rc={r.returncode}: {a[:4]}')
    return r.stdout
env={l.split('=',1)[0]:l.split('=',1)[1].strip().strip('"') for l in open(B+'/arm/arm.env') if '=' in l and not l.startswith('#')}
t=open(B+'/task.md').read().strip()
# task.md holds one task, or several under `## Task <n>` (a set: all of them in one repository)
def parse(t):
    f=lambda k:re.search(rf'^{k}: (.*)$',t,re.M)[1]; L=t.split('done when:',1)[1].strip().splitlines()
    assert all(l.startswith('- ') for l in L); return f('title'),f('goal'),f('context'),[l[2:].strip() for l in L]
tasks=[parse(x) for x in (re.split(r'^## Task \d+$',t,flags=re.M)[1:] or [t])]; title,goal,ctx,dod=tasks[0]
HEAD=re.split(r'^## Task \d+$',t,flags=re.M)[0].strip() if len(tasks)>1 else ''
sh('git','init','-q'); sh('git','add','-A'); sh('git','commit','-q','-m','toolshed'); start={'start':sh('git','rev-parse','HEAD').strip()}
COMMON=("There is no person to ask while you work: where something is open, decide sensibly and write the decision down. "
        "Commit your work in this repository; there is no remote and nothing is pushed. Do not end your turn before everything is finished.")
if env.get('JAIRA')=='1':
    sh('jaira','init'); sh('jaira','whoami','--set','Dev'); sh('jaira','roles','install','--global')
    for l in env.get('LANES','').split(): sh('jaira','lanes','add',l)
    for l in env.get('REMOVE_LANES','').split(): sh('jaira','lanes','remove',l)
    if os.path.isdir(B+'/arm/lanes'):
        for f in sorted(os.listdir(B+'/arm/lanes')): shutil.copy(B+'/arm/lanes/'+f, '.jaira/lanes/'+f)
    if os.path.exists(B+'/arm/models'): shutil.copy(B+'/arm/models','.jaira/models')
    sh('jaira','share'); sh('jaira','update')
    start['lanes']=json.loads(sh('jaira','lanes','--json')) ; sh('jaira','validate')
    sh('git','add','-A'); sh('git','commit','-q','-m','Add a jaira board')
    start['ids']=[]; start['ticket']=[]
    for title,goal,ctx,dod in tasks:
        # a set: the sentences above the tasks are part of every ticket, because a worker sees only its own
        a=['jaira','create',title,'--goal',goal,'--context',ctx+('\n'+HEAD if HEAD else ''),'--assignee','Dev','--json']
        for d in dod: a+=['--dod',d]
        c=json.loads(sh(*a)); start['ticket'].append(c); start['ids'].append(c.get('handle') or c.get('id'))
    start['id']=start['ids'][0]
    sh('git','add','-A'); sh('git','commit','-q','--allow-empty','-m','chore: file '+', '.join(start['ids']))
    start['board_commit']=sh('git','rev-parse','HEAD').strip()
    shutil.copytree('.jaira',B+'/board')
    P=[f"/jaira-worker {tid}\n\n{COMMON}\n" for tid in start['ids']]; p=P[0]
    if len(P)>1:
        for i,x in enumerate(P,1): open(B+f'/prompt.{i}.txt','w').write(x)
else:
    p=f"Implement the following in this repository.\n\n{t}\n\n{COMMON}\n"
open(B+'/prompt.txt','w').write(p); json.dump(start,open(B+'/start.json','w'),indent=1)
