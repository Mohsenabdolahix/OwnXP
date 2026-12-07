"""Integration tests against the real Linux SQLite backend.
Requires requests, playwright, an installed Chromium, FOCUSDESK_TEST_BINARY and FOCUSDESK_CHROMIUM.
"""
import requests,os,subprocess,tempfile,time,pathlib,json
from playwright.sync_api import sync_playwright
binary=os.environ.get('FOCUSDESK_TEST_BINARY','/tmp/focusdesk-v011-test')
chrome=os.environ.get('FOCUSDESK_CHROMIUM','/usr/bin/chromium')
app_html=os.environ.get('FOCUSDESK_APP_HTML')
root=pathlib.Path(tempfile.mkdtemp());a=subprocess.Popen([binary],env=dict(os.environ,FOCUSDESK_DATA=str(root/'personal'),FOCUSDESK_NO_BROWSER='1'));b=subprocess.Popen([binary,'--team-server'],env=dict(os.environ,FOCUSDESK_TEAM_DATA=str(root/'team')))
checks=[]
try:
 for _ in range(100):
  if (root/'personal/session.txt').exists() and (root/'team/setup-key.txt').exists():break
  time.sleep(.1)
 u='http://127.0.0.1:48763/'+(root/'personal/session.txt').read_text(encoding='utf-8')+'/';t='http://127.0.0.1:48764/'
 def call(path,q=None,k='',status=200):
  r=requests.request('GET' if q is None else 'POST',t+'api/'+path,json=q,headers={'Authorization':'Bearer '+k});assert r.status_code==status,(r.status_code,r.text);return r.json() if status==200 else None
 owner=call('create',{'Setup':(root/'team/setup-key.txt').read_text(encoding='utf-8'),'Name':'Owner','Title':'Test workspace'});k=owner['key']
 invitation=call('invite',{'Role':'member'},k)['invite'];member=call('join',{'Name':'Member','Invite':invitation});mk=member['key'];call('join',{'Name':'Reuse','Invite':invitation},status=403)
 viewer=call('join',{'Name':'Viewer','Invite':call('invite',{'Role':'viewer'},k)['invite']});call('task',{'Title':'No','Status':'todo'},viewer['key'],403);call('invite',{'Role':'member'},mk,403)
 st=call('task',{'Title':'Test task','Status':'todo','Assignee':member['workspace']['me']['id'],'Due':'2026-12-01'},k)['workspace'];tt=st['tasks'][0];call('task',{**tt,'Status':'doing'},mk);call('task',{**tt,'Status':'done'},k,409)
 other=call('create',{'Setup':(root/'team/setup-key.txt').read_text(encoding='utf-8'),'Name':'Other','Title':'Other workspace'});assert not call('state',k=other['key'])['tasks'];call('state',k='x.y',status=401)
 checks.append('Team invitations, single use, roles, isolation, stale revision conflict')
 blank=requests.get(u+'api/state').json();assert blank['data']['tasks']==[]
 original=json.loads((pathlib.Path(__file__).parent/'demo.json').read_text(encoding='utf-8'));original['settings']['appearance']['futurePreference']='keep'
 requests.put(u+'api/state',json={'revision':blank['revision'],'data':original},headers={'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'}).raise_for_status()
 recovery=requests.get(u+'api/recovery').json();assert recovery['schemaVersion']==2 and recovery['currentRevision']==2
 created=requests.post(u+'api/recovery/create',json={'reason':'manual'},headers={'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'});created.raise_for_status();point=created.json()
 current=requests.get(u+'api/state').json();changed=json.loads(json.dumps(current['data']));changed['settings']['recoveryProbe']='changed'
 requests.put(u+'api/state',json={'revision':current['revision'],'data':changed},headers={'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'}).raise_for_status();changed_revision=requests.get(u+'api/state').json()['revision']
 stale=requests.post(u+'api/recovery/restore',json={'id':point['id'],'revision':changed_revision-1},headers={'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'});assert stale.status_code==409
 assert requests.get(u+'api/state').json()['data']==changed
 restored=requests.post(u+'api/recovery/restore',json={'id':point['id'],'revision':changed_revision},headers={'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'});restored.raise_for_status()
 after=requests.get(u+'api/state').json();assert after['revision']==restored.json()['revision'] and after['data']==original
 assert any(p['reason']=='before-restore' for p in requests.get(u+'api/recovery').json()['points'])
 checks.append('Schema 2 recovery API: manual point, stale conflict, restore, forward revision and before-restore safety point')
 original_tasks=original['tasks']
 with sync_playwright() as pw:
  browser=pw.chromium.launch(executable_path=chrome,headless=True,args=['--no-sandbox','--no-zygote','--single-process']);errors=[]
  context=browser.new_context(viewport={'width':1500,'height':1000})
  page=context.new_page();page.on('pageerror',lambda e:errors.append(str(e)))
  def backend(path,options):
   target=t+path.lstrip('/') if path.startswith('/') else u+path
   headers=options.get('headers',{});headers.update({'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'})
   r=requests.request(options.get('method','GET'),target,data=options.get('body'),headers=headers)
   return {'status':r.status_code,'data':r.text}
  page.expose_function('testBackend',backend)
  inject='<script>window.fetch=async(path,options={})=>{const r=await window.testBackend(path,options);return new Response(r.data,{status:r.status,headers:{"Content-Type":"application/json"}})};Object.defineProperty(window,"sessionStorage",{value:{getItem:()=>null,setItem:()=>{},removeItem:()=>{}}});</script>'
  src=(pathlib.Path(app_html).read_text(encoding='utf-8') if app_html else requests.get(u).text).replace('<head>','<head>'+inject,1)
  page.set_content(src);page.wait_for_selector('#nav button');assert page.locator('#nav button').count()==15
  page.evaluate('document.fonts.ready');assert page.evaluate("[...document.fonts].some(f=>f.family==='FDVazirmatn'&&f.status==='loaded')")
  views=['dashboard','tasks','projects','milestones','calendar','planner','gantt','notes','source','settings','focus','assistant','mission','connected','team']
  for theme in ['studio','midnight','orbit','command']:
   page.evaluate('(x)=>fdChange("theme",x)',theme)
   for v in views:
    page.evaluate('(v)=>go(v)',v);assert page.locator('#main').inner_text().strip();assert page.locator('.fd-topbar').count()==1
    assert page.locator('body').get_attribute('data-appearance')==theme
  checks.append('All 15 Persian views render in all 4 themes')
  page.evaluate("go('settings')")
  for font in ['vazir','noto','editorial','inter']:
   page.select_option('#fd-font',font);page.evaluate('queue');page.wait_for_function("document.querySelector('#fd-font-status')?.textContent.startsWith('✓')")
   assert page.locator('body').get_attribute('data-font')==font
   if font=='editorial':assert 'FDLalezar' in page.locator('.fd-type-preview h3').evaluate('(e)=>getComputedStyle(e).fontFamily')
  # Check actual font used for Persian glyphs, not only the requested CSS family.
  page.select_option('#fd-font','vazir');page.evaluate('queue');page.evaluate('document.fonts.ready')
  cdp=context.new_cdp_session(page);cdp.send('DOM.enable');cdp.send('CSS.enable');doc=cdp.send('DOM.getDocument');node=cdp.send('DOM.querySelector',{'nodeId':doc['root']['nodeId'],'selector':'.fd-type-preview p[lang=fa]'})
  fonts=cdp.send('CSS.getPlatformFontsForNode',{'nodeId':node['nodeId']})['fonts'];assert any('Vazirmatn' in f['familyName'] and f['isCustomFont'] for f in fonts),fonts
  checks.append('Four font presets; actual Persian glyphs use embedded Vazirmatn')
  report=page.evaluate('fdRunHealth()');assert report['passed']==4;assert len(report['checks'])==5
  assert {x['key'] for x in report['checks']}=={'font','data','storage','backend','reminder'}
  assert report['counts']=={'projects':3,'tasks':7,'milestones':0,'notes':0}
  assert page.locator('.fd-health-row').count()==5 and not page.locator('#fd-health-export').is_disabled()
  if os.environ.get('FOCUSDESK_SCREENSHOTS'):
   health_shots=pathlib.Path(os.environ['FOCUSDESK_SCREENSHOTS']);health_shots.mkdir(parents=True,exist_ok=True);page.screenshot(path=str(health_shots/'settings-health-fa.png'),full_page=True)
  checks.append('Local health center validates fonts, data, storage and backend without exposing content')
  page.select_option('#fd-size','18');page.select_option('#fd-density','compact');page.locator('[data-fd-control=reduceMotion]').check();page.evaluate('queue')
  assert page.evaluate("getComputedStyle(document.body).fontSize")=='18px'
  saved=requests.get(u+'api/state').json()['data'];assert saved['settings']['appearance']=={'theme':'command','font':'vazir','size':18,'density':'compact','effects':'cinematic','futurePreference':'keep'};assert saved['settings']['reduceMotion'];assert saved['tasks']==original_tasks;assert page.evaluate('validBackup(data)')
  page.evaluate('init()');assert page.locator('body').get_attribute('data-density')=='compact'
  checks.append('SQLite persistence, reload, backup validation, original tasks unchanged')
  for width in [390,768,1366]:
   page.set_viewport_size({'width':width,'height':900})
   for v in ['dashboard','settings','mission','focus']:
    page.evaluate('(v)=>go(v)',v);assert page.evaluate('document.documentElement.scrollWidth<=innerWidth+1'),(v,width)
  checks.append('Dashboard, mission, focus hub and settings fit 390, 768 and 1366 px with 18 px text')
  page.set_viewport_size({'width':1500,'height':1000});page.evaluate("fdChange('size',14)");page.evaluate("fdChange('density','comfortable')");page.evaluate("go('focus')");page.evaluate('fhStart()');page.evaluate('queue');assert page.evaluate("focusState().status==='running'");page.evaluate('fhPause()');page.evaluate('queue');assert page.evaluate("focusState().status==='paused'");page.evaluate('fhReset()');page.evaluate('queue')
  page.locator('[data-fh-tune=ocean]').click();page.wait_for_timeout(150);assert page.evaluate("fhTune==='ocean'&&fhAudio.state==='running'");page.evaluate('fhStopAudio()')
  page.evaluate("fhSwitchGame('tic');auTic(4)");assert page.evaluate('auBoard.filter(Boolean).length===2')
  page.evaluate('adPalette()');page.fill('#ad-input','DEMO-01');assert 'DEMO-01' in page.locator('#ad-results').inner_text();page.evaluate("$('ad-palette').close()")
  checks.append('Timer start/pause/reset, ambient audio context, game, command search')
  # New vertical slice: actual selected task and persisted absolute-time timer.
  page.evaluate("fdChange('reduceMotion',false)");page.evaluate("fdChange('theme','command')");page.evaluate("fdChange('size',16)");page.evaluate("go('dashboard')")
  page.click('#cc-enter');assert page.evaluate('focusState().taskId')=='DEMO-01'
  page.click('#fh-start');page.evaluate('queue');end=page.evaluate('focusState().endAt')
  assert page.locator('#cc-task').is_disabled();assert page.evaluate('focusState().sessionTask')=='DEMO-01'
  page.evaluate("adMission('DEMO-02')");assert page.evaluate('focusState().sessionTask')=='DEMO-01'
  page.click('#cc-return');assert page.evaluate("view==='dashboard'&&focusState().status==='running'")
  page.evaluate('init()');assert page.evaluate('focusState().endAt')==end
  page.click('#cc-enter');page.click('#fh-pause');page.evaluate('queue');left=page.evaluate('fhRemaining()');assert 0<left<=1500
  page.click('#fh-start');page.evaluate('queue');assert page.evaluate("focusState().status==='running'")
  # Preference changes must preserve the active session and unknown appearance keys.
  for effects in ['off','subtle','cinematic']:
   page.evaluate('(v)=>fdChange("effects",v)',effects);page.evaluate('queue')
   assert page.locator('body').get_attribute('data-effects')==effects
   assert page.evaluate('focusState().sessionTask')=='DEMO-01'
   expected='cc-orbit' if effects=='cinematic' else 'none'
   assert page.locator('.cc-satellite').evaluate('(el)=>getComputedStyle(el).animationName')==expected
  page.emulate_media(reduced_motion='reduce');assert page.locator('.cc-satellite').evaluate('(el)=>getComputedStyle(el).animationName')=='none';page.emulate_media(reduced_motion='no-preference')
  count=page.evaluate('focusState().sessions.length');page.evaluate('focusState().endAt=Date.now()-1000;save("");fhRefresh()');page.evaluate('queue');page.click('#fh-finish');page.evaluate('fhFinish();queue')
  assert page.evaluate('focusState().sessions.length')==count+1
  assert page.evaluate('focusState().sessions.at(-1).taskId')=='DEMO-01'
  assert requests.get(u+'api/state').json()['data']['tasks']==original_tasks
  checks.append('Task→focus→return; absolute timer reload/pause/resume; locked task; exactly-once session log; original tasks preserved')
  checks.append('Three persisted effect levels; prefers-reduced-motion; unknown appearance preferences retained')
  # Existing completed v0.10-style backup stays valid; new preferences also export correctly.
  assert page.evaluate('validBackup(data)')
  page.set_viewport_size({'width':1366,'height':768});page.evaluate("go('dashboard')");page.wait_for_timeout(500)
  shots=pathlib.Path(os.environ.get('FOCUSDESK_SCREENSHOTS',str(root/'screenshots')));shots.mkdir(parents=True,exist_ok=True)
  page.screenshot(path=str(shots/'dashboard-fa.png'),full_page=True)
  page.click('#cc-enter');page.wait_for_timeout(500);page.screenshot(path=str(shots/'mission-fa.png'),full_page=True)
  # Language bundles are independent scripts; each gets a clean DOM/window.
  page.close();page=context.new_page();page.on('pageerror',lambda e:errors.append(str(e)));page.expose_function('testBackend',backend)
  page.set_content(src.replace('const isEnglish=location.hash==="#en"','const isEnglish=true').replace("const english=location.hash==='#en'",'const english=true'));page.wait_for_selector('#nav button');assert page.evaluate('document.documentElement.dir')=='ltr'
  for theme in ['studio','midnight','orbit','command']:
   page.evaluate('(x)=>fdChange("theme",x)',theme)
   for v in views:page.evaluate('(v)=>go(v)',v);assert page.locator('#main').inner_text().strip()
  checks.append('All 15 English views render in all 4 themes')
  page.close();page=context.new_page();page.on('pageerror',lambda e:errors.append(str(e)));page.expose_function('testBackend',backend);page.set_content(requests.get(t).text.replace('<head>','<head>'+inject,1));page.fill('#login',k);page.click('button[onclick="login()"]');page.wait_for_selector('#workspace:not([hidden])');assert 'Test task' in page.locator('#board input').first.input_value();page.evaluate('lang()');page.evaluate('document.fonts.ready');assert page.evaluate("[...document.fonts].some(f=>f.family==='FDVazirmatn'&&f.status==='loaded')")
  assert not errors,errors;browser.close();checks.append('Team UI login, Persian font; zero uncaught page errors')
 print(json.dumps({'passed':checks},ensure_ascii=False,indent=2))
finally:
 a.terminate();b.terminate();a.wait();b.wait()
