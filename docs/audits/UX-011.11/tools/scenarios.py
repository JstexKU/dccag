from cap import *
from live import ROUTES
from multiprocessing import Process
def capture(phase, lang='ru', mode='normal', offer=''):
 name='-'.join(filter(None,(phase,lang,mode,offer)))
 r=Run('fixtures',name,'dark-fantasy',(160,50),ver='fixture',fixture=dict(phase=phase,state=mode if mode not in ('auto','repeat','generated-repeat') else 'normal',lang=lang,offer=offer),symbols='unicode')
 r.lang=lang
 try:
  if mode=='generated-repeat':
   r.drain(.5)
   for _ in range(2):r.key('j')
   r.capture('before','normal generated list, balance prepared',False)
   r.key(b'\r\r',.3)
   r.capture('after','normal generated list, one write containing two Enter keys',False)
   return
  r.capture('initial','prepared', (lang=='ru' and mode in ('max','stale')) or (lang=='en' and phase=='alchemist'))
  if mode=='normal' and not offer:
   for w,h in ((120,40),(80,24),(40,24),(60,80),(240,65)):
    r.resize(w,h)
    r.capture(f'{w}x{h}','same service, resize',w==40 and lang=='ru')
   r.resize(160,50)
   r.key('j');r.capture('selected','next selection',False)
   r.key(b'\x1b');r.capture('exit','cancel',False)
  elif mode=='repeat':
   r.key(b'\r\r',.42);r.capture('after','two consecutive Enter',True)
  elif mode=='auto':
   r.key('m',1.6);r.capture('auto','first autoplay checks',True)
   r.key('m',.35);r.capture('manual','returned to manual',True)
  elif mode in ('poor','empty','stale') or offer:
   r.key('\r',.32);r.capture('after','actual confirmation result',mode=='stale')
 finally:r.close()
if __name__=='__main__':
 jobs=[(phase,lang) for phase in ROUTES for lang in ('ru','en','be')]
 jobs += [(phase,'ru',mode) for phase in ROUTES for mode in ('poor','empty')]
 jobs += [(phase,'ru','max') for phase in ('smithy','tannery','alchemist')]
 jobs += [('alchemist','en','normal',name) for name in ('chimera','fury','titan','aether','bastion','hp','mp','stress','elixir')]
 jobs += [('alchemist','ru','stale','mp'),('alchemist','ru','repeat','elixir'),('alchemist','ru','auto'),('alchemist','ru','generated-repeat')]
 for i in range(0,len(jobs),6):
  ps=[Process(target=capture,args=args) for args in jobs[i:i+6]]
  for p in ps:p.start()
  for p in ps:p.join()
  if any(p.exitcode for p in ps): raise SystemExit(1)
