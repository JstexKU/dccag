import os
from pathlib import Path
import csv
from PIL import Image, ImageDraw, ImageFont
root=Path(os.environ.get('AUDIT_OUT', str(Path(os.environ.get('AUDIT_WORK','.'))/'audit-output')))
sources=root/'screenshots/native'
out=root/'screenshots/comparisons'
out.mkdir(parents=True,exist_ok=True)
font=ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf',15)
versions=('4ce4457','2b0c9f7','8186da8')
states=('initial','partial','full')
for n in range(1,12):
 # Work on the fixed native terminal/map region. The source PNGs remain intact.
 crops=[[Image.open(sources/f'{v}-{n:02}-{s}.png').convert('RGB').crop((0,23,1068,540)) for v in versions] for s in states]
 cw,ch=crops[0][0].size
 result=Image.new('RGB',(cw*3+32,ch*3+96),'#25272a')
 draw=ImageDraw.Draw(result)
 for row,s in enumerate(states):
  for i,v in enumerate(versions):
   x=8+i*(cw+8);y=8+row*(ch+29)
   draw.text((x,y),f'{n:02}  {s}  {v}',font=font,fill='white')
   result.paste(crops[row][i],(x,y+24))
 result.save(out/f'biome-{n:02}.png',optimize=True)
