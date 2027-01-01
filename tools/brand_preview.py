"""Render the selected original vector locally; no external image sources."""
from pathlib import Path
import os,sys,io
from PIL import Image,ImageDraw,ImageFont
from playwright.sync_api import sync_playwright
here=Path(__file__).resolve().parents[1];out=Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
with sync_playwright() as pl:
 b=pl.chromium.launch(executable_path=os.environ["MF_CHROME"],headless=True,args=["--no-sandbox","--disable-gpu"])
 p=b.new_page(viewport={"width":1024,"height":1024},device_scale_factor=1)
 def render(path):
  s=path.read_text();p.set_content('<body style="margin:0;background:transparent;">'+s.replace('viewBox="0 0 256 256"','viewBox="0 0 256 256" width="1024" height="1024"')+'</body>');return Image.open(io.BytesIO(p.screenshot(omit_background=True))).convert('RGBA')
 black=render(here/'assets/E-black-preview.svg');blue=render(here/'web/brand.svg');b.close()
blue.resize((256,256),Image.Resampling.LANCZOS).save(here/'assets/Modfolio.png')
sizes=[(16,16),(24,24),(32,32),(40,40),(48,48),(64,64),(128,128),(256,256)]
blue.resize((256,256),Image.Resampling.LANCZOS).save(here/'assets/Modfolio.ico',format='ICO',sizes=sizes)
ico=Image.open(here/'assets/Modfolio.ico')
assert set(sizes)==set(ico.ico.sizes())
f=lambda n:ImageFont.truetype('/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc',n)
sheet=Image.new('RGB',(1320,850),'#F8FAFF');d=ImageDraw.Draw(sheet)
d.text((36,28),'Modfolio · E 标志 / 蓝白配色对照',font=f(33),fill='#173054')
d.text((36,84),'保留白色标志的全部轮廓与比例，只调整品牌底色和界面配色。',font=f(20),fill='#465368')
d.rounded_rectangle((38,133,644,480),radius=24,fill='#E9EFF8')
d.rounded_rectangle((676,133,1282,480),radius=24,fill='#E9EFF8')
for im,x,lab in [(black,210,'原黑底'),(blue,848,'建议蓝底 · #1D5FC7')]:
 small=im.resize((260,260),Image.Resampling.LANCZOS);sheet.paste(small,(x,155),small);d.text((x,431),lab,font=f(21),fill='#192130')
d.text((38,502),'Windows 图标多分辨率实渲（原始尺寸）',font=f(22),fill='#173054')
d.rounded_rectangle((38,542,1282,675),radius=18,fill='#FFFFFF')
d.rounded_rectangle((38,699,1282,832),radius=18,fill='#182434')
for (bg,y,fg) in [('#FFFFFF',558,'#192130'),('#182434',715,'#E6EDF8')]:
 d.text((62,y+35),'浅色' if y<600 else '深色',font=f(17),fill=fg)
 for i,size in enumerate([16,24,32,40,48,64,128]):
  x=150+i*153;frame=ico.ico.getimage((size,size)).convert('RGBA')
  # Render at nominal pixel sizes; 128 shows cropped panel? panel is 133 high, place center.
  show=frame if size<=64 else frame.resize((96,96),Image.Resampling.LANCZOS)
  sheet.paste(show,(x+(105-show.width)//2,y+(85-show.height)//2),show)
  d.text((x+28,y+92),str(size)+' px'+(' (*)' if size==128 else ''),font=f(14),fill=fg)
d.text((980,830),'(*) 128px 样张缩至 96px 排版',font=f(12),fill='#465368')
sheet.save(out/'Modfolio-E-黑蓝对照与Windows尺寸.png',optimize=True)
blue.resize((512,512),Image.Resampling.LANCZOS).save(out/'Modfolio-E-blue-icon.png')
print('Rendered original mark as 8-size ICO:',sorted(ico.ico.sizes()))
