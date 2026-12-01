from cap import *
ARROWS={d:f'\x1b[{k}' for d,k in zip('udrl','ABCD')}
ROUTES=dict(json.loads(next(l for l in (Path(__file__).resolve().parent/'routes.txt').read_text().splitlines() if l.startswith('AUDIT_ROUTE=')).split('=',1)[1]))
RU=('Рыночная площадь','Магистрат','Храм','Золотой Кубок','Орден Рассвета','Драконий Вздох','Северный Олень','Капля Света','Врата')
def live():
 r=Run('pty','live-town','dark-fantasy',(120,40),symbols='unicode')
 try:
  r.key('\r');r.key(ARROWS['l']);r.key('x')
  assert r.wait('Врата',2)
  r.capture('city','вход через выход подземелья',False)
  for (name,path),marker in zip(ROUTES.items(),RU):
   for direction in path:r.key(ARROWS[direction],.037)
   assert r.wait(marker,2), (name,r.text()[:240])
   r.capture(name,'вход в заведение',True)
   if name=='market':
    r.key('\t');r.capture('market-select','выбрана секция покупки',False)
    r.resize(40,24);r.capture('market-narrow','уменьшение при выборе',True)
    r.resize(120,40)
   if name=='alchemist':
    r.key('l');r.lang='en';r.capture('alchemist-live-en','L внутри заведения',True)
    r.key('l');r.lang='be';r.capture('alchemist-live-be','L внутри заведения',True)
    r.key('l');r.lang='ru'
   if name=='gate':
    r.key('2');r.capture('gate-empty','недоступная тренировка',False)
    r.key('1');r.key('\r');r.capture('gate-return','возврат в подземелье',True)
    break
   r.key(b'\x1b')
 finally:r.close()
if __name__=='__main__':live()
