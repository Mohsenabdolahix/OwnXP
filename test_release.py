"""Release checks: real SQLite upgrade/restart and standalone offline preview.
Requires FOCUSDESK_TEST_BINARY, FOCUSDESK_PREVIOUS_BINARY and FOCUSDESK_CHROMIUM.
All database writes use an isolated temporary directory.
"""
import os, json, time, subprocess, tempfile
from pathlib import Path
import requests
from playwright.sync_api import sync_playwright

root=Path(tempfile.mkdtemp(prefix='focusdesk-release-'))
project=Path(__file__).resolve().parent
current=os.environ['FOCUSDESK_TEST_BINARY']
previous=os.environ['FOCUSDESK_PREVIOUS_BINARY']
chrome=os.environ['FOCUSDESK_CHROMIUM']
env=dict(os.environ,FOCUSDESK_DATA=str(root/'data'),FOCUSDESK_NO_BROWSER='1')
proc=None
def start(binary):
    global proc
    token=root/'data/session.txt'
    token.unlink(missing_ok=True)
    proc=subprocess.Popen([binary],env=env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    for _ in range(100):
        if token.exists():
            url='http://127.0.0.1:48763/'+token.read_text(encoding='utf-8')+'/'
            try:
                if requests.get(url+'api/state',timeout=1).ok:return url
            except requests.RequestException:pass
        time.sleep(.1)
    raise RuntimeError('Backend startup failed')
def stop():
    global proc
    if proc:
        proc.terminate();proc.wait(timeout=10);proc=None
def put(url,state):
    r=requests.put(url+'api/state',json=state,headers={'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'});r.raise_for_status()

try:
    url=start(previous);old_state=requests.get(url+'api/state').json();old=old_state['data']
    if not old['tasks']:
        old=json.loads((project/'demo.json').read_text(encoding='utf-8'))
        put(url,{'revision':old_state['revision'],'data':old})
    stop()
    url=start(current);state=requests.get(url+'api/state').json();assert state['data']==old
    recovery=requests.get(url+'api/recovery').json();assert recovery['schemaVersion']==2
    migration_points=[p for p in recovery['points'] if p['reason']=='pre-migration-v2'];assert migration_points and migration_points[0]['revision']==state['revision']
    state['data']['settings']['appearance']={'theme':'command','font':'vazir','size':16,'effects':'subtle','density':'comfortable'}
    state['data']['focus']={'phase':'work','status':'running','taskId':old['tasks'][0]['id'],'sessionTask':old['tasks'][0]['id'],'endAt':int(time.time()*1000)+120000,'remaining':120,'total':120,'sessionId':'RESTART-CHECK','startedAt':'2026-11-28T00:00:00Z','durations':{'work':25,'short':5,'long':15},'sessions':[]}
    put(url,state);expected=state['data'];stop();url=start(current)
    assert requests.get(url+'api/state').json()['data']==expected
    stop()
    print('PASS: previous SQLite opened unchanged; Schema 2 migration point exists; appearance and absolute timer survive backend restart')
    with sync_playwright() as pw:
        browser=pw.chromium.launch(executable_path=chrome,headless=True,args=['--no-sandbox','--no-zygote','--single-process'])
        context=browser.new_context(viewport={'width':1366,'height':768})
        page=context.new_page()
        errors=[];network=[]
        page.on('pageerror',lambda e:errors.append(str(e)))
        page.on('request',lambda r:network.append(r.url) if r.url.startswith(('https:','http:')) else None)
        preview=Path(os.environ.get('FOCUSDESK_PREVIEW_HTML',project/'deliverables/OwnXP-MVP-01-preview.html')).resolve()
        page.goto(preview.as_uri());page.wait_for_selector('#cc-enter');page.evaluate('document.fonts.ready')
        page.evaluate("fdChange('effects','subtle');fdChange('theme','studio');go('mission')")
        page.select_option('#cc-task','DEMO-02');page.click('#fh-start')
        end=page.evaluate('focusState().endAt');page.reload();page.wait_for_selector('#cc-enter')
        assert page.evaluate('focusState().endAt')==end
        assert page.locator('body').get_attribute('data-effects')=='subtle'
        assert page.locator('body').get_attribute('data-appearance')=='studio'
        assert not errors,errors
        assert not network,network
        page.close()
        # Blank workspace is valid in every module, in both language bundles.
        for lang in ['fa','en']:
            page=context.new_page()
            page.on('pageerror',lambda e:errors.append(str(e)))
            page.goto(preview.as_uri()+('#en' if lang=='en' else ''));page.wait_for_selector('#cc-enter')
            page.evaluate('(x)=>{data=x;render()}',json.loads((project/'seed.json').read_text(encoding='utf-8')))
            for view in ['dashboard','tasks','projects','milestones','calendar','planner','gantt','notes','source','settings','focus','assistant','mission','connected','team']:
                page.evaluate('(v)=>go(v)',view)
                assert page.locator('#main').inner_text().strip(),(lang,view)
            page.close()
        assert not errors,errors
        browser.close()
    print('PASS: standalone file preview reload persists session/theme/effects; zero HTTP requests; 30 blank module/language states')
finally:stop()
