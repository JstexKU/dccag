import os, pty, fcntl, termios, struct, select, time, errno, re, sys, json, signal, gzip, codecs
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
import pyte
from pyte import graphics
ROOT=Path(os.environ.get('AUDIT_WORK', '.')).resolve()
OUT=Path(os.environ.get('AUDIT_OUT', str(ROOT/'audit-output'))).resolve()
BG='#111416'
FG='#dddddd'
fontdir='/usr/share/fonts/truetype/dejavu'
fonts=[ImageFont.truetype(f'{fontdir}/DejaVuSansMono{ext}.ttf',15) for ext in ('','-Bold')]
def color(c, default):
    if c=='default': return default
    if re.fullmatch('[0-9a-f]{6}',c): return '#'+c
    return {'brightbrown':'#ffff00','brown':'#808000','black':'#000000','red':'#800000','green':'#008000','blue':'#000080','magenta':'#800080','cyan':'#008080','white':'#c0c0c0','brightblack':'#555555','brightred':'#ff5555','brightgreen':'#55ff55','brightyellow':'#ffff55','brightblue':'#5555ff','brightmagenta':'#ff55ff','brightcyan':'#55ffff','brightwhite':'#ffffff'}.get(c,c)
class Run:
 def __init__(self, group, name, theme, size=(120,40), manual=True, profile='rgb', ver='current', fixture=None, configuration=None, save=False, flag=True, symbols=None, seed=42, background=None):
    self.group,self.name,self.theme,self.profile,self.ver,self.manual,self.fixture=group,name,theme,profile,ver,manual,fixture
    self.w,self.h=size
    self.seed=seed
    self.background=background
    self.symbols=symbols or 'unicode'
    self.command=('' if save else '-no-save ')+f'-seed {seed} '+('-manual ' if manual else '')+(f'-theme {theme}' if ver!='baseline' and flag else '')
    self.raw=bytearray(); self.events=[]; self.frames=[]; self.lang='ru'
    self.s=pyte.Screen(*size); self.stream=pyte.Stream(self.s); self.decoder=codecs.getincrementaldecoder('utf-8')('replace')
    self.pid,self.fd=pty.fork()
    self.start=time.monotonic()
    if self.pid==0:
        self.ioctl(*size)
        d={k:v for k,v in os.environ.items() if k not in ('NO_COLOR','COLORTERM','CLICOLOR','CLICOLOR_FORCE','FORCE_COLOR','TERM_PROGRAM','TMUX','STY')}
        d.update(TERM={'rgb':'xterm-256color','256':'xterm-256color','16':'xterm','mono':'dumb'}[profile],LANG='C.UTF-8',XDG_CONFIG_HOME=str(configuration or ROOT/'isolated-config'))
        if profile=='rgb': d['COLORTERM']='truecolor'
        if profile=='mono': d['NO_COLOR']='1'
        binary=str(ROOT/f'{ver}-bin')
        args=[binary]+([] if save else ['-no-save'])+['-seed',str(seed)]+(['-manual'] if manual else [])+(['-theme',theme] if ver!='baseline' and flag else [])
        if symbols and ver in ('current','old','before'): args+=['-symbols',symbols]
        if fixture:
            d['AUDIT_SYMBOLS']=symbols or 'unicode'
            if fixture=='library-long': d.update(AUDIT_LONG_LORE='1',AUDIT_FIXTURE='library')
            d.update(AUDIT_FIXTURE='library' if fixture=='library-long' else fixture,AUDIT_THEME=theme)
            args=[binary,'-test.run=^TestAuditPTY$']
        os.execve(binary,args,d)
    self.drain(.65)
    if not self.text().strip(): self.drain(5.1)
 def ioctl(self,w,h):
    fcntl.ioctl(0 if self.pid==0 else self.fd,termios.TIOCSWINSZ,struct.pack('HHHH',h,w,0,0))
 def resize(self,w,h):
    self.w,self.h=w,h; self.events.append([len(self.raw),'resize',[w,h]])
    self.s.resize(h,w); self.ioctl(w,h); self.drain(.25)
 def drain(self,sec=.13):
    end=time.monotonic()+sec
    while time.monotonic()<end and select.select([self.fd],[],[],max(0,end-time.monotonic()))[0]:
        try: b=os.read(self.fd,65536)
        except OSError as e:
            if e.errno==errno.EIO: return
            raise
        if not b: return
        self.raw.extend(b); self.stream.feed(self.decoder.decode(b))
        for code,rgb in [(b'10',b'dddd/dddd/dddd'),(b'11',(b'ffff/ffff/ffff' if self.background=='light' else b'1111/1414/1616'))]:
            if b'\x1b]'+code+b';?' in b: os.write(self.fd,b'\x1b]'+code+b';rgb:'+rgb+b'\x1b\\')
        if b'\x1b[6n' in b: os.write(self.fd,b'\x1b[1;1R')
 def key(self,k,sec=.19):
    if isinstance(k,str): k=k.encode()
    self.events.append([len(self.raw),'key',k.hex()])
    os.write(self.fd,k); self.drain(sec)
 def text(self):
    try:
        rows=self.s.display
    except IndexError:
        from wcwidth import wcwidth
        rows=[]
        for y in range(self.h):
            cells=[]
            x=0
            while x<self.w:
                data=self.s.buffer[y][x].data or ' '
                cells.append(data)
                x+=max(1,wcwidth(data[0]))
            rows.append(''.join(cells))
    return '\n'.join(r.rstrip() for r in rows)+'\n'
 def capture(self,label,state='',image=True):
    name=f'{self.name}-{label}'
    path=OUT/'screenshots'/self.group/name
    path.parent.mkdir(parents=True,exist_ok=True)
    png=path.with_suffix('.png')
    txt=path.with_suffix('.txt')
    txt.write_text(self.text())
    if image:
        cw,ch=9,19
        pic=Image.new('RGB',(self.w*cw+12,self.h*ch+12),BG)
        draw=ImageDraw.Draw(pic)
        for y,line in self.s.buffer.items():
            if y>=self.h: continue
            for x,c in line.items():
                if x>=self.w: continue
                px,py=6+x*cw,6+y*ch
                fg,bg=color(c.fg,FG),color(c.bg,BG)
                if c.reverse: fg,bg=bg,fg
                if bg!=BG: draw.rectangle((px,py,px+cw-1,py+ch-1),fill=bg)
                if c.data.strip():
                    draw.text((px,py),c.data,font=fonts[c.bold],fill=fg)
                    if c.underscore: draw.line((px,py+16,px+cw-1,py+16),fill=fg)
        pic.save(png,optimize=True)
    self.frames.append(dict(frame=name,screen=label,text=str(txt.relative_to(OUT)),png=str(png.relative_to(OUT)) if image else None,width=self.w,height=self.h,theme=self.theme,language=self.lang,seed=self.seed,state=state,session=self.name,profile=self.profile,source=self.ver,fixture=self.fixture,symbols=self.symbols,offset=len(self.raw)))
 def wait(self,marker,secs):
    end=time.monotonic()+secs
    while marker not in self.text() and time.monotonic()<end: self.drain(.07)
    return marker in self.text()
 def close(self):
    self.key(b'\x03',.18)
    try:
        pid,status=os.waitpid(self.pid,os.WNOHANG)
        if not pid:
            os.kill(self.pid,signal.SIGKILL); pid,status=os.waitpid(self.pid,0)
    except ProcessLookupError: status=-1
    os.close(self.fd)
    p=OUT/'transcripts'/self.name
    p.parent.mkdir(parents=True,exist_ok=True)
    with gzip.open(p.with_suffix('.ansi.gz'),'wb') as f: f.write(self.raw)
    control=self.raw.decode('utf8','replace')
    p.with_suffix('.json').write_text(json.dumps(dict(profile=self.profile,manual=self.manual,command='fixture' if self.fixture else (self.command+(' -symbols '+self.symbols if self.ver in ('current','old','before') else '')).strip(),events=self.events,frames=self.frames,exit_status=status,sgr_rgb=len(re.findall(r'\x1b\[[0-9;]*38;2;',control)),sgr_256=len(re.findall(r'\x1b\[[0-9;]*38;5;',control)),sgr_16=len(re.findall(r'\x1b\[(?:\d+;)*(?:3[0-7]|9[0-7])m',control)),replacement_characters=control.count('\ufffd')),ensure_ascii=False,indent=2))
esc=b'\x1b'
def reference(r,full):
    for k,n in [('h','character'),('e','armory'),('i','codex'),('b','library'),('t','tactics'),('s','stats')]:
        r.key(k)
        if n in ('codex','library') and full:
            for j in range(1,8 if n=='codex' else 7):
                r.key(str(j)); r.capture(f'{n}-{j}','вкладка '+str(j),j in (1,2))
            if n=='library':
                r.key('1'); r.key(b'\r'); r.capture('library-locked','ввод на закрытом томе'); r.key(esc)
        else: r.capture(n)
        r.key(esc)
def core(theme,ver='current'):
    r=Run(theme if ver!='baseline' else 'comparisons',theme if ver!='baseline' else 'v350',theme,ver=ver)
    try:
        r.capture('menu','ручной режим выбран')
        if ver!='baseline':
            r.key('v'); r.capture('toggle','после V'); r.frames[-1]['theme']='classic' if theme=='dark-fantasy' else 'dark-fantasy'
            r.key('v'); r.capture('restore','повторное V',False)
        r.key('c'); r.capture('creator','лидер, исходный редактор')
        r.key(b'\x14'); r.key(b'\x0e'); r.capture('creator-party','случайный отряд, слот спутника')
        r.key(esc); r.key(b'\r',.24); r.capture('dungeon','первый кадр ручной разведки')
        reference(r,ver!='baseline')
    finally: r.close()
def sizes(theme,ver='current'):
    for w,h in [(40,24),(60,30),(80,24),(100,35),(120,40),(160,50),(240,65),(60,80),(120,28)]:
        r=Run('responsive',f'{theme if ver=="subject" else "v350"}-{w}x{h}',theme,(w,h),ver=ver)
        try:
            r.capture('menu','заставка до старта')
            r.key('c'); r.capture('creator','исходный редактор',w in (40,60,120))
            r.key(esc); r.key(b'\r'); r.capture('dungeon','первый кадр разведки')
            r.key('i'); r.capture('codex','первая вкладка')
            if (w,h)==(120,40):
                for rw,rh in [(40,24),(60,80),(160,50),(120,40)]:
                    r.resize(rw,rh); r.capture(f'codex-resize-{rw}x{rh}','тот же процесс и экран')
                r.key(esc)
                for rw,rh in [(40,24),(60,80),(160,50),(120,40)]:
                    r.resize(rw,rh); r.capture(f'dungeon-resize-{rw}x{rh}','тот же процесс и экран')
        finally:r.close()
def profiles(theme):
    for profile in ['rgb','256','16','mono']:
        r=Run('color-profiles',f'{theme}-{profile}',theme,profile=profile)
        try:
            r.capture('menu'); r.key(b'\r'); r.capture('dungeon'); r.key('h'); r.capture('character')
        finally:r.close()
def langs(theme):
    r=Run(theme,f'{theme}-language',theme,(80,24))
    try:
        r.key('c')
        for lang in ('ru','en','be'):
            r.lang=lang
            r.capture(f'creator-{lang}')
            r.key(b'\x0c')
        r.key(b'\t'); r.key('Макс漢e\u0301👩‍🚀Беларуская'); r.capture('creator-unicode','введены Кириллица, CJK, e + акцент и emoji ZWJ')
        r.key(esc)
        for lang in ('ru','en','be'):
            r.lang=lang; r.capture('menu-'+lang)
            r.key(b'\r'); r.capture('dungeon-'+lang)
            r.key('i'); r.capture('codex-'+lang)
            r.key(esc)
            if lang=='ru': break
        for lang in ('en','be'):
            r.key('l'); r.lang=lang; r.capture('dungeon-'+lang)
            r.key('i'); r.capture('codex-'+lang); r.key(esc)
    finally:r.close()
def auto(theme,ver='current'):
    r=Run(theme if ver!='baseline' else 'comparisons',f'{theme if ver=="subject" else "v350"}-auto',theme,manual=False,ver=ver)
    try:
        r.key(b'\r',.06); r.key('2',.06)
        for _ in range(7): r.key('+',.05)
        r.capture('early','авто, ускорение 60 мс')
        if r.wait('ВРАЖЕСКАЯ СТАЯ',20):
            r.capture('combat','первый обнаруженный автобой')
            r.key('m',.25)
            if r.wait('Ход:',4):
                r.capture('manual','автобой переключён M; ожидание команды')
                r.resize(40,24); r.capture('manual-40x24','команда ещё не отправлена')
                r.resize(120,40); r.capture('manual-restored','размер восстановлен')
                r.key('a'); r.capture('manual-attack','отправлена A')
            r.key('m',.12)
        found=set()
        end=time.monotonic()+22
        markers={'town':'УПРАВЛЕНИЕ','market':'Рыночная площадь','defeat':'ПОРАЖЕНИЕ:', 'gate':'Список этажей'}
        while time.monotonic()<end:
            r.drain(.12)
            for k,v in markers.items():
                if k not in found and v in r.text():
                    r.capture(k,'быстрый автопилот'); found.add(k)
        r.capture('later','после продолжительного быстрого автопилота')
    finally:r.close()
def fixtures(theme,ver='fixture'):
    for state in ('town-map','market','magistrate','church','tavern','guild','smithy','tannery','alchemist','gate','full','combat','defeat','library'):
        r=Run('fixtures',f'{theme}-{state}',theme,ver=ver,fixture=state)
        try:
            r.capture('start','подготовленное состояние')
            if state=='combat':
                r.resize(40,24);r.capture('compact','тот же бой, после resize')
            if state=='library':
                r.key(b'\r');r.capture('detail','открытый том, Enter')
        finally:r.close()
