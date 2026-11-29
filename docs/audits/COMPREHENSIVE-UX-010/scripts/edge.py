from run import *
for sym in ('unicode','ascii'):
 r=Run('fixtures',f'{sym}-market-narrow-purchase','dark-fantasy',(120,40),ver='fixture',fixture='goods',symbols=sym)
 try:
  r.key('\t');cap(r,'selected-wide','первый товар выбран; до сделки',True)
  r.resize(40,24);cap(r,'selected-narrow','тот же выбор, без покупки',True)
  r.key('\r');cap(r,'purchase','нажат Enter при скрытом товаре',True)
  r.resize(120,40);cap(r,'returned','после сделки и resize',True)
 finally:r.close()
for ver in ('current','old'):
 r=Run('core',f'{ver}-dark-fantasy-library-small','dark-fantasy',(40,24),ver=ver,symbols='unicode')
 try:
  r.key('\r');r.key('b');r.key('6');cap(r,'6','шестой раздел',True)
 finally:r.close()
