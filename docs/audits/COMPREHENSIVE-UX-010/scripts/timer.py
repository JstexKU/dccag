from run import *
r=Run('menu','auto-timer','dark-fantasy',(66,24),manual=False,symbols='unicode')
try:
 cap(r,'start','автостарт меню')
 r.key('2');cap(r,'speed','нажат пресет 2')
 r.drain(15);cap(r,'warning','промежуточный кадр перед автозапуском',True)
 assert r.wait('[Z]',10),r.text()[:240]
 cap(r,'autostart','экспедиция началась без Enter',False)
finally:r.close()
