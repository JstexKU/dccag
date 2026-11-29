from cap import *
from multiprocessing import Process
ARROWS={d:f'\x1b[{k}' for d,k in zip('udrl','ABCD')}
SIZES=[(39,23),(40,24),(50,24),(60,30),(80,24),(100,35),(120,40),(160,50),(200,50),(240,65),(320,75),(60,80),(120,24),(79,24),(81,24),(55,40),(56,40),(119,27),(120,27),(120,28),(139,110),(140,110)]
def cap(r,label,state='',image=False):
 r.capture(label,state,image)
def town(theme,symbols='unicode',seed=42,ver='current',profile='rgb',visit=False):
 r=Run('town',f'{ver}-{theme}-{symbols}-{seed}-{profile}-town',theme,(240,65),symbols=symbols,seed=seed,ver=ver,profile=profile)
 try:
  r.key('\r');r.key(ARROWS['l']);r.key('x')
  assert 'Врата' in r.text(), r.text()[:300]
  cap(r,'auto','автоматический масштаб',False)
  for s in (1,2):
   r.key('z')
   assert f'[Z] {s}x' in r.text()
   cap(r,f'{s}x',f'город с подхода к Вратам, масштаб {s}×',theme=='dark-fantasy' and profile=='rgb')
  if not visit:return
  r.resize(120,40)
  routes=next(l for l in (Path(__file__).with_name('routes.txt')).read_text().splitlines() if l.startswith('AUDIT_ROUTE='))
  markers=('Рыночная площадь','Магистрат Столицы','Храм Вечного Рассвета','Золотой Кубок','Орден Рассвета','Драконий Вздох','Северный Олень','Капля Света','самый глубокий этаж')
  for (n,path),marker in zip(json.loads(routes.split('=',1)[1]),markers):
   for d in path:r.key(ARROWS[d],.040)
   assert r.wait(marker,2), (n,r.text()[:320])
   cap(r,n,'вход через дверь, 50G',True)
   if n=='market':
    r.key('\t');r.key('j');cap(r,'market-selected','смена секции и позиции')
   if n=='gate':
    r.key('2');cap(r,'gate-training','обучение при пустом списке этажей')
    r.key('1');cap(r,'gate-continue','продолжение спуска из Врат')
    break
   r.key(esc)
 finally:r.close()
def cores(theme,symbols,ver='current'):
 name=f'{ver}-{theme}-{symbols}'
 r=Run('core',name,theme,manual=False,ver=ver,symbols=symbols)
 try:
  for lg in ('ru','en','be'):
   r.lang=lg;cap(r,'menu-'+lg,'авто, исходные настройки',lg=='ru');r.key('l')
  for k in 'uvuv':
   r.key(k);cap(r,'toggle-'+str(len(r.frames)),'временное переключение V/U')
  r.key('c');cap(r,'creator','редактор героя',True)
  r.key('Ўладзіслаў');cap(r,'creator-name','белорусское имя',False)
  r.key(b'\x14');r.key(b'\x0e');cap(r,'creator-party','случайный отряд, второй слот',True)
  r.key(esc);r.key('\r');r.key(' ');cap(r,'dungeon','авто на паузе',True)
  for k,n in [('h','character'),('e','armory'),('i','codex'),('b','library'),('t','tactics'),('s','stats')]:
   r.key(k);cap(r,n,'реальный экран',True)
   if n in ('codex','library'):
    for i in range(1,8 if n=='codex' else 7):
     r.key(str(i));cap(r,f'{n}-{i}',f'категория {i}')
    r.key('j');cap(r,n+'-scroll','прокрутка/выбор')
   if n=='tactics':
    for i in range(1,9):r.key('j');cap(r,f'tactics-{i}',f'позиция {i+1}')
   r.key(esc)
  for _ in range(130):
   if 'ВРАЖЕСКАЯ СТАЯ' in r.text() or any(l.startswith(('Цель:', '▶ Цель:', '> Цель:', '⚔ Цель:')) for l in r.text().splitlines()):break
   r.key('n',.065)
  cap(r,'auto-combat','пошаговый вход',True)
  r.key('m')
  assert r.wait('[A]',5), r.text()[-400:]
  cap(r,'manual-combat','ручной ход',True)
  r.key(ARROWS['r']);cap(r,'focus','следующая цель')
  for w,h in ((40,24),(60,80),(120,24),(120,40)):
   r.resize(w,h);cap(r,f'combat-{w}x{h}','тот же ход, resize',True)
  r.key('a',.4);cap(r,'attack','действие после resize')
  r.key('m');r.key('2')
  for i in range(6):r.key('+',.055)
  r.drain(3)
  cap(r,'later','после ускорения',True)
 finally:r.close()
def layout(theme,symbols):
 r=Run('responsive',f'{theme}-{symbols}-sizes',theme,symbols=symbols)
 try:
  r.key('\r')
  for w,h in SIZES:
   r.resize(w,h)
   cap(r,f'dungeon-{w}x{h}','resize без перезапуска',theme=='dark-fantasy' and symbols=='unicode' and (w,h) in SIZES[:13])
   if w>=40 and h>=24:
    r.key('i');r.key('7');cap(r,f'codex-{w}x{h}','выбрана вкладка 7',False);r.key(esc)
 finally:r.close()
 r=Run('menu',f'{theme}-{symbols}-menu-sizes',theme,symbols=symbols)
 try:
  for w,h in (SIZES[0],SIZES[1],SIZES[2],(65,24),(66,24),(79,24),(80,24),(119,27),(120,27),(120,28),(120,40),(240,65)):
   r.resize(w,h);cap(r,f'menu-{w}x{h}','resize меню',theme=='dark-fantasy' and symbols=='unicode' and w in (40,66,120,240))
 finally:r.close()
def prof(theme,symbols):
 for profile in ('rgb','256','16','mono'):
  r=Run('profiles',f'{theme}-{symbols}-{profile}',theme,profile=profile,symbols=symbols)
  try:
   cap(r,'menu','профиль');r.key('\r');cap(r,'dungeon','профиль',profile=='mono');r.key('h');cap(r,'character','профиль')
  finally:r.close()
def language(symbols):
 r=Run('profiles',f'{symbols}-languages','dark-fantasy',(80,24),symbols=symbols)
 try:
  r.key('\r')
  for l in ('ru','en','be'):
   r.lang=l
   for k,n in [('h','character'),('b','library'),('i','codex'),('e','armory')]:
    r.key(k);cap(r,f'{l}-{n}','локализация');r.key(esc)
   cap(r,'dungeon-'+l,'локализация');r.key('l')
 finally:r.close()
if __name__=='__main__':
 combos=[(t,s) for t in ('classic','dark-fantasy') for s in ('unicode','ascii')]
 jobs=[(f,a) for f in (cores,layout,prof) for a in combos]+[(language,(s,)) for s in ('unicode','ascii')]+[(town,('dark-fantasy','unicode',42,'current','rgb',True)),(town,('dark-fantasy','ascii',42,'current','rgb',False)),(town,('dark-fantasy','unicode',42,'before','rgb',False)),(town,('dark-fantasy','unicode',43)),(town,('dark-fantasy','unicode',44)),(town,('dark-fantasy','ascii',42,'current','mono',False))]
 for i in range(0,len(jobs),6):
  ps=[Process(target=f,args=a) for f,a in jobs[i:i+6]]
  for p in ps:p.start()
  for p in ps:p.join()
  for p,(f,a) in zip(ps,jobs[i:i+6]):
   if p.exitcode:print('FAILED',f.__name__,a,flush=True)
