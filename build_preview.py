from pathlib import Path
import re
p=Path(__file__).resolve().parent;s=(p/'app.html').read_text(encoding='utf-8')
s=re.sub(r'(<script[^>]*id="seed"[^>]*>).*?(</script>)',lambda m:m[1]+(p/'demo.json').read_text(encoding='utf-8')+m[2],s,flags=re.S)
# Separate browser preview: persistent only on this browser and this preview key.
init="""let revision=0; async function init(){mode=L('پیش‌نمایش مرورگر','Browser preview');try{data=JSON.parse(localStorage.getItem('ownxp-preview-mvp01')||'null')}catch{}if(!usable(data))data=clone(seed);render();}"""
s=re.sub(r'let revision=0; async function init\(\).*?(?=\n)',lambda m:init,s)
s=re.sub(r'function save\(message=.*?(?=\n)',lambda m:"""function save(message=''){try{localStorage.setItem('ownxp-preview-mvp01',JSON.stringify(data));if(message)toast(message);return Promise.resolve()}catch(e){toast(L('ذخیره در مرورگر ممکن نیست؛ پشتیبان بگیرید.','Browser storage unavailable; export a backup.'));return Promise.reject(e)}}""",s)
extra="""
const fdPreviewTopbar=fdTopbar;fdTopbar=function(){return fdPreviewTopbar()+`<div class="fd-preview-banner">${L('پیش‌نمایش OwnXP MVP-01 · داده‌های اولیه ساختگی‌اند؛ تغییرات فقط در همین مرورگر ذخیره می‌شوند؛ Recovery Center در نسخه دسکتاپ فعال است.','OwnXP MVP-01 preview · Initial data is fictional. Changes stay in this browser. Recovery Center is available in the desktop build.')}</div>`};
testDesktopReminder=function(){toast(L('یادآوری دسکتاپ فقط در نسخه اجرایی فعال است.','Desktop reminders require the executable.'))};
stopDesktop=function(){toast(L('این فایل پیش‌نمایش است؛ با بستن زبانه خارج شو.','This is a preview; close the tab to exit.'))};
connectedView=function(){return pageHeader(L('اتصال‌ها در نسخه دسکتاپ','Connections in the desktop app'),L('این پیش‌نمایش به سرویس دسکتاپ متصل نیست.','This preview is not connected to the desktop service.'))+`<section class="card"><p>${L('برای اتصال اختیاری به Google Calendar و Drive، نسخه دسکتاپ را اجرا کن.','Launch the desktop app to connect to Google Calendar and Drive.')}</p></section>`};
auTeam=function(){return pageHeader(L('فضای تیمی','Team workspace'),L('برای استفاده تیمی، Start-Team.cmd را در بسته ویندوز اجرا کن.','Run Start-Team.cmd from the Windows package to use team features.'))};
"""
s=s.replace('init().catch(',extra+'\ninit().catch(')
s=s.replace('</head>','<style>.fd-preview-banner{border:1px solid var(--line);border-radius:7px;padding:8px 12px;font-size:11px;color:var(--muted);margin:-10px 0 22px;background:var(--panel)}</style></head>')
out=p/'deliverables';out.mkdir(exist_ok=True);(out/'OwnXP-MVP-01-preview.html').write_text(s, encoding='utf-8')
print('Preview built')
