"""Rebuild offline assets and package source, Windows x64 and browser preview.
Run verification separately before distribution; this script does not claim tests passed.
"""
import argparse, os, subprocess, sys, tempfile, zipfile
from pathlib import Path

p=Path(__file__).resolve().parent
version='0.12'
parser=argparse.ArgumentParser()
parser.add_argument('--go',default='go',help='Path to a Go >=1.22 toolchain')
parser.add_argument('--source-only',action='store_true',help='Build preview and source archive without compiling Windows')
args=parser.parse_args()
out=p.parent/'deliverables';out.mkdir(exist_ok=True)
subprocess.run([sys.executable,str(p/'build.py')],cwd=p,check=True)
subprocess.run([sys.executable,str(p/'build_preview.py')],cwd=p,check=True)
if not args.source_only:
    with tempfile.TemporaryDirectory() as temporary:
        exe=Path(temporary)/'FocusDesk.exe'
        subprocess.run([args.go,'build','-buildvcs=false','-trimpath','-ldflags=-H=windowsgui','-o',str(exe),'.'],cwd=p,env=dict(os.environ,GOOS='windows',GOARCH='amd64',CGO_ENABLED='0'),check=True)
        with zipfile.ZipFile(out/f'FocusDesk-v{version}-Windows-x64.zip','w',zipfile.ZIP_DEFLATED) as z:
            z.write(exe,'FocusDesk.exe')
            for name in ['Start-FocusDesk.cmd','Start-Team.cmd','README-fa.txt','README-en.txt','TEAM-README-fa.txt','TEAM-README-en.txt','FONT-NOTICES.txt','CHANGELOG.md','TEST-REPORT.md']:
                z.write(p/name,name)
with zipfile.ZipFile(out/f'FocusDesk-v{version}-source.zip','w',zipfile.ZIP_DEFLATED) as z:
    for f in sorted(p.rglob('*')):
        if f.is_file() and not any(part in {'__pycache__','.git','data','team-data'} for part in f.relative_to(p).parts):
            if f.suffix not in {'.exe','.sqlite','.log','.zip','.pyc'}:z.write(f,Path(f'FocusDesk-v{version}-source')/f.relative_to(p))
artifacts=[f'FocusDesk-v{version}-source.zip']+([] if args.source_only else [f'FocusDesk-v{version}-Windows-x64.zip'])
for name in artifacts:
    with zipfile.ZipFile(out/name) as z:assert z.testzip() is None
    print(out/name)
