import csv, os, subprocess, time
from pathlib import Path
from Xlib import X, XK, display
from Xlib.ext import xtest
root=Path(os.getenv('AUDIT_WORK', str(Path(__file__).resolve().parent)))
out=Path(os.getenv('AUDIT_OUT', str(root/'audit-output')))
shots=out/'screenshots/native'
shots.mkdir(parents=True,exist_ok=True)
xvfb=os.getenv('AUDIT_XVFB','Xvfb')
xterm=os.getenv('AUDIT_XTERM','xterm')
rd,wr=os.pipe()
server=subprocess.Popen([xvfb,'-displayfd',str(wr),'-screen','0','3500x2250x24','-nolisten','tcp'],pass_fds=[wr],stderr=subprocess.DEVNULL)
os.close(wr)
os.environ['DISPLAY']=':'+os.read(rd,20).strip().decode();os.close(rd)
d=display.Display()
for k in ('NO_COLOR','CLICOLOR','CLICOLOR_FORCE','FORCE_COLOR','TERM_PROGRAM','TMUX','STY','CI'):
 os.environ.pop(k,None)
versions={'4ce4457':'4ce4457c91e0053353b9168825b88ae07af26b88','2b0c9f7':'2b0c9f720137d1ecd60282d29643966871526ca1','8186da8':'8186da89aeb18b2717b233a77257d7625a349fa1'}
extra=os.getenv("AUDIT_EXTRA")=="1"
records=list(csv.DictReader((shots/"index.csv").open())) if extra else []
def series(ver,theme='dark-fantasy',sym='unicode',bg='#111416',floor=1,profile='rgb',objects=False,fixture=True,font='DejaVu Sans Mono'):
  size=(160,50)
  argv=[root/f'{ver}-fixture-bin','-test.run=^TestAuditPTY$'] if fixture else [root/'current-bin','-no-save','-seed','42','-manual','-theme',theme,'-symbols',sym]
  title='audit-'+ver+'-'+str(len(records))
  foreground='#dddddd' if bg=='#111416' else '#222222'
  env=dict(os.environ,COLORTERM='truecolor' if profile=='rgb' else '',AUDIT_FLOOR=str(floor),AUDIT_STAGE='0',AUDIT_SYMBOLS=sym,AUDIT_THEME=theme,AUDIT_OBJECTS='1' if objects else '0',LANG='C.UTF-8',XDG_CONFIG_HOME=str(root/'isolated'))
  if profile=='mono':env['NO_COLOR']='1'
  child=subprocess.Popen([xterm,'-T',title,'-geometry','160x50+10+10','-b','6','+sb','-fa',font,'-fs','11','-fg',foreground,'-bg',bg,'-u8','-tn', 'xterm' if profile=='16' else 'xterm-256color','-e',*argv],env=env,stderr=subprocess.DEVNULL)
  try:
   win=None
   for _ in range(60):
    time.sleep(.06)
    win=next((w for w in d.screen().root.query_tree().children if w.get_wm_name()==title and w.get_attributes().map_state==X.IsViewable),None)
    if win:break
   if not win:raise RuntimeError(title)
   win.set_input_focus(X.RevertToParent,X.CurrentTime);d.sync();time.sleep(.60)
   def key(k,delay=.12):
    code=d.keysym_to_keycode(XK.string_to_keysym(k))
    xtest.fake_input(d,X.KeyPress,code);xtest.fake_input(d,X.KeyRelease,code);d.sync();time.sleep(delay)
   def frame(n,state,scale='1x'):
    name=f'{ver}-{n:02}-{state}.png'
    f=shots/name
    subprocess.run(['import','-window',hex(win.id),str(f)],check=True)
    records.append(dict(file=str(f.relative_to(out)),sha=versions[ver],floor=n,state=state,width=size[0],height=size[1],scale=scale,theme=theme,symbols=sym,color=profile,seed=42,lang='ru',font=font,background=bg,fixture=fixture,objects=objects))
   if not fixture:
    key('Return');frame(1,'live-start','Auto');key('Left');frame(1,'live-walk','Auto');key('x');frame(1,'live-town','Auto')
   elif floor==1 and not objects:
    for n in range(1,12):
     for i,stage in enumerate(('initial','partial','full')):
      if i:key('F6')
      frame(n,stage)
     if n<11:key('F5')
   else:
    key('F6');key('F6')
    label=f'{sym}-{profile}-{theme}-{bg[1:]}' + ('-objects' if objects else '')+('-'+font.replace(' ','') if font!='DejaVu Sans Mono' else '')
    frame(floor,label)
    key('z');frame(floor,label+'-2x','2x')
   key('q')
   if child.wait(timeout=3):raise RuntimeError('nonzero exit')
  finally:
   if child.poll() is None:child.terminate();child.wait()
try:
 if extra:
  for font in ("JetBrains Mono","Fira Code","Cascadia Mono"):
   chosen=subprocess.check_output(["fc-match","-f","%{family}",font],text=True)
   if chosen.startswith(font): series("8186da8",floor=5,font=font)
 else:
  for ver in versions:series(ver)
  for args in [('8186da8','classic','unicode','#111416',5),('8186da8','dark-fantasy','unicode','#f5f3ea',5),('8186da8','dark-fantasy','ascii','#111416',5,'mono',True),('8186da8','dark-fantasy','unicode','#111416',5,'mono',True),('8186da8','dark-fantasy','unicode','#111416',5,'16'),('8186da8','dark-fantasy','unicode','#111416',5,'256')]:
   series(*args)
  series('8186da8',fixture=False)
finally:
 if records:
  with (shots/'index.csv').open('w',newline='') as f:
   writer=csv.DictWriter(f,fieldnames=records[0].keys(),lineterminator='\n');writer.writeheader();writer.writerows(records)
 d.close();server.terminate();server.wait()
