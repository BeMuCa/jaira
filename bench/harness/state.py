#!/usr/bin/env python3
"""usage: state.py <cell-dir>   says how the last process of a cell ended. For a jaira arm `ok` means the ticket is in signoff or done;
for the baseline: there is a commit with code and nothing uncommitted. Judge cells (file `want`) are ok when the wanted file exists."""
import sys,glob,json,os,re,subprocess,time
R=sys.argv[1]; H=os.path.dirname(os.path.realpath(__file__))
fs=sorted(glob.glob(R+'/stream.*.jsonl'),key=lambda p:int(p.split('.')[-2]))
step=open(R+'/step').read().split() if os.path.exists(R+'/step') else None     # a set: <ticket number> <streams before it>
if step: fs=fs[int(step[1]):]
if not fs: print('new'); sys.exit()
sid=None
for f in fs:
    for l in open(f,errors='ignore'):
        if '"session_id"' in l:
            try: sid=json.loads(l).get('session_id') or sid
            except ValueError: pass
        if sid: break
    if sid: break
if not sid:
    # died before it began: start anew. Only a process with an end line in `times` died by itself, the others were stopped
    ended=sum(int(k)>(int(step[1]) if step else 0) for k in re.findall(r'^\S+ end (\d+)',open(R+'/times').read(),re.M))
    if ended<4: print('new'); sys.exit()
    print('broken'); sys.exit()
last=None; limit=None
for l in open(fs[-1],errors='ignore'):
    if '"type":"result"' in l or '"rate_limit_event"' in l:
        try: d=json.loads(l)
        except ValueError: continue
        if d.get('type')=='result': last=d
        elif d.get('type')=='rate_limit_event':
            i=d.get('rate_limit_info') or {}
            if i.get('status')=='rejected': limit=i.get('resetsAt') or 0
if last is None or last.get('is_error'):
    txt=str((last or {}).get('result') or '')+open(f"{R}/stderr.{fs[-1].split('.')[-2]}.log",errors='ignore').read()[-2000:]
    if limit is not None or re.search(r'(usage|session|weekly|hit your|5-hour).{0,20}limit',txt,re.I):
        w=max(60,min(6*3600,int((limit or 0)-time.time())+90)) if limit else 900
        print('limit',sid,w)
    else: print('cut',sid)
    sys.exit()
if os.path.exists(R+'/want'):
    print('ok' if os.path.exists(R+'/home/'+open(R+'/want').read().strip()) else f'early {sid}'); sys.exit()
tid=[json.load(open(R+'/start.json'))['ids'][int(step[0])-1]] if step else []
q=subprocess.run([H+'/sandbox.sh',R,'python3','-c',open(H+'/inner/done.py').read(),*tid],capture_output=True,text=True)
print('ok' if q.stdout.strip().endswith('ok') else f'early {sid}')
