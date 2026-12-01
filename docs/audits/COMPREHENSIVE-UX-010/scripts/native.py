import json, os, subprocess, time
from pathlib import Path
from Xlib import X, XK, display
from Xlib.ext import xtest

root=Path(os.environ.get('AUDIT_WORK', '.')).resolve()
out=Path(os.environ.get('AUDIT_OUT', str(root/'audit-output'))).resolve()/'screenshots/xterm'
out.mkdir(parents=True,exist_ok=True)
xserver=os.environ.get('AUDIT_XVFB', 'Xvfb')
xterm=os.environ.get('AUDIT_XTERM', 'xterm')
r,w=os.pipe()
server=subprocess.Popen([xserver,'-displayfd',str(w),'-screen','0','3500x2250x24','-nolisten','tcp'],pass_fds=[w],stderr=subprocess.DEVNULL)
os.close(w)
os.environ['DISPLAY']=':'+os.read(r,20).strip().decode()
os.close(r)
d=display.Display()
for k in ('NO_COLOR','CLICOLOR','CLICOLOR_FORCE','FORCE_COLOR','TERM_PROGRAM','TMUX','STY','CI'):
 os.environ.pop(k,None)
extra=os.getenv('AUDIT_NATIVE_EXTRA')

shots=json.loads((out/'index.json').read_text()) if extra else []
sha='9a1e8b85f2785b918c792409b2facde057f7c4d0'
def capture(theme,symbols,w,h,style='dark',kind='normal'):
 fonts={'font-jetbrains':'JetBrains Mono','font-fira':'Fira Code','font-cascadia':'Cascadia Mono'}
 font=fonts.get(kind,'DejaVu Sans Mono')
 title=f'ux10-{theme}-{symbols}-{w}x{h}-{style}-{kind}'
 fg,bg={'dark':('#dddddd','#111416'),'light':('#222222','#f5f3ea'),'custom':('#cae3e8','#111a24')}[style]
 args=['-no-save','-seed','42','-theme',theme,'-symbols',symbols]
 if kind!='battle':args+=['-manual']
 program=root/'current-bin'
 if kind=='defeat':args=['-test.run=^TestAuditPTY$'];program=root/'fixture-bin'
 options=[] if style!='custom' else ['-xrm','XTerm*color7: #b8cfca','-xrm','XTerm*color8: #768288','-xrm','XTerm*color1: #e27878']
 child=subprocess.Popen([xterm,'-T',title,'-geometry',f'{w}x{h}+5+5','-b','6','+sb','-fa',font,'-fs','11','-fg',fg,'-bg',bg,'-u8','-tn','xterm-256color',*options,'-e',program,*args],env=dict(os.environ,COLORTERM='' if style=='custom' else 'truecolor',LANG='C.UTF-8',XDG_CONFIG_HOME=str(root/'isolated-config'),AUDIT_FIXTURE='defeat',AUDIT_THEME=theme,AUDIT_SYMBOLS=symbols),stderr=subprocess.DEVNULL)
 try:
  win=None
  for _ in range(60):
   time.sleep(.07)
   win=next((c for c in d.screen().root.query_tree().children if c.get_wm_name()==title and c.get_attributes().map_state==X.IsViewable),None)
   if win:break
  if not win:raise RuntimeError('xterm window missing')
  win.set_input_focus(X.RevertToParent,X.CurrentTime)
  d.sync()
  time.sleep(.55)
  def key(k,delay=.16):
   c=d.keysym_to_keycode(XK.string_to_keysym(k))
   xtest.fake_input(d,X.KeyPress,c);xtest.fake_input(d,X.KeyRelease,c);d.sync();time.sleep(delay)
  def shot(label,scale=None):
   path=out/(title+'-'+label+'.png')
   subprocess.run(['import','-window',hex(win.id),str(path)],check=True)
   shots.append(dict(file='screenshots/xterm/'+path.name,sha=sha,width=w,height=h,theme=theme,symbols=symbols,profile='ANSI256' if style=='custom' else 'TrueColor',screen=label,background=bg,foreground=fg,font=f'{font} 11 pt',seed=42,language='ru',scale=scale,fixture=kind=='defeat'))
  if kind=='defeat':
   shot('defeat');key('r');shot('restart')
  else:
   shot('menu')
   if (w,h)==(120,40) and style=='dark':
    key('c');shot('creator');key('Escape')
   key('Return');shot('dungeon','Auto')
   if kind=='battle':
    key('space')
    for _ in range(8):key('n',.10)
    shot('autocombat')
    key('m',1.15)
    shot('manual')
    key('Right')
    for cols,rows in [(40,24),(60,80),(120,40)]:
     win.configure(width=9*cols+12,height=19*rows+12)
     d.sync();time.sleep(.25)
     w,h=cols,rows
     shot(f'manual-resize-{cols}x{rows}')
    for _ in range(22):key('a',.36)
    shot('after-battle')
   elif kind=='city':
    key('Left');key('x');key('z');shot('town-1x','1×');key('z');shot('town-2x','2×')
    key('Up');shot('gate-service')
   elif kind in fonts:
    key('h');shot('character');key('Escape')
   elif (w,h) in ((120,40),(40,24)):
    for k,label in [('h','character'),('e','armory'),('i','codex'),('b','library'),('t','tactics'),('s','stats')]:
     key(k);shot(label);key('Escape')
  key('q')
  if child.wait(timeout=3):raise RuntimeError('xterm game exit')
 finally:
  if child.poll() is None:child.terminate();child.wait()
try:
 programs=[('dark-fantasy','unicode',120,40),('classic','unicode',120,40),('dark-fantasy','ascii',40,24),('dark-fantasy','unicode',60,80),('dark-fantasy','unicode',240,65,'dark','city'),('dark-fantasy','ascii',240,65,'dark','city'),('dark-fantasy','unicode',120,40,'light'),('dark-fantasy','unicode',120,40,'custom'),('dark-fantasy','unicode',120,40,'dark','defeat')]
 if extra=='1':programs=[('dark-fantasy','unicode',120,40,'dark','battle'),('dark-fantasy','unicode',320,75,'dark','city')]
 if extra=='ascii':programs=[('dark-fantasy','ascii',120,40,'dark','battle')]
 if extra=='fonts':programs=[('dark-fantasy','unicode',120,40,'dark',kind) for kind in ('font-jetbrains','font-fira','font-cascadia') if subprocess.check_output(['fc-match','-f','%{family}',{'font-jetbrains':'JetBrains Mono','font-fira':'Fira Code','font-cascadia':'Cascadia Mono'}[kind]],text=True).startswith({'font-jetbrains':'JetBrains Mono','font-fira':'Fira Code','font-cascadia':'Cascadia Mono'}[kind])]
 for args in programs:
  capture(*args)
finally:
 (out/'index.json').write_text(json.dumps(shots,ensure_ascii=False,indent=2))
 d.close();server.terminate();server.wait()
