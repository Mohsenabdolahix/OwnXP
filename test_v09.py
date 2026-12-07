import requests,os,subprocess,tempfile,time,pathlib
from playwright.sync_api import sync_playwright
p=pathlib.Path(tempfile.mkdtemp()); a=subprocess.Popen(['/tmp/focusdesk-v09-test'],env=dict(os.environ,FOCUSDESK_DATA=str(p/'personal'),FOCUSDESK_NO_BROWSER='1')); b=subprocess.Popen(['/tmp/focusdesk-v09-test','--team-server'],env=dict(os.environ,FOCUSDESK_TEAM_DATA=str(p/'team')))
try:
 for _ in range(100):
  if (p/'personal/session.txt').exists() and (p/'team/setup-key.txt').exists():break
  time.sleep(.1)
 u='http://127.0.0.1:48763/'+(p/'personal/session.txt').read_text(encoding='utf-8')+'/'; t='http://127.0.0.1:48764/'
 def call(path,q=None,k='',status=200):
  r=requests.request('GET' if q is None else 'POST',t+'api/'+path,json=q,headers={'Authorization':'Bearer '+k});assert r.status_code==status,(r.status_code,r.text);return r.json() if status==200 else None
 owner=call('create',{'Setup':(p/'team/setup-key.txt').read_text(encoding='utf-8'),'Name':'Owner','Title':'Railway pilot'}); k=owner['key']; invite=call('invite',{'Role':'member'},k)['invite']; member=call('join',{'Name':'Operations','Invite':invite}); mk=member['key'];call('join',{'Name':'Reuse','Invite':invite},status=403)
 viewer=call('join',{'Name':'Viewer','Invite':call('invite',{'Role':'viewer'},k)['invite']});vk=viewer['key'];call('task',{'Title':'Nope','Status':'todo'},vk,403);call('invite',{'Role':'member'},mk,403)
 s=call('task',{'Title':'Campaign review','Status':'todo','Assignee':member['workspace']['me']['id'],'Due':'2026-12-01'},k)['workspace'];task=s['tasks'][0]; call('task',{**task,'Status':'doing'},mk);call('task',{**task,'Status':'done'},k,409);call('state',k='x.y',status=401)
 other=call('create',{'Setup':(p/'team/setup-key.txt').read_text(encoding='utf-8'),'Name':'Other','Title':'Private other team'});assert not call('state',k=other['key'])['tasks']; call('state',k=other['workspace']['id']+'.'+k.split('.')[1],status=401)
 with sync_playwright() as pw:
  browser=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);errors=[];page=browser.new_page(viewport={'width':1500,'height':1000});page.on('pageerror',lambda e:errors.append(str(e)))
  def backend(path,options):
   target=t+path.lstrip('/') if path.startswith('/') else u+path
   headers=options.get('headers',{});headers.update({'Origin':'http://127.0.0.1:48763','X-FocusDesk':'1'})
   r=requests.request(options.get('method','GET'),target,data=options.get('body'),headers=headers);return {'status':r.status_code,'data':r.text}
  page.expose_function('testBackend',backend)
  inject='<script>window.fetch=async(path,options={})=>{const r=await window.testBackend(path,options);return new Response(r.data,{status:r.status,headers:{"Content-Type":"application/json"}})};Object.defineProperty(window,"sessionStorage",{value:{getItem:()=>null,setItem:()=>{},removeItem:()=>{}}});</script>'
  src=requests.get(u).text.replace('<head>','<head>'+inject,1)
  page.set_content(src);page.wait_for_selector('#nav button',timeout=10000);assert page.locator('#nav button').count()==15
  for v in ['dashboard','tasks','projects','milestones','calendar','planner','gantt','notes','source','settings','focus','assistant','mission','connected','team']:page.evaluate('(v)=>go(v)',v);assert page.locator('#main').inner_text().strip()
  page.evaluate("go('dashboard')");page.evaluate('document.fonts.ready');assert page.evaluate("document.fonts.check('14px FocusPersian','سلام')");assert page.evaluate("[...document.fonts].some(f=>f.family==='FocusPersian'&&f.status==='loaded')");page.screenshot(path='/mnt/data/FocusDesk-v0.9-dashboard.png')
  page.evaluate("go('focus')");page.locator('[data-fh-tune=ocean]').click();page.wait_for_timeout(250);assert page.evaluate("fhTune==='ocean'&&fhAudio.state==='running'");page.evaluate('fhStopAudio()');page.evaluate("fhSwitchGame('tic');auTic(4)");assert page.evaluate('auBoard.filter(Boolean).length===2');page.evaluate("fhSwitchGame('simon');auSimon(true)");page.wait_for_timeout(1100);page.evaluate('auSimonPick(auSeq[0])');assert page.evaluate('auAt===1');page.screenshot(path='/mnt/data/FocusDesk-v0.9-focus.png');assert page.evaluate("task('OFF-08').checklist.filter(c=>c.done).length")==1
  page.evaluate('auMotion()');assert page.locator('body').evaluate("e=>e.classList.contains('reduced-motion')");page.close();page=browser.new_page(viewport={'width':1500,'height':1000});page.on('pageerror',lambda e:errors.append(str(e)));page.expose_function('testBackend',backend);page.set_content(src.replace('const isEnglish=location.hash==="#en"','const isEnglish=true').replace("const english=location.hash==='#en'",'const english=true'));page.wait_for_selector('#nav button');assert page.evaluate('document.documentElement.lang')=='en';page.evaluate('document.fonts.ready');assert page.evaluate("[...document.fonts].some(f=>f.family==='FocusLatin'&&f.status==='loaded')");page.evaluate("go('team')")
  page.close();page=browser.new_page(viewport={'width':1500,'height':1000});page.on('pageerror',lambda e:errors.append(str(e)));page.expose_function('testBackend',backend);page.set_content(requests.get(t).text.replace('<head>','<head>'+inject,1));page.fill('#login',k);page.click('button[onclick="login()"]');page.wait_for_selector('#workspace:not([hidden])');assert 'Campaign review' in page.locator('#board input').first.input_value();page.screenshot(path='/mnt/data/FocusDesk-v0.9-team.png');assert not errors,errors;browser.close()
 print('PASS: 15 modules, embedded fonts loaded, audio + games, motion toggle, team invitation, RBAC, isolation, conflict, UI')
finally:
 a.terminate();b.terminate();a.wait();b.wait()
