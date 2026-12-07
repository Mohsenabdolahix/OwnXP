"""Integration tests against the real Linux SQLite backend.
Requires requests, playwright, an installed Chromium, FOCUSDESK_TEST_BINARY and FOCUSDESK_CHROMIUM.
"""
import requests,os,subprocess,tempfile,time,pathlib,json
from playwright.sync_api import sync_playwright
binary=os.environ.get('FOCUSDESK_TEST_BINARY','/tmp/focusdesk-v010-test')
chrome=os.environ.get('FOCUSDESK_CHROMIUM','/usr/bin/chromium')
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
 original=requests.get(u+'api/state').json()['data'];original_tasks=original['tasks']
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
  src=requests.get(u).text.replace('<head>','<head>'+inject,1)
  page.set_content(src);page.wait_for_selector('#nav button');assert page.locator('#nav button').count()==15
  page.evaluate('document.fonts.ready');assert page.evaluate("[...document.fonts].some(f=>f.family==='FDVazirmatn'&&f.status==='loaded')")
  views=['dashboard','tasks','projects','milestones','calendar','planner','gantt','notes','source','settings','focus','assistant','mission','connected','team']
  for theme in ['studio','midnight','orbit']:
   page.evaluate('(x)=>fdChange("theme",x)',theme)
   for v in views:
    page.evaluate('(v)=>go(v)',v);assert page.locator('#main').inner_text().strip();assert page.locator('.fd-topbar').count()==1
    assert page.locator('body').get_attribute('data-appearance')==theme
  checks.append('All 15 Persian views render in all 3 themes')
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
  page.select_option('#fd-size','18');page.select_option('#fd-density','compact');page.locator('[data-fd-control=reduceMotion]').check();page.evaluate('queue')
  assert page.evaluate("getComputedStyle(document.body).fontSize")=='18px'
  saved=requests.get(u+'api/state').json()['data'];assert saved['settings']['appearance']=={'theme':'orbit','font':'vazir','size':18,'density':'compact'};assert saved['settings']['reduceMotion'];assert saved['tasks']==original_tasks;assert page.evaluate('validBackup(data)')
  page.evaluate('init()');assert page.locator('body').get_attribute('data-density')=='compact'
  checks.append('SQLite persistence, reload, backup validation, original tasks unchanged')
  for width in [390,768,1366]:
   page.set_viewport_size({'width':width,'height':900})
   for v in ['dashboard','settings']:
    page.evaluate('(v)=>go(v)',v);assert page.evaluate('document.documentElement.scrollWidth<=innerWidth+1'),(v,width)
  checks.append('Dashboard and settings fit 390, 768 and 1366 px with largest text')
  page.set_viewport_size({'width':1500,'height':1000});page.evaluate("fdChange('size',14)");page.evaluate("fdChange('density','comfortable')");page.evaluate("go('focus')");page.evaluate('fhStart()');page.evaluate('queue');assert page.evaluate("focusState().status==='running'");page.evaluate('fhPause()');page.evaluate('queue');assert page.evaluate("focusState().status==='paused'");page.evaluate('fhReset()');page.evaluate('queue')
  page.locator('[data-fh-tune=ocean]').click();page.wait_for_timeout(150);assert page.evaluate("fhTune==='ocean'&&fhAudio.state==='running'");page.evaluate('fhStopAudio()')
  page.evaluate("fhSwitchGame('tic');auTic(4)");assert page.evaluate('auBoard.filter(Boolean).length===2')
  page.evaluate('adPalette()');page.fill('#ad-input','OFF-08');assert 'OFF-08' in page.locator('#ad-results').inner_text();page.evaluate("$('ad-palette').close()")
  checks.append('Timer start/pause/reset, ambient audio context, game, command search')
  # Language bundles are independent scripts; each gets a clean DOM/window.
  page.close();page=context.new_page();page.on('pageerror',lambda e:errors.append(str(e)));page.expose_function('testBackend',backend)
  page.set_content(src.replace('const isEnglish=location.hash==="#en"','const isEnglish=true').replace("const english=location.hash==='#en'",'const english=true'));page.wait_for_selector('#nav button');assert page.evaluate('document.documentElement.dir')=='ltr'
  for theme in ['studio','midnight','orbit']:
   page.evaluate('(x)=>fdChange("theme",x)',theme)
   for v in views:page.evaluate('(v)=>go(v)',v);assert page.locator('#main').inner_text().strip()
  checks.append('All 15 English views render in all 3 themes')
  page.close();page=context.new_page();page.on('pageerror',lambda e:errors.append(str(e)));page.expose_function('testBackend',backend);page.set_content(requests.get(t).text.replace('<head>','<head>'+inject,1));page.fill('#login',k);page.click('button[onclick="login()"]');page.wait_for_selector('#workspace:not([hidden])');assert 'Test task' in page.locator('#board input').first.input_value();page.evaluate('lang()');page.evaluate('document.fonts.ready');assert page.evaluate("[...document.fonts].some(f=>f.family==='FDVazirmatn'&&f.status==='loaded')")
  assert not errors,errors;browser.close();checks.append('Team UI login, Persian font; zero uncaught page errors')
 print(json.dumps({'passed':checks},ensure_ascii=False,indent=2))
finally:
 a.terminate();b.terminate();a.wait();b.wait()
