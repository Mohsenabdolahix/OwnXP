const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict');
const src=fs.readFileSync(__dirname+'/ownxp-modes.js','utf8');
(async()=>{
 let ready=[{id:'a',title:'Priority task',planDate:'2026-12-06'},{id:'b',title:'Today task',planDate:'2026-12-05'}];
 let focus={status:'idle',sessionId:'S1',endAt:12345,sessionTask:'a'},data={settings:{theme:'dark'},tasks:structuredClone(ready)};
 let fails=false,saved=null;
 const ctx=vm.createContext({data,L:(f,e)=>e,render(){},save:async()=>{if(fails)throw Error('test failure');saved=structuredClone(data)},focusState:()=>focus,ccReady:()=>ready,ccCurrentTask:()=>ready[0],today:()=> '2026-12-05',esc:x=>x,idarg:x=>JSON.stringify(x),view:'dashboard',document:{body:{dataset:{}},querySelector:()=>null}});
 vm.runInContext(src,ctx);const run=s=>vm.runInContext(s,ctx);const tasks=JSON.stringify(data.tasks);
 assert.equal(run('oxMode()'),'standard');await run("oxSetMode('beast')");assert.equal(saved.settings.ownxpMode,'beast');assert.match(run('oxBrief()'),/Priority task/);
 await run("oxSetMode('zen')");assert.match(run('oxBrief()'),/Today task/);assert.equal(JSON.stringify(data.tasks),tasks);
 focus.status='running';const timer=JSON.stringify(focus);assert.match(run('oxBrief()'),/Return to session/);await run("oxSetMode('beast')");assert.equal(JSON.stringify(focus),timer);
 fails=true;await run("oxSetMode('standard')");assert.equal(run('oxMode()'),'beast');await run("oxSetMode('invalid')");assert.equal(run('oxMode()'),'beast');assert.equal(data.settings.theme,'dark');assert.equal(JSON.stringify(data.tasks),tasks);
 console.log('PASS: mode default, persistence snapshot, priority/today recommendation, active timer unchanged, invalid input and failed-save rollback');
})().catch(e=>{console.error(e);process.exit(1)});
