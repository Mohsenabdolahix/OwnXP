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
out=p/'deliverables';out.mkdir(exist_ok=True)
preview=out/'OwnXP-MVP-01-preview.html'
subprocess.run([sys.executable,str(p/'build.py')],cwd=p,check=True)
subprocess.run([sys.executable,str(p/'build_preview.py')],cwd=p,check=True)
if not args.source_only:
    with tempfile.TemporaryDirectory() as temporary:
        exe=Path(temporary)/'OwnXP.exe'
        subprocess.run([args.go,'build','-buildvcs=false','-trimpath','-ldflags=-H=windowsgui','-o',str(exe),'.'],cwd=p,env=dict(os.environ,GOOS='windows',GOARCH='amd64',CGO_ENABLED='0'),check=True)
        with zipfile.ZipFile(out/f'OwnXP-v{version}-Windows-x64.zip','w',zipfile.ZIP_DEFLATED) as z:
            z.write(exe,'OwnXP.exe')
            for name in ['Start-OwnXP.cmd','Start-FocusDesk.cmd','Start-Team.cmd','README-fa.txt','README-en.txt','TEAM-README-fa.txt','TEAM-README-en.txt','FONT-NOTICES.txt','CHANGELOG.md','TEST-REPORT.md']:
                z.write(p/name,name)
            z.write(preview,'OwnXP-MVP-01-preview.html')
with zipfile.ZipFile(out/f'OwnXP-v{version}-source.zip','w',zipfile.ZIP_DEFLATED) as z:
    excluded_dirs={'__pycache__','.git','data','team-data','backups','deliverables','dist','build'}
    excluded_files={'app.html','team.html','workspace.json'}
    for f in sorted(p.rglob('*')):
        relative=f.relative_to(p)
        is_env=f.name=='.env' or (f.name.startswith('.env.') and f.name!='.env.example')
        is_private_db=f.name.endswith(('.sqlite-wal','.sqlite-shm','.db-wal','.db-shm'))
        if f.is_file() and not any(part in excluded_dirs for part in relative.parts) and f.name not in excluded_files and not is_env and not is_private_db:
            if f.suffix not in {'.exe','.sqlite','.log','.zip','.pyc'}:z.write(f,Path(f'OwnXP-v{version}-source')/relative)
artifacts=[f'OwnXP-v{version}-source.zip']+([] if args.source_only else [f'OwnXP-v{version}-Windows-x64.zip'])
for name in artifacts:
    with zipfile.ZipFile(out/name) as z:
        assert z.testzip() is None
        if name.endswith('-Windows-x64.zip'):
            expected={'OwnXP.exe','OwnXP-MVP-01-preview.html','Start-OwnXP.cmd','Start-FocusDesk.cmd','Start-Team.cmd'}
            missing=sorted(expected-set(z.namelist()))
            assert not missing, f'Missing Windows package entries: {missing}'
        if name.endswith('-source.zip'):
            unsafe=[]
            for entry in z.namelist():
                path=Path(entry)
                is_env=path.name=='.env' or (path.name.startswith('.env.') and path.name!='.env.example')
                is_private_db=path.name.endswith(('.sqlite-wal','.sqlite-shm','.db-wal','.db-shm'))
                is_private_path=any(part in {'data','team-data','backups'} for part in path.parts)
                if path.name in {'app.html','team.html','workspace.json'} or is_env or is_private_db or is_private_path:
                    unsafe.append(entry)
            assert not unsafe, f'Unsafe source archive entries: {unsafe}'
    print(out/name)
