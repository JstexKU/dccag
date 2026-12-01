from run import *
for seed in (42,43,44):
 for sym in ('unicode','ascii'):
  r=Run('town',f'wide-{seed}-{sym}','dark-fantasy',(320,75),symbols=sym,seed=seed)
  try:
   r.key('\r');r.key(ARROWS['l']);r.key('x')
   assert 'Врата' in r.text()
   cap(r,'auto','широкий город Auto',sym=='unicode')
   for zoom in (1,2):
    r.key('z');cap(r,f'{zoom}x',f'город {zoom}×',sym=='unicode')
  finally:r.close()
