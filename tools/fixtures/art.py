"""Produce six completely original synthetic environmental thumbnails for preview-only tests.
They are never sent to Nexus and are not represented as real mod screenshots."""
from pathlib import Path
import random
from PIL import Image,ImageDraw
D=Path(__file__).parent
def out(id,fn,bg,pix=False):
 w,h=240,135;im=Image.new("RGB",(w,h),bg);d=ImageDraw.Draw(im);fn(d,w,h,random.Random(id));im=im.resize((720,405),Image.Resampling.NEAREST if pix else Image.Resampling.BICUBIC);im.save(D/str(id),format="PNG")
def grad(d,w,h,a,b):
 for y in range(h):
  t=y/max(1,h-1);d.line((0,y,w,y),fill=tuple(round(a[k]*(1-t)+b[k]*t) for k in range(3)))
def poly(d,x,fill):d.polygon(x,fill=fill)
def pine(d,x,y,h,c):
 d.rectangle((x-1,y-h//2,x+1,y),fill="#433c34")
 for j in range(3):
  yy=y-h+j*h//5;z=(j+2)*h//7;poly(d,[(x,yy),(x-z,yy+h//2),(x+z,yy+h//2)],c)
def grass(d,r,w,h,colors):
 for _ in range(260):
  x=r.randrange(w);y=r.randrange(95,h);d.line((x,y,x+1,y-2),fill=r.choice(colors))
def green(d,w,h,r):
 grad(d,w,h,(160,197,152),(205,214,150));d.ellipse((165,12,205,52),fill="#f4dc91")
 poly(d,[(0,67),(35,42),(68,53),(110,34),(162,63),(199,45),(240,65),(240,135),(0,135)],"#819b6e")
 d.rectangle((0,80,240,135),fill="#839d56")
 for x in range(-10,250,25):pine(d,x,r.randrange(78,91),r.randrange(25,55),"#456b4c")
 poly(d,[(85,94),(85,59),(112,35),(164,40),(188,63),(188,102)],"#f0e2ac")
 poly(d,[(85,59),(112,35),(137,59),(137,101),(85,94)],"#d6e5a8")
 poly(d,[(112,35),(164,40),(188,63),(137,59)],"#678c70")
 poly(d,[(137,59),(188,63),(188,102),(137,101)],"#b3d7a4")
 for x in (91,105,119,130,149,161,175,184):
  d.line((x,62 if x>137 else 58,x,96),fill="#577e5b",width=2)
 d.line((85,59,137,59,188,63),fill="#486d56",width=2);d.rectangle((107,78,120,96),fill="#527959")
 poly(d,[(104,98),(122,98),(147,135),(89,135)],"#d5bd78")
 grass(d,r,w,h,["#637a3d","#a3b968","#83954b"])
def river(d,w,h,r):
 grad(d,w,h,(144,184,193),(239,213,154))
 poly(d,[(0,60),(56,45),(97,68),(124,42),(166,52),(211,47),(240,65),(240,135),(0,135)],"#819d80")
 d.rectangle((0,78,w,h),fill="#6c995c")
 poly(d,[(0,101),(66,85),(114,92),(156,106),(239,92),(239,135),(0,135)],"#528ea2")
 for _ in range(30):
  x=r.randrange(w);y=r.randrange(105,132);d.line((x,y,x+r.randrange(3,13),y),fill=r.choice(["#8db7b8","#79abb1","#477f8f"]))
 for x in (12,38,176,202,229):pine(d,x,91,40,"#315f48")
 for xx in range(72,165,6):d.rectangle((xx,91,xx+5,108),fill="#aa7e51" if xx%2 else "#c89964")
 d.line((69,88,165,88),fill="#694c37",width=2);d.line((69,104,165,104),fill="#694c37",width=2)
def snow(d,w,h,r):
 grad(d,w,h,(100,138,167),(218,228,226))
 for j in range(3):
  base=75+j*18;pts=[(0,base)]+[(x,r.randrange(max(5,base-60),base)) for x in range(0,241,22)]+[(240,135),(0,135)]
  poly(d,pts,["#aabfc7","#7f9da9","#526f80"][j])
  for x,y in pts[1:-2]:
   poly(d,[(x-14,y+18),(x,y),(x+12,y+21),(x+3,y+13),(x-2,y+17)],"#e6edf0")
 d.rectangle((0,113,w,h),fill="#c3d7dd")
 for x in range(-5,245,18):pine(d,x,r.randrange(120,134),r.randrange(25,55),"#3a5863")
def city(d,w,h,r):
 grad(d,w,h,(32,35,68),(102,49,102));d.polygon([(90,90),(160,90),(240,135),(0,135)],fill="#333c59")
 for i in range(30):
  x=r.randrange(w);bw=r.randrange(10,26);hh=r.randrange(18,85);y=91-hh
  d.rectangle((x,y,x+bw,94),fill=r.choice(["#263145","#34465b","#39344f"]))
  for yy in range(y+5,87,6):
   for xx in range(x+3,x+bw-2,5):
    if r.random()<.68:d.rectangle((xx,yy,xx+1,yy+2),fill=r.choice(["#f3aa62","#65d4c4","#a66ce9"]))
 for x,col in [(27,"#d75bc2"),(62,"#66dad8"),(182,"#f6a46c")]:
  d.rectangle((x,57,x+5,86),fill=col);d.line((x,96,x-13,128),fill=col,width=2)
 for _ in range(65):
  x=r.randrange(w);y=r.randrange(h);d.line((x,y,x-2,y+6),fill="#626a8e")
def cave(d,w,h,r):
 grad(d,w,h,(32,33,40),(88,53,43))
 for j in range(13):
  x=j*20;poly(d,[(x,0),(x+18,0),(x+12,r.randrange(28,58)),(x+6,r.randrange(35,71))],"#262b37")
 for j in range(5):
  x=j*52+8;d.rectangle((x,55,x+6,111),fill="#6f4934");d.ellipse((x-22,40,x+28,96),fill="#bc7440");d.ellipse((x-13,48,x+19,80),fill="#e6b66b");d.rectangle((x,62,x+7,83),fill="#ffc77e");d.line((x,83,x+7,83),fill="#503728",width=3)
 poly(d,[(0,117),(75,99),(155,103),(240,120),(240,135),(0,135)],"#726353")
 for _ in range(75):
  x=r.randrange(w);y=r.randrange(100,h);d.line((x,y,x+2,y),fill=r.choice(["#98826a","#4d4949","#806955"]))
def sunset(d,w,h,r):
 grad(d,w,h,(94,107,170),(255,191,119));d.ellipse((156,19,191,54),fill="#ffda93")
 for j in range(3):
  base=65+j*16;pts=[(0,base)]+[(x,r.randrange(base-30,base+8)) for x in range(0,241,27)]+[(240,135),(0,135)];poly(d,pts,["#a87c91","#7f6876","#665d65"][j])
 poly(d,[(0,111),(47,96),(102,104),(174,86),(240,110),(240,135),(0,135)],"#7e815d")
 for x in range(0,240,15):pine(d,x,r.randrange(113,133),r.randrange(11,30),"#565647")
 grass(d,r,w,h,["#a59b70","#646b50","#c8aa75"])
for id,fn,bg,pix in [(42,green,"#6e8a5a",True),(43,river,"#8696a7",True),(44,snow,"#8297ad",False),(45,city,"#272b42",False),(46,cave,"#413b3e",True),(47,sunset,"#9b8573",False)]:
 out(id,fn,bg,pix)
