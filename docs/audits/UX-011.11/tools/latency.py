from cap import *
from statistics import median
r=Run('fixtures','latency-alchemist','dark-fantasy',(160,50),ver='fixture',fixture=dict(phase='alchemist',state='normal',lang='en'),symbols='unicode')
r.lang='en'
try:
 samples=[]
 for i in range(16):
  r.drain(.05); before=r.text()
  start=time.monotonic();r.key('j' if i%2==0 else 'k',0)
  while r.text()==before and time.monotonic()-start<1:r.drain(.004)
  if r.text()!=before:samples.append((time.monotonic()-start)*1000)
 print(f"navigation {len(samples)}/16 key to parsed frame; ms min/median/max: {min(samples):.2f} {median(samples):.2f} {max(samples):.2f}")
 sizes=[]
 for i in range(12):
  r.drain(.04);w,h=(40,24) if i%2==0 else (160,50)
  at=len(r.raw);start=time.monotonic()
  r.events.append([at,'resize',[w,h]]);r.s.resize(h,w);r.w,r.h=w,h;r.ioctl(w,h)
  while len(r.raw)==at and time.monotonic()-start<1:r.drain(.004)
  if len(r.raw)>at:sizes.append((time.monotonic()-start)*1000)
 print(f"resize {len(sizes)}/12 ioctl to PTY bytes; ms min/median/max: {min(sizes):.2f} {median(sizes):.2f} {max(sizes):.2f}")
 r.capture('end','latency experiment',False)
finally:r.close()
