#!/usr/bin/env python3
"""Füttert den Compiler mit kaputten Programmen. Er darf nur Fehlermeldungen liefern.

Aufruf: python3 tests/fuzz.py [Startzahl]
"""
import glob, random, re, subprocess, os, sys, tempfile, collections
fz = tempfile.mkdtemp()
os.chdir(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..'))
subprocess.run(['go', 'build', '-o', 'tests/tachys-bin', '.'], check=True)
files=sorted(glob.glob('beispiele/*.ty'))
found = collections.OrderedDict()
tok=re.compile(r'"(?:\\.|[^"\\\n])*"|\w+|\n|[^\w\s]|[ \t]+')
def mutate(src,r):
    t=tok.findall(src)
    for _ in range(r.randint(1,3)):
        i=r.randrange(len(t)); k=r.randrange(7)
        if k==0: del t[i]
        elif k==1: t.insert(i,t[r.randrange(len(t))])
        elif k==2: j=r.randrange(len(t)); t[i],t[j]=t[j],t[i]
        elif k==3: t=t[:i]
        elif k==4: t[i]=r.choice(['int','float','string','x','0','"a"','(',')','{','}','[',']',',','.','&','*','=','null','struct','return','par','for','defer','map','func','new','len','append'])
        elif k==5: del t[i:i+r.randint(2,12)]
        else: t.insert(i,r.choice(['&','*','.x','[0]','()','(1)','{}',' int ','-','!']))
        if not t: t=['x']
    return ''.join(t)
start = int(sys.argv[1]) if len(sys.argv) > 1 else 0
import concurrent.futures as cf
def run(n):
    rr=random.Random(n)
    src=mutate(open(rr.choice(files)).read(),rr)
    path=f'{fz}/p{n}.ty'; open(path,'w').write(src)
    try:
        p=subprocess.run([os.path.abspath('tests/tachys-bin'),path],capture_output=True,text=True,timeout=40)
    except subprocess.TimeoutExpired:
        return ('TIMEOUT',path)
    out=p.stdout+p.stderr
    if 'interner' in out or 'goroutine ' in out:
        return (out[:400],path)
    for f in (path[:-3],):
        if os.path.exists(f): os.remove(f)
    os.remove(path)
    return None
with cf.ThreadPoolExecutor(4) as ex:
    for res in ex.map(run,range(start, start + 1500)):
        if res:
            key=re.sub(r'%\w+|@\.s\d+|\d+|/\S+','N',res[0])[:220]
            found.setdefault(key,[res,0]); found[key][1]+=1
print(len(found),'verschiedene Probleme')
for k,(res,c) in list(found.items())[:25]:
    print('---',c,res[1]); print(res[0][:300])
os.remove('tests/tachys-bin')
sys.exit(1 if found else 0)
