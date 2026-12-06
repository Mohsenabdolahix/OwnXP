// Pure local-first helpers for quick capture validation.
function fdCaptureKey(value){return String(value||'').normalize('NFKC').replace(/\s+/g,' ').trim().toLowerCase()}
function fdHasOpenDuplicate(tasks,title){
  const key=fdCaptureKey(title);
  return !!key&&tasks.some(t=>t.status!=='done'&&fdCaptureKey(t.title)===key);
}
