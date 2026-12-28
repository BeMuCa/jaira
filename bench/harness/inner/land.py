"""Runs inside the sandbox between two tickets of a set: what the finished worker left (own branch or worktree) goes onto main, as a teamlead
would merge it, so that the next worker starts from it. argv: ticket id."""
import subprocess,json,os,sys
os.chdir('/home/dev/toolshed'); tid=sys.argv[1]; main='/home/dev/toolshed'
def sh(*a,cwd=None):
    r=subprocess.run(a,capture_output=True,text=True,cwd=cwd)
    if r.returncode: sys.exit(f'land {tid}: {a} rc={r.returncode} {r.stderr[-400:]}')
    return r.stdout
wts={}; cur=None
for l in sh('git','worktree','list','--porcelain').splitlines():
    if l.startswith('worktree '): cur=l[9:]; wts[cur]=None
    elif l.startswith('branch refs/heads/'): wts[cur]=l[18:]
for w in wts:       # board state (and whatever else lies about) is committed where it is
    if os.path.isdir(w) and sh('git','status','--porcelain',cwd=w).strip(): sh('git','add','-A',cwd=w); sh('git','commit','-q','-m',f'chore({tid}): state after signoff',cwd=w)
if wts.get(main)!='main': sh('git','checkout','-q','main')
before=sh('git','rev-parse','HEAD').strip()
new=[b for b in sh('git','for-each-ref','--sort=committerdate','--format=%(refname:short)','refs/heads').split() if b!='main' and sh('git','rev-list','--count','main..'+b).strip()!='0']
for b in new:
    r=subprocess.run(['git','merge','-q','--no-edit',b],capture_output=True,text=True)
    if r.returncode:        # board files: the branch knows better; code: stop
        bad=[f for f in sh('git','diff','--name-only','--diff-filter=U').split() if not f.startswith('.jaira/')]
        if bad: subprocess.run(['git','merge','--abort']); sys.exit(f'land {tid}: conflict merging {b}: {bad}')
        sh('git','checkout','--theirs','--','.jaira'); sh('git','add','-A'); sh('git','commit','-q','--no-edit')
print(json.dumps(dict(ticket=tid,merged=new,main=sh('git','rev-parse','HEAD').strip(),files=len(sh('git','diff','--name-only',before,'HEAD').split()))))
