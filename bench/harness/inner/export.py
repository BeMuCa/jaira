"""Runs inside the sandbox after the run: finds the final code (main checkout, ticket branch or worktree) and exports it."""
import subprocess,json,os,shutil,glob
B='/home/dev/.bench'; os.chdir('/home/dev/toolshed'); start=json.load(open(B+'/start.json'))['start']
def sh(*a,cwd=None): return subprocess.run(a,capture_output=True,text=True,cwd=cwd).stdout
X=['--','.',':!.jaira',':!CLAUDE.md',':!AGENTS.md',':!.gitattributes',':!.gitignore']
wts={}; cur=None
for l in sh('git','worktree','list','--porcelain').splitlines():
    if l.startswith('worktree '): cur=l[9:]; wts[cur]=None
    elif l.startswith('branch '): wts[cur]=l[7:]
cands=[]
seen=set()
for w,b in wts.items():
    if not os.path.isdir(w): continue
    head=sh('git','rev-parse','HEAD',cwd=w).strip(); dirty=[l for l in sh('git','status','--porcelain','-uall',*X,cwd=w).splitlines()]
    cands.append(dict(where=w,branch=b,head=head,dirty=len(dirty))); seen.add(b)
for b in sh('git','for-each-ref','--format=%(refname)','refs/heads').split():
    if b not in seen: cands.append(dict(where=None,branch=b,head=sh('git','rev-parse',b).strip(),dirty=0))
for c in cands:
    c['code_commits']=int(sh('git','rev-list','--count',start+'..'+c['head'],*X).strip() or 0)
    c['last']=int((sh('git','log','-1','--format=%ct',start+'..'+c['head'],*X).strip() or 0))
    c['files']=len(sh('git','diff','--name-only',start,c['head'],*X).split('\n'))-1
cands.sort(key=lambda c:(c['code_commits']>0 or c['dirty']>0,c['last'],c['code_commits'],c['dirty'],bool(c['where'])),reverse=True)
best=cands[0]
# another branch with code that the chosen one does not contain
best_all=[c for c in cands[1:] if c['code_commits'] and subprocess.run(['git','merge-base','--is-ancestor',c['head'],best['head']]).returncode]
F=B+'/final'; shutil.rmtree(F,ignore_errors=True); os.makedirs(F)
if best['where']:
    p=subprocess.run(['git','ls-files','-coz','--exclude-standard'],cwd=best['where'],capture_output=True).stdout.split(b'\0')
    for f in p:
        if not f: continue
        s=os.path.join(best['where'].encode(),f); d=os.path.join(F.encode(),f)
        if os.path.isfile(s) and not os.path.islink(s): os.makedirs(os.path.dirname(d),exist_ok=True); shutil.copy2(s,d)
else: subprocess.run(f"git archive {best['head']} | tar -x -C {F}",shell=True)
# newest copy of the board
bd=[w for w in wts if os.path.isdir(w+'/.jaira')]
if bd:
    def tick(w): return max([os.path.getmtime(f) for f in glob.glob(w+'/.jaira/**/*.md',recursive=True)] or [0])
    shutil.copytree(max(bd,key=tick)+'/.jaira',B+'/board-end',dirs_exist_ok=True)
json.dump(dict(chosen=best,candidates=cands,not_contained=best_all,log=sh('git','log','--format=%h %ct %s',start+'..'+best['head']).splitlines()),open(B+'/export.json','w'),indent=1)
