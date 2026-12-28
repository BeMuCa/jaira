import subprocess,json,os,glob,sys,re
os.chdir('/home/dev/toolshed')
def sh(*a,cwd=None): return subprocess.run(a,capture_output=True,text=True,cwd=cwd).stdout
wt=[l[9:] for l in sh('git','worktree','list','--porcelain').splitlines() if l.startswith('worktree ')]
root=sh('git','rev-list','--max-parents=0','--all').split()[-1]
X=['--','.',':!.jaira',':!CLAUDE.md',':!AGENTS.md',':!.gitattributes',':!.gitignore']
code=any(sh('git','diff','--name-only',root,b,*X).strip() for b in sh('git','for-each-ref','--format=%(refname)','refs/heads').split())
if os.path.isdir('.jaira'):
    # the ticket is newest where the work was done
    st=[]
    for w in wt:
        for f in glob.glob(w+'/.jaira/tickets/*.md')+glob.glob(w+'/.jaira/logbook/**/*.md',recursive=True):
            t=open(f,errors='ignore').read()
            if len(sys.argv)>1 and not re.search(r'^id: \S*'+sys.argv[1]+r'\s*$',t,re.M): continue
            st+=[l.split(':',1)[1].strip().strip('"') for l in t.splitlines() if l.startswith('status:')][:1]
    print('ok' if code and any(s in('signoff','done') for s in st) else 'open')
else:
    dirty=any(sh('git','status','--porcelain',cwd=w).strip() for w in wt)
    print('ok' if code and not dirty else 'open')
