"""Generate disposable Fontconfig fixture. No font file is published."""
import os, sys
from pathlib import Path
from xml.sax.saxutils import escape
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
root = Path(sys.argv[1]).resolve(); root.mkdir(parents=True,exist_ok=True)
fonts = root/'fonts'; fonts.mkdir(exist_ok=True)
primary = Path(sys.argv[2]).resolve()
assert primary.is_file()
link = fonts/'primary.ttf'
if not link.exists(): link.symlink_to(primary)
source = TTFont(primary); cm = source.getBestCmap()
assert all(ord(c) in cm for c in "ABC Съешь ещё iIl1") and not any(ord(c) in cm for c in "漢字")
assert source['post'].isFixedPitch
print("QA fixture primary=DejaVu Sans Mono Latin+Cyrillic=covered Han=absent fixed=true")
for idx,name in enumerate(("A Proof Control","Z Proof Chosen")):
    fb=FontBuilder(1000,isTTF=True); cp=list(range(32,127))+[ord('漢'),ord('字')]
    cmap={n:'u%04x'%n for n in cp}; names=['.notdef']+list(cmap.values())
    fb.setupGlyphOrder(names); fb.setupCharacterMap(cmap)
    gs={}; hm={}
    for i,gn in enumerate(names):
        pen=TTGlyphPen(None); n=cp[i-1] if i else 0
        adv=1000 if n>127 else (330 if n==105 else (870 if n==87 else 580))
        if n>32:
            # Distinct but reproducible shapes; no real CJK typeface is copied.
            if n>127:
                box=(80,70,260,850) if idx==0 else (60,500,900,740)
                if n==ord('字'): box=(400,70,610,850) if idx==0 else (60,170,900,440)
            else: box=(50,80,min(adv-40,400),540)
            x,y,X,Y=box
            pen.moveTo((x,y)); pen.lineTo((x,Y)); pen.lineTo((X,Y)); pen.lineTo((X,y)); pen.closePath()
        gs[gn]=pen.glyph(); hm[gn]=(adv,gs[gn].coordinates[0][0] if n>32 else 0)
    fb.setupGlyf(gs); fb.setupHorizontalMetrics(hm); fb.setupHorizontalHeader(ascent=900,descent=-100)
    fb.setupNameTable(dict(familyName=name,styleName='Regular',uniqueFontIdentifier=name+' regular',fullName=name+' Regular',psName=name.replace(' ','')+'-Regular'))
    fb.setupOS2(sTypoAscender=900,sTypoDescender=-100,usWinAscent=900,usWinDescent=100)
    fb.setupPost(isFixedPitch=0); fb.setupMaxp(); fb.font['head'].created=fb.font['head'].modified=3600000000
    fb.font.recalcTimestamp=False; fb.save(fonts/(str(idx)+'.ttf'))
    f=TTFont(fonts/(str(idx)+'.ttf')); m=f.getBestCmap(); h=f['hmtx'].metrics
    assert all(ord(c) in m for c in "漢字") and h[m[105]][0]!=h[m[87]][0] and not f['post'].isFixedPitch
    print("QA fixture candidate=%s Han=covered i/W=330/870 proportional=true"%name)
conf=root/'fonts.conf'
conf.write_text('<fontconfig><dir>'+escape(str(fonts))+'</dir><cachedir>'+escape(str(root/'cache'))+'</cachedir><alias><family>monospace</family><prefer><family>DejaVu Sans Mono</family></prefer><accept><family>A Proof Control</family></accept></alias><alias><family>sans-serif</family><prefer><family>DejaVu Sans Mono</family></prefer></alias></fontconfig>')
