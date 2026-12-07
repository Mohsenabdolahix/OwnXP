"""Reproducible offline UI build. Run python3 build.py before go build."""
from pathlib import Path
import base64, re
P = Path(__file__).resolve().parent

def build():
    fonts = (P/'fonts/legacy.css').read_text(encoding='utf-8')
    for family, filename, weight in [('FDVazirmatn','Vazirmatn.woff2','100 900'),('FDLalezar','Lalezar.woff2','400')]:
        b64=base64.b64encode((P/'fonts'/filename).read_bytes()).decode()
        fonts += f'\n@font-face{{font-family:{family};font-style:normal;font-weight:{weight};font-display:swap;src:url(data:font/woff2;base64,{b64}) format("woff2");}}'
    shared=(P/'ownxp-capture.js').read_text(encoding='utf-8')+'\n'+(P/'personalization.js').read_text(encoding='utf-8')+'\n'+(P/'cinematic.js').read_text(encoding='utf-8')+'\n'+(P/'ownxp-modes.js').read_text(encoding='utf-8')
    template=(P/'app.template.html').read_text(encoding='utf-8')
    for lang in ('fa','en'):
        code=(P/f'app-{lang}.js').read_text(encoding='utf-8')
        marker='init().catch('
        assert code.count(marker)==1
        code=code.replace(marker,shared+'\n'+marker)
        template=template.replace('@@APP_'+lang.upper()+'@@',code)
    template=template.replace('@@SEED@@',(P/'seed.json').read_text(encoding='utf-8')).replace('@@FONTS@@',fonts).replace('@@PERSONALIZATION_CSS@@',(P/'personalization.css').read_text(encoding='utf-8')+'\n'+(P/'cinematic.css').read_text(encoding='utf-8')+'\n'+(P/'ownxp-modes.css').read_text(encoding='utf-8'))
    assert not re.search(r'@@[A-Z_]+@@',template)
    (P/'app.html').write_text(template, encoding='utf-8')
    team=(P/'team.template.html').read_text(encoding='utf-8').replace('@@FONTS@@',fonts)
    (P/'team.html').write_text(team, encoding='utf-8')
    print('Built app.html and team.html with offline fonts')
    return template

if __name__=='__main__':
    build()
