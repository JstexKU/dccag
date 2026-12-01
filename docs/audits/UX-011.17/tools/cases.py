from cap import Run
from live import ARROWS, ROUTES

def prepared(name, offer='', state='normal', phase='alchemist'):
    return Run('cases',name,'dark-fantasy',(160,50),ver='fixture',
        fixture=dict(phase=phase, state=state, lang='ru', offer=offer),symbols='unicode')

def balance(terminal, value):
    header = terminal.text().splitlines()[0]
    assert f'{value}G' in header, header

r=prepared('double-enter','elixir')
try:
    balance(r,3000)
    r.capture('before','elixir selected',False)
    r.key(b'\r\r',.35)
    balance(r,2730)
    r.capture('after','two Enter written together',False)
    r.key(b'\r'*10,.35)
    balance(r,2730)
    r.resize(40,24)
    r.key('\r')
    balance(r,2730)
    r.resize(160,50)
    r.key('j')
    r.capture('selected','explicit new selection',False)
    r.key('\r')
    balance(r,2693)
    r.capture('purchase','one more purchase',False)
finally:r.close()

for potion in ('hp','mp','stress'):
    r=prepared(f'stale-{potion}',potion,'stale')
    try:
        r.capture('before','full belt',False)
        r.key('\r')
        balance(r,3000)
        r.capture('after','stale offer rejected',False)
    finally:r.close()

r=Run('cases','auto-live','classic',(120,40),symbols='ascii',profile='256')
try:
    r.key('\r');r.key(ARROWS['l']);r.key('x')
    for name, route in ROUTES.items():
        for direction in route:
            r.key(ARROWS[direction],.047)
        r.drain(.23)
        if name == 'alchemist':
            break
        r.key(b'\x1b')
    assert r.wait('Капля Света',2), r.text()[:1200]
    r.capture('manual','real manual route',False)
    r.key('m',.38)
    r.capture('auto','switched to auto inside service',False)
    r.resize(80,24)
    r.capture('auto-resize','live resize after switching to auto',False)
    r.key('m',.3)
    r.capture('manual-return','returned to manual',False)
finally:r.close()
