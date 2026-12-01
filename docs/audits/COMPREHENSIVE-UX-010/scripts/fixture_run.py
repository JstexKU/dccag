from run import *
def scenario(sym,which):
 r=Run('fixtures',f'{sym}-fixture-{which}','dark-fantasy',(120,40),ver='fixture',fixture=which,symbols=sym)
 try:
  cap(r,'start','подготовленное состояние; источник в scripts/',True)
  if which.startswith('biome'):
   r.key('z');r.key('z');cap(r,'2x','подготовленная открытая карта в режиме 2×',sym=='unicode')
  if which=='defeat':
   r.key('r');cap(r,'restart','R с поражения',True)
  if which in ('combat','combat-long'):
   r.key('o');cap(r,'overview','обзор боя',True)
   r.key('h');cap(r,'hero','подготовленные HP/MP/ST/XP',True)
  if which=='logs':
   r.key('g');r.key('\x1b[H');r.key('\x1b[5~');cap(r,'history','попытка перейти к истории',True)
   r.key('\x1b[F');cap(r,'latest','конец истории')
  if which in ('library','library-long'):
   r.key('\r');r.resize(80,24);cap(r,'open','открытый том 80×24',True)
   r.key('j');r.key('j');cap(r,'scroll','две строки вниз')
   r.resize(40,24);cap(r,'narrow','открытый том 40×24',True)
  if which=='goods':
   r.resize(40,24);cap(r,'narrow','магазин с казной 2000G',True)
 finally:r.close()
if __name__=='__main__':
 jobs=[('unicode',f'biome-{n}') for n in range(1,12)]+[(s,c) for s in ('unicode','ascii') for c in ('defeat','combat','combat-long','logs','library','goods','stress')]+[('unicode','library-long')]
 for i in range(0,len(jobs),5):
  ps=[Process(target=scenario,args=a) for a in jobs[i:i+5]]
  for p in ps:p.start()
  for p in ps:p.join()
  if any(p.exitcode for p in ps):print('one or more fixture failures',flush=True)
