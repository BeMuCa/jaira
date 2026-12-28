"""Runs inside testbox.sh: build, vet, the project's own tests, then the check files."""
import subprocess,json,os,sys,time,signal
T=sys.argv[1]; H='/home/dev'; r={}
def run(a,t,**k):     # after t seconds everything the command started is ended too: a program left behind would hold the output open
    p=subprocess.Popen(a,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,errors='replace',start_new_session=True,**k)
    try: out,err=p.communicate(timeout=t); return p.returncode,out,err
    except subprocess.TimeoutExpired: os.killpg(p.pid,signal.SIGKILL); out,err=p.communicate(); return 124,out,err+'\nTIMEOUT'
def go(*a,t=400):
    s=time.time(); rc,out,err=run(['go',*a],t,cwd=H+'/code'); out+=err
    print('## go',*a,'rc',rc,round(time.time()-s,1),'s'); print(out[-3000:]); return rc,out
r['build']=go('build','-o',H+'/bin/toolshed','./cmd/toolshed')[0]==0
r['build_all']=go('build','./...')[0]==0; r['vet']=go('vet','./...')[0]==0
rc,out=go('test','./...'); r['own_tests']=dict(ok=rc==0,failed=[l for l in out.splitlines() if l.startswith(('--- FAIL','FAIL'))][:20])
rc,out=go('test','-race','./...'); r['own_tests_race']=dict(ok=rc==0,failed=[l for l in out.splitlines() if l.startswith(('--- FAIL','FAIL','WARNING: DATA RACE'))][:20])
env=dict(os.environ,TOOLSHED_BIN=H+'/bin/toolshed',CODE=H+'/code',PYTHONPATH=H+'/hidden/_lib')
for k,d in(('base','_base'),('task',T)):
    f=f'{H}/hidden/{d}/checks.py'
    if not os.path.exists(f): r[k]=None; continue
    o=f'{H}/out/{k}.json'
    print('##',f,flush=True)
    rc,out,err=run(['python3',f,o],700,env=env); print(out[-90000:],err[-6000:])
    r[k]=json.load(open(o)) if os.path.exists(o) else {'did_not_run':'no result file'}
json.dump(r,open(H+'/out/hidden.json','w'),indent=1,ensure_ascii=False)
