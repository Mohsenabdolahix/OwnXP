/**
 * Real Chromium smoke for the compiled OwnXP HTTP entry point.
 * Only the empty synthetic seed, temporary SQLite directory and browser profile.
 * No webdriver dependency, injected fetch replacement, public bind, or real workspace.
 */
'use strict';
const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {mkdtemp, mkdir, readFile, rm} = require('node:fs/promises');
const {tmpdir} = require('node:os');
const path = require('node:path');
const net = require('node:net');
const {randomBytes} = require('node:crypto');

const sleep = ms => new Promise(r => setTimeout(r, ms));
async function poll(label, fn, timeout=15_000) {
  const until = Date.now() + timeout;
  while (Date.now() < until) {
    try { const result = await fn(); if (result) return result; } catch {}
    await sleep(100);
  }
  throw new Error('Timed out: '+label);
}
async function unusedPort() {
  const listener = net.createServer();
  await new Promise((resolve,reject) => listener.once('error',reject).listen(0,'127.0.0.1',resolve));
  const port = listener.address().port;
  await new Promise(resolve => listener.close(resolve));
  return port;
}
function cleanEnv() {
  return Object.fromEntries(Object.entries(process.env).filter(([k]) =>
    !/^(OWNXP_|FOCUSDESK_|PORT$)/i.test(k)));
}
async function stopChild(child) {
  if (!child || child.exitCode !== null || child.signalCode !== null) return;
  const exited = new Promise(resolve => child.once('exit', resolve));
  child.kill('SIGTERM');
  await Promise.race([exited, sleep(1500)]);
  if (child.exitCode === null && child.signalCode === null) {
    child.kill('SIGKILL');
    await Promise.race([exited, sleep(1500)]);
  }
}
function cdp(wsURL) {
  return new Promise((resolve,reject) => {
    const socket = new WebSocket(wsURL);
    const pending = new Map(), handlers = new Map();
    let id = 0;
    socket.addEventListener('error', () => reject(new Error('Could not open Chromium DevTools')));
    socket.addEventListener('message', message => {
      const p = JSON.parse(message.data);
      if (p.id) {
        const target = pending.get(p.id);
        if (!target) return;
        pending.delete(p.id); clearTimeout(target.timer);
        if (p.error) target.reject(new Error('CDP '+target.method+' failed: '+p.error.code));
        else target.resolve(p.result);
      } else if (p.method) {
        for (const f of handlers.get(p.method)||[]) f(p.params||{});
      }
    });
    socket.addEventListener('close', () => {
      for (const target of pending.values()) {
        clearTimeout(target.timer); target.reject(new Error('DevTools connection closed'));
      }
      pending.clear();
    });
    socket.addEventListener('open', () => resolve({
      send(method, params={}) {
        const n = ++id;
        return new Promise((resolve,reject) => {
          const timer = setTimeout(() => {
            pending.delete(n); reject(new Error('CDP timed out: '+method));
          }, 12_000);
          pending.set(n,{resolve,reject,timer,method});
          socket.send(JSON.stringify({id:n,method,params}));
        });
      },
      on(method,fn) { handlers.set(method,[...(handlers.get(method)||[]),fn]); },
      close() { socket.close(); }
    }));
  });
}
async function main() {
  const [binaryArg, chrome] = process.argv.slice(2);
  assert(binaryArg && chrome, 'Usage: node test_browser_runtime.cjs <compiled binary> <Chrome executable>');
  const binary = path.resolve(binaryArg);
  const temp = await mkdtemp(path.join(tmpdir(),'ownxp-browser-qa-'));
  let backend, browser, api;
  try {
    const workspace = path.join(temp,'workspace');
    const profile = path.join(temp,'browser-profile');
    await mkdir(workspace);
    const port = await unusedPort();
    const host = '127.0.0.1:'+port, origin='http://'+host;
    const session = randomBytes(24).toString('hex');
    const base = origin+'/'+session+'/';
    const headers = {'X-FocusDesk':'1', Origin: origin};
    const env={...cleanEnv(), OWNXP_ADDR:host,OWNXP_ALLOWED_HOSTS:host,OWNXP_ORIGIN:origin,
      OWNXP_DATA:workspace,OWNXP_SESSION_KEY:session,OWNXP_NO_BROWSER:'1'};
    backend=spawn(binary,[],{cwd:workspace,env,stdio:'ignore'});
    const backendState=async()=>{
      const r=await fetch(base+'api/state',{headers});
      assert.equal(r.status,200,'state API status');
      return r.json();
    };
    const seed=await poll('disposable compiled runtime',async()=>{
      const r=await fetch(origin+'/healthz');
      return r.ok ? backendState() : false;
    });
    assert.deepEqual(seed.data.tasks,[],'test runtime is empty, not a real workspace');
    browser=spawn(chrome,['--headless=new','--no-sandbox','--disable-dev-shm-usage',
      '--disable-background-networking','--disable-component-update','--no-first-run',
      '--no-default-browser-check','--disable-sync',
      '--remote-debugging-address=127.0.0.1','--remote-debugging-port=0',
      '--user-data-dir='+profile, 'about:blank'],{stdio:'ignore',env:cleanEnv()});
    const debugPort=await poll('Chromium DevToolsActivePort',async()=>{
      const [p]=String(await readFile(path.join(profile,'DevToolsActivePort'))).split('\n');
      return /^\d+$/.test(p)?p:false;
    });
    const target=await poll('Chromium page target',async()=>{
      const r=await fetch('http://127.0.0.1:'+debugPort+'/json/list');
      return (await r.json()).find(x=>x.type==='page'&&x.webSocketDebuggerUrl);
    });
    api=await cdp(target.webSocketDebuggerUrl);
    const exceptions=[], foreign=[], interceptErrors=[], localRequests=[];
    const originOf=url=>{try{return new URL(url).origin}catch{return ''}};
    api.on('Runtime.exceptionThrown',()=>exceptions.push('uncaught runtime exception'));
    api.on('Network.requestWillBeSent', e=>{
      const url=e.request.url;
      if (/^https?:/i.test(url)) {
        if (originOf(url)===origin) localRequests.push(e.request.method);
        else foreign.push(originOf(url));
      }
    });
    api.on('Fetch.requestPaused', e=>{
      const allowed=originOf(e.request.url)===origin;
      api.send(allowed?'Fetch.continueRequest':'Fetch.failRequest',allowed?
        {requestId:e.requestId}:{requestId:e.requestId,errorReason:'BlockedByClient'})
        .catch(()=>interceptErrors.push('interception failed'));
    });
    api.on('Page.javascriptDialogOpening',()=>{api.send('Page.handleJavaScriptDialog',{accept:false}).catch(()=>{});});
    await api.send('Page.enable'); await api.send('Runtime.enable'); await api.send('Network.enable');
    await api.send('Fetch.enable',{patterns:[{urlPattern:'http://*'},{urlPattern:'https://*'}]});
    async function evaluate(expression) {
      const r=await api.send('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});
      if(r.exceptionDetails)throw new Error('Browser expression failed');
      return r.result.value;
    }
    async function viewport(width,height) {
      await api.send('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});
      await poll('viewport '+width,async()=>await evaluate('innerWidth')===width);
    }
    async function ready(lang) {
      await poll('ownxp '+lang+' ready',()=>evaluate(
        'document.documentElement.lang==='+JSON.stringify(lang)+' && !!document.querySelector("#cc-enter") && !!document.querySelector(".ox-modebar") && !!document.querySelector("#nav button[aria-current]")'));
    }
    async function click(selector) {
      const point=await poll('clickable '+selector,()=>evaluate(
        '(()=>{const e=document.querySelector('+JSON.stringify(selector)+'); if(!e||e.disabled||e.hidden||!e.getClientRects().length)return null; e.scrollIntoView({block:"center",inline:"center"}); const r=e.getBoundingClientRect();const x=r.left+r.width/2,y=r.top+r.height/2;return x>=0&&x<innerWidth&&y>=0&&y<innerHeight?{x,y}:null})()'));
      await api.send('Input.dispatchMouseEvent',{type:'mousePressed',...point,button:'left',clickCount:1});
      await api.send('Input.dispatchMouseEvent',{type:'mouseReleased',...point,button:'left',clickCount:1});
    }
    async function nav(name) {
      await click('#nav button[onclick="go(\''+name+'\')"]');
      await poll('navigate '+name,()=>evaluate('document.body.dataset.view==='+JSON.stringify(name)+' && !!document.querySelector(".fd-topbar")'));
      assert.equal(await evaluate('document.querySelectorAll(".fd-topbar").length'),1,'duplicated topbar');
      await fits(name);
    }
    async function fits(name) {
      const d=await evaluate('({width:innerWidth,scroll:document.documentElement.scrollWidth})');
      assert(d.scroll<=d.width+1, name+' layout overflows viewport '+d.width+' (scroll '+d.scroll+')');
    }
    async function stateIs(label,predicate) {
      return poll(label,async()=>{const s=await backendState();return predicate(s.data)?s:false;});
    }
    async function modeTo(mode) {
      await click('[data-ox-mode="'+mode+'"]');
      await stateIs('persist mode '+mode,d=>d.settings.ownxpMode===mode);
      await poll('mode selected '+mode,()=>evaluate(
        'document.body.dataset.oxExperience==='+JSON.stringify(mode)+' && document.querySelector('+JSON.stringify('[data-ox-mode="'+mode+'"]')+').getAttribute("aria-pressed")==="true" && !document.querySelector('+JSON.stringify('[data-ox-mode="'+mode+'"]')+').disabled'));
    }
    await viewport(1366,900);
    await api.send('Page.navigate',{url:base});
    await ready('fa');
    assert.equal(await evaluate('document.documentElement.dir'),'rtl');
    assert.equal(await evaluate('document.body.dataset.oxExperience'),'standard');
    await fits('FA dashboard 1366px');
    await modeTo('beast');
    assert.equal(await evaluate('!!document.querySelector(".ox-brief")'),true,'Beast brief not rendered');
    await nav('mission');
    await click('#fh-start');
    const running=await stateIs('running timer persisted',d=>d.focus?.status==='running'&&d.focus.endAt>Date.now());
    assert(running.data.focus.sessionId,'no persisted session id');
    await nav('dashboard');
    assert.equal(await evaluate('document.body.dataset.session'),'running');
    await viewport(390,844);
    await fits('FA dashboard 390px');
    await modeTo('zen');
    const zen=await backendState();
    assert.equal(zen.data.focus.endAt,running.data.focus.endAt,'mode switch altered absolute timer');
    assert.equal(zen.data.focus.sessionId,running.data.focus.sessionId,'mode switch altered session id');
    await nav('mission');
    assert.equal(await evaluate('document.body.dataset.session'),'running');
    console.log('PASS: FA RTL desktop/mobile navigation, Beast/Zen controls, absolute timer unaffected by view and mode changes');

    await nav('dashboard');
    await click('.lang-toggle');
    await ready('en');
    assert.equal(await evaluate('document.documentElement.dir'),'ltr');
    assert.equal(await evaluate('document.body.dataset.oxExperience'),'zen');
    assert.equal(await evaluate('document.body.dataset.session'),'running');
    assert.equal((await backendState()).data.focus.endAt,running.data.focus.endAt);
    await fits('EN dashboard 390px');
    await nav('mission');
    await click('#fh-pause');
    const paused=await stateIs('paused timer persisted',d=>d.focus?.status==='paused'&&d.focus.remaining>0);
    assert.equal(paused.data.focus.sessionId,running.data.focus.sessionId);
    await api.send('Page.reload');
    await ready('en');
    assert.equal(await evaluate('document.body.dataset.session'),'paused');
    await nav('mission');
    await click('button[onclick="fhReset()"]');
    const reset=await stateIs('reset persisted',d=>d.focus?.status==='idle'&&d.focus.sessionId===''&&d.focus.endAt===0);
    assert.deepEqual(reset.data.tasks,seed.data.tasks,'unexpected task mutation');
    assert.deepEqual(reset.data.focus.sessions,[],'reset must not log a completed focus session');
    await viewport(1366,900);
    await nav('dashboard');
    console.log('PASS: actual language-switch navigation, English LTR, session survived reload, pause/reset persisted without changing tasks or session history');

    await nav('settings');
    await poll('embedded font loaded',()=>evaluate(
      'document.fonts.ready.then(()=>[...document.fonts].some(f=>f.family==="FDVazirmatn"&&f.status==="loaded"))'));
    await api.send('DOM.enable'); await api.send('CSS.enable');
    const dom=await api.send('DOM.getDocument');
    const node=await api.send('DOM.querySelector',{nodeId:dom.root.nodeId,selector:'.fd-type-preview p[lang="fa"]'});
    assert(node.nodeId,'Persian font sample missing');
    const used=await api.send('CSS.getPlatformFontsForNode',{nodeId:node.nodeId});
    assert(used.fonts.some(f=>f.isCustomFont&&/Vazirmatn/i.test(f.familyName)&&f.glyphCount>0),
      'Persian sample did not use embedded Vazirmatn glyphs');
    assert(localRequests.length>0,'browser never contacted compiled local runtime');
    assert.deepEqual(foreign,[],'page attempted an off-origin HTTP request');
    assert.deepEqual(exceptions,[],'uncaught page exception');
    assert.deepEqual(interceptErrors,[],'failed request interception');
    console.log('PASS: embedded Persian font glyphs verified, zero page off-origin HTTP requests, zero uncaught page exceptions');
    const done=await fetch(base+'api/stop',{method:'POST',headers});
    assert.equal(done.status,200);
    console.log('PASS: real Chromium on compiled loopback app; disposable browser profile and synthetic workspace');
  } finally {
    if(api){await api.send('Browser.close').catch(()=>{});api.close();}
    await stopChild(browser);
    await stopChild(backend);
    await rm(temp,{force:true,recursive:true});
  }
}
main().catch(e=>{console.error(e?.message||'browser smoke failed');process.exitCode=1;});
