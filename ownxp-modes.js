// OwnXP MVP increment 01 — additive experience modes, independent of task/timer data.
const oxModes=['standard','beast','zen'];
function oxMode(){const v=data.settings?.ownxpMode;return oxModes.includes(v)?v:'standard';}
function oxModeName(k){return {standard:L('عادی','Standard'),beast:'Beast',zen:'Zen'}[k];}
let oxSaving=false;
async function oxSetMode(k){
 if(!oxModes.includes(k)||k===oxMode()||oxSaving)return;
 const s=data.settings??={},had=Object.hasOwn(s,'ownxpMode'),old=s.ownxpMode;
 oxSaving=true;s.ownxpMode=k;render();
 try{await save(L('حالت تجربه ذخیره شد','Experience mode saved'));}
 catch{if(had)s.ownxpMode=old;else delete s.ownxpMode;}
 finally{oxSaving=false;render();document.querySelector('[data-ox-mode="'+oxMode()+'"]')?.focus({preventScroll:true});}
}
function oxModeBar(){return `<div class="ox-modebar" role="group" aria-label="${L('حالت تجربه','Experience mode')}"><span class="ox-mode-label">MODE</span>${oxModes.map(k=>`<button type="button" class="ox-mode-btn" data-ox-mode="${k}" aria-pressed="${oxMode()===k}" ${oxSaving?'disabled':''} onclick="oxSetMode('${k}')">${oxModeName(k)}</button>`).join('')}</div>`;}
function oxBrief(){
 const k=oxMode();if(k==='standard')return '';
 const f=focusState(),active=f.status!=='idle',ready=ccReady();
 // In Beast, preserve the existing ranked queue. Zen prefers a planned task today.
 const t=active?ccCurrentTask():(k==='zen'?(ready.find(x=>x.planDate===today())||ready[0]):ready[0]);
 const action=active?"go('mission')":t?`adMission(${idarg(t.id)})`:"go('mission')";
 return `<section class="ox-brief" aria-label="${L('قدم پیشنهادی','Suggested next action')}"><div><div class="ox-kicker">OWNXP / ${k==='beast'?'BEAST':'ZEN'} MODE</div><h2>${k==='beast'?L('یک مأموریت. تمام تمرکز.','One mission. Full focus.'):L('آرام، یک قدم در هر لحظه.','One calm step at a time.')}</h2><p>${active?L('جلسه فعلی حفظ شده است.','Your current session is preserved.'):k==='beast'?L('پیشنهاد از صف اولویت‌های آماده اجراست.','Suggested from your ranked, ready tasks.'):L('در صورت امکان، اول یک کار برنامه‌ریزی‌شده امروز.','Prefer a ready task already planned for today.')}</p><strong class="ox-target">${esc(t?.title||L('تمرکز آزاد','Free focus'))}</strong></div><button type="button" class="primary" onclick="${action}">${active?L('بازگشت به جلسه','Return to session'):L('انتخاب و ورود','Choose & enter')}</button></section>`;
}
const oxOriginalRender=render;
render=function(){document.body.dataset.oxExperience=oxMode();oxOriginalRender();const top=document.querySelector('.fd-topbar');if(top)top.insertAdjacentHTML('afterend',oxModeBar());if(view==='dashboard'&&oxMode()!=='standard'){document.querySelector('.ox-modebar')?.insertAdjacentHTML('afterend',oxBrief());}};
