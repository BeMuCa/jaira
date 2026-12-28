"""SD2: the checks of set SD (tasks 1 to 6) and new_checks.py (tasks 7 to 12 and their interplay)."""
import os,sys,importlib.util
H=os.path.dirname(os.path.realpath(__file__)); sys.path.insert(0,H)
from bench import main
for n,f in(('six',H+'/../SD/checks.py'),('new_checks',H+'/new_checks.py')):
    s=importlib.util.spec_from_file_location(n,f); m=importlib.util.module_from_spec(s); s.loader.exec_module(m)
main()
