from cap import *
from multiprocessing import Process
F5=b'\x1b[15~'; F6=b'\x1b[17~'
def matrix(t,s,p):
 r=Run('profile',f'profile-{t}-{s}-{p}',t,(120,40),symbols=s,profile=p,ver='8186da8-fixture',fixture={'floor':1,'stage':0})
 try:
  for f in range(1,12):
   if f>1:r.key(F5,.075)
   assert r.wait(f"Этаж {f}:",1.5), r.text()[:160]
   r.key(F6,.075);r.key(F6,.075)
   r.capture(f'{f:02}-full-1x',f'этаж {f}, полный fixture',False)
   r.key('z',.16);assert r.wait('[Z] 2x',1.5);r.capture(f'{f:02}-full-2x',f'этаж {f}, полный fixture',False)
   r.key('z',.075);r.key('z',.075)
 finally:r.close()
def objects(s,p):
 r=Run('objects',f'objects-{s}-{p}','dark-fantasy',(160,50),symbols=s,profile=p,ver='8186da8-fixture',fixture={'floor':1,'stage':0,'objects':True})
 try:
  for f in range(1,12):
   if f>1:r.key(F5,.10)
   r.key(F6,.09);r.key(F6,.09)
   r.capture(f'{f:02}-1x',f'этаж {f}, выставочная полоса; полный',f==5 and p=='mono')
   r.key('z',.1);r.capture(f'{f:02}-2x',f'этаж {f}, ряд маркеров без дублирования',f==5 and p=='mono')
   r.key('z',.08);r.key('z',.08)
 finally:r.close()
def responsive():
 r=Run('responsive','resize-dark-unicode','dark-fantasy',(120,40),symbols='unicode',ver='8186da8-fixture',fixture={'floor':1,'stage':1})
 try:
  r.key('z');r.key('z')
  for w,h in ((39,23),(40,24),(60,30),(80,24),(120,40),(160,50),(240,65),(320,75),(60,80),(120,24),(480,40),(481,40),(482,40),(483,40),(484,40)):
   r.resize(w,h);r.capture(f'auto-{w}x{h}','этаж 1, resize без рестарта',w in (39,40,60,320,482))
  r.key('z');r.key('z')
  for w in (59,60,61,62,63):
   r.resize(w,30);r.capture(f'2x-{w}x30','этаж 1, принудительный масштаб',False)
  r.resize(160,50);r.key('i')
  for lang in ('ru','en','be'):
   r.lang=lang;r.capture(f'legend-{lang}','этаж 1, легенда кодекса',False);r.key('l')
 finally:r.close()
def live():
 r=Run('live','live-battle','dark-fantasy',(120,40),symbols='unicode',manual=False)
 try:
  r.key('\r');r.key(' ')
  r.capture('initial','автопилот на паузе',True)
  for i in range(8):r.key('n',.08)
  r.capture('combat-auto','автобой пошагово',True)
  r.key('m',.9);assert '[A]' in r.text(),r.text()[-300:]
  r.key(b'\x1b[C');r.capture('combat-manual','фокус сменён справа',True)
  for w,h in ((40,24),(60,80),(120,40)):
   r.resize(w,h);r.capture(f'combat-{w}x{h}','ручной бой, смена размера',w==40)
  for _ in range(65):
   if '[Z]' in r.text():break
   r.key('a',.31)
  assert '[Z]' in r.text()
  r.capture('after','после живого боя',True)
  r.key('m');r.key('2');r.key('+');r.drain(.6);r.capture('fast','режим авто и быстрый пресет',False)
 finally:r.close()
def gate():
 r=Run('live','gate-depth','dark-fantasy',symbols='unicode',ver='8186da8-fixture',fixture={'floor':1,'stage':0,'gate':True})
 try:
  r.capture('gate','fixture: настроена глубина 5',True)
  r.key('1');r.key('\r');r.capture('continue','нажатие 1 через настоящие Врата',True)
 finally:r.close()
if __name__=='__main__':
 jobs=[(matrix,(t,s,p)) for t in ('classic','dark-fantasy') for s in ('unicode','ascii') for p in ('rgb','256','16','mono')]
 jobs += [(objects,(s,p)) for s in ('unicode','ascii') for p in ('rgb','mono')]+[(responsive,()),(live,()),(gate,())]
 for i in range(0,len(jobs),5):
  ps=[Process(target=f,args=a) for f,a in jobs[i:i+5]]
  for p in ps:p.start()
  for p in ps:p.join()
  for p,(f,a) in zip(ps,jobs[i:i+5]):
   if p.exitcode:print('FAILED',f.__name__,a,flush=True)
