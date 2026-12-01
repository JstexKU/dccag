import itertools
import re
import sys
from concurrent.futures import ProcessPoolExecutor

from cap import Run
from live import ARROWS, ROUTES

SIZES = ((40,24),(60,30),(80,24),(100,35),(120,40),(240,65),(60,80),(160,50))
TITLES = {
    'ru': ('Рыночная площадь','Магистрат','Храм','Золотой Кубок','Орден Рассвета','Драконий Вздох','Северный Олень','Капля Света','Врата'),
    'en': ('Market Square','Magistrate','Shrine','Golden','Order of the Dawn',"Dragon’s Breath",'Stag','Drop of Light','Gate'),
    'be': ('Рыначная плошча','Магістрат','Храм','Залаты Кубак','Ордэн Світання','Драконавы Подых','Паўночны Алень','Кропля Святла','Брама'),
}
GOLD = re.compile(r'(\d+)G')

def check(config):
    theme, lang, symbols, profile = config
    name = '-'.join(config)
    terminal = Run('matrix', name, theme, (160,50), symbols=symbols, profile=profile)
    try:
        terminal.key('\r',.11)
        terminal.key(ARROWS['l'],.09)
        terminal.key('x',.16)
        for _ in range(('ru','en','be').index(lang)):
            terminal.key('l',.08)
        terminal.lang = lang
        for (service, route), title in zip(ROUTES.items(), TITLES[lang]):
            for direction in route: terminal.key(ARROWS[direction],.037)
            terminal.drain(.16)
            screen = terminal.text().replace("'",'’')
            if title not in screen or '[Esc]' not in screen:
                terminal.capture(f'{service}-miss','route or title mismatch',False)
                raise RuntimeError(f'{name}: {service} / {title}: {screen[:320]!r}')
            before = GOLD.findall(screen.splitlines()[0])
            terminal.key('j',.075)
            for w,h in SIZES:
                terminal.w,terminal.h=w,h
                terminal.events.append([len(terminal.raw),'resize',[w,h]])
                terminal.s.resize(h,w)
                terminal.ioctl(w,h)
                terminal.drain(.125)
                view = terminal.text()
                if '[Esc]' not in view: terminal.drain(.45); view = terminal.text()
                terminal.capture(f'{service}-{w}x{h}','resized in building',False)
                if GOLD.findall(view.splitlines()[0])!=before or '[Esc]' not in view or '%!' in view:
                    raise RuntimeError(f'{name}: {service} {w}x{h}: frame/status differs')
            if service != 'gate':
                terminal.key(b'\x1b',.13)
        return name
    finally:
        terminal.close()

if __name__ == '__main__':
    configs = list(itertools.product(('classic','dark-fantasy'),('ru','en','be'),('unicode','ascii'),('rgb','256','16','mono')))
    if '--probe' in sys.argv:
        for lang in TITLES:
            print(check(('dark-fantasy', lang, 'unicode','rgb')),flush=True)
    else:
        if '--retry' in sys.argv:
            from pathlib import Path
            done = {line[5:] for line in Path(sys.argv[-1]).read_text().splitlines() if line.startswith('PASS ')}
            configs = [c for c in configs if '-'.join(c) not in done]
        with ProcessPoolExecutor(max_workers=4) as pool:
            results={pool.submit(check,c):c for c in configs}
            import concurrent.futures
            for task in concurrent.futures.as_completed(results):
                try: print('PASS',task.result(),flush=True)
                except Exception as error: print('FAIL',results[task],error,flush=True)
