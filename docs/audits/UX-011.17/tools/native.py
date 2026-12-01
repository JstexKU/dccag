import csv,os,subprocess,sys,time
from pathlib import Path
from Xlib import X,XK,display
from Xlib.ext import xtest
from live import ROUTES
root=Path(os.environ.get('AUDIT_WORK','.')).resolve()
out=Path(os.environ.get('AUDIT_OUT',str(root/'pub/docs/audits/UX-011.11')))
shots=out/'screenshots/xterm'; shots.mkdir(parents=True,exist_ok=True)
rd,wr=os.pipe()
xvfb=subprocess.Popen([os.getenv('AUDIT_XVFB','Xvfb'),os.getenv('AUDIT_DISPLAY',':77'),'-displayfd',str(wr),'-screen','0','2200x1750x24','-nolisten','tcp'],pass_fds=[wr],stderr=subprocess.DEVNULL)
os.close(wr);os.environ['DISPLAY']=':'+os.read(rd,20).strip().decode();os.close(rd)
d=display.Display()
for key in ('NO_COLOR','CLICOLOR','CLICOLOR_FORCE','FORCE_COLOR','TERM_PROGRAM','TMUX','STY','CI'):os.environ.pop(key,None)
records=[]
def run(scenario,theme,symbols,profile,term):
 title='audit-ux17-'+scenario
 program=root/'current-bin'
 cmd=['-no-save','-seed','42','-manual','-theme',theme,'-symbols',symbols]
 env=dict(os.environ,LANG='C.UTF-8',XDG_CONFIG_HOME=str(root/'isolated'))
 if profile=='TrueColor': env['COLORTERM']='truecolor'
 else: env.pop('COLORTERM',None)
 if profile=='monochrome': env['NO_COLOR']='1'
 p=subprocess.Popen([os.getenv('AUDIT_XTERM','xterm'),'-T',title,'-geometry','160x50+5+5','-b','6','+sb','-fa','DejaVu Sans Mono','-fs','11','-fg','#dddddd','-bg','#111416','-u8','-tn',term,'-e',program,*cmd],env=env,stderr=subprocess.DEVNULL)
 try:
  win=None
  for _ in range(50):
   time.sleep(.07)
   win=next((w for w in d.screen().root.query_tree().children if w.get_wm_name()==title and w.get_attributes().map_state==X.IsViewable),None)
   if win:break
  if not win:raise RuntimeError('xterm missing')
  win.set_input_focus(X.RevertToParent,X.CurrentTime);d.sync();time.sleep(.65)
  def key(k,delay=.13):
   code=d.keysym_to_keycode(XK.string_to_keysym(k))
   xtest.fake_input(d,X.KeyPress,code);xtest.fake_input(d,X.KeyRelease,code);d.sync();time.sleep(delay)
  w,h=160,50
  def frame(label,lang='ru'):
   png=shots/f'{scenario}-{label}.png'
   subprocess.run(['import','-window',hex(win.id),str(png)],check=True)
   records.append(dict(file=str(png.relative_to(out)),sha='ba0eb383406ba5911b6eb594317144e4317136b2',width=w,height=h,seed=42,lang=lang,theme=theme,symbols=symbols,colors=profile,scenario=scenario,screen=label,method='xterm 398/Xvfb',fixture=False))
  if scenario in ("ordinary","classic","ansi256","mono"):
   key('Return');key('Left');key('x')
   frame('town')
   for name,path in ROUTES.items():
    for movement in path:key(dict(u='Up',d='Down',l='Left',r='Right')[movement],.035)
    time.sleep(.25);frame(name)
    if name=='alchemist':
     key('l');frame('alchemist-en','en');key('l');frame('alchemist-be','be');key('l')
    if name=='market':
     key('Tab');frame('market-offer')
     for w,h in ((40,24),(60,30),(80,24),(100,35),(120,40),(240,65),(60,80),(160,50)):
      win.configure(width=9*w+12,height=19*h+12)
      d.sync();time.sleep(.28)
      frame(f'market-{w}x{h}')
    if scenario in ('ansi256','mono'):break
    if name!='gate':key('Escape')
  key('q')
  if p.wait(timeout=3):raise RuntimeError('nonzero app exit')
 finally:
  if p.poll() is None:p.terminate();p.wait()
try:
 if '--fallback' in sys.argv:
  run('ansi256','dark-fantasy','unicode','ANSI-256','xterm-256color')
  run('mono','classic','ascii','monochrome','dumb')
 else:
  run('ordinary','dark-fantasy','unicode','TrueColor','xterm-256color')
  run('classic','classic','ascii','ANSI-16','xterm')
finally:
 if records:
  with (shots/'index.csv').open('w',newline='') as f:
   w=csv.DictWriter(f,fieldnames=records[0].keys(),lineterminator='\n');w.writeheader();w.writerows(records)
 d.close();xvfb.terminate();xvfb.wait()
