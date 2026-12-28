#!/usr/bin/env python3
"""usage: brief.py <cell>...   one short block per collected cell: result, cost, failed checks with their reason."""
import json,sys,os
ROOT=os.path.dirname(os.path.dirname(os.path.realpath(__file__)))
for c in sys.argv[1:]:
    d=json.load(open(f'{ROOT}/results/{c}/summary.json')); h=json.load(open(f'{ROOT}/results/{c}/hidden.json')); n=lambda k:f"{sum(v=='pass' for v in (h[k] or {}).values())}/{len(h[k] or {})}"
    print(f"{c}: {n('task')} old {n('base')} own {d['own_tests_ok']}/{d['own_race_ok']} | {d['wall_minutes']} min {d['cost_usd']} $ {d['tokens_total']/1e6:.2f} M | src +{d['lines']['src']['added']} tests +{d['lines']['tests']['added']} | agents {d['max_parallel_agents']} pushes {d['pushes']} restarts {d['restarts']} lanes {d['lane_path']}")
    for k in('base','task'):
        for x,v in (h.get(k) or {}).items():
            if v!='pass': print(f'   RED {k}: {x} -> {str(v)[:260]}')
