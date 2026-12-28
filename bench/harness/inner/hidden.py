"""Runs inside testbox.sh: build, vet, the project's own tests, then the check files."""
import subprocess,json,os,sys,time
T=sys.argv[1]; H='/home/dev'; r={}
def go(*a,t=900):
    s=time.time()
    try: p=subprocess.run(['go',*a],cwd=H+'/code',capture_output=True,text=True,timeout=t); rc=p.returncode; out=p.stdout+p.stderr
    except subprocess.TimeoutExpired as e: rc=124; out='timeout'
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
    try: p=subprocess.run(['python3',f,o],env=env,timeout=700,capture_output=True,text=True); print(p.stdout[-90000:],p.stderr[-6000:])
    except subprocess.TimeoutExpired: print('TIMEOUT')
    r[k]=json.load(open(o)) if os.path.exists(o) else {'did_not_run':'no result file'}
json.dump(r,open(H+'/out/hidden.json','w'),indent=1,ensure_ascii=False)
