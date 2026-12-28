#!/usr/bin/env python3
"""usage: brief.py <cell>...   one short block per collected cell: result, cost, failed checks with their reason."""
import json,sys,os
ROOT=os.path.dirname(os.path.dirname(os.path.realpath(__file__)))
for c in sys.argv[1:]:
    d=json.load(open(f'{ROOT}/results/{c}/summary.json')); t=d['hidden_task'] or {}; b=d['hidden_base'] or {}
    print(f"{c}: {t.get('passed')}/{t.get('total')} old {b.get('passed')}/{b.get('total')} own {d['own_tests_ok']}/{d['own_race_ok']} | {d['wall_minutes']} min {d['cost_usd']} $ {d['tokens_total']/1e6:.2f} M | src +{d['lines']['src']['added']} tests +{d['lines']['tests']['added']} | agents {d['max_parallel_agents']} pushes {d['pushes']} restarts {d['restarts']} lanes {d['lane_path']}")
    h=json.load(open(f'{ROOT}/runs/{c}/hidden.json')) if os.path.exists(f'{ROOT}/runs/{c}/hidden.json') else json.load(open(f'{ROOT}/results/{c}/hidden.json')) if os.path.exists(f'{ROOT}/results/{c}/hidden.json') else {}
    for k in('base','task'):
        for n,v in (h.get(k) or {}).items():
            if v!='pass': print(f'   RED {k}: {n} -> {str(v)[:260]}')
