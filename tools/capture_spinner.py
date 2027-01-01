"""Record the live, original SVG loader while a synthetic request is pending."""
import os,sys,pathlib,subprocess,tempfile,time,io
from PIL import Image,ImageDraw,ImageFont
from playwright.sync_api import sync_playwright
root=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True);font=lambda n:ImageFont.truetype('/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc',n)
with tempfile.TemporaryDirectory() as td:
 ready=pathlib.Path(td)/"ready";env={**os.environ,"MODFOLIO_UI_READY":str(ready),"MODFOLIO_UI_SKIP_TOUR":"1","GOFLAGS":"-buildvcs=false"}
 srv=subprocess.Popen([os.environ["GO"],"test","-count=1","-run","^TestPreviewHarness$"],cwd=root,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 try:
  for i in range(800):
   if ready.exists():break
   if srv.poll() is not None:raise Exception(srv.stdout.read().decode())
   time.sleep(.05)
  with sync_playwright() as pl:
   b=pl.chromium.launch(executable_path=os.environ["MF_CHROME"],headless=True,args=["--no-sandbox","--disable-gpu","--disable-dev-shm-usage"])
   p=b.new_page(viewport={"width":1280,"height":720},device_scale_factor=1,locale="zh-CN")
   def image_route(r):
    u=r.request.url
    if u.startswith("https://staticdelivery.nexusmods.com/modfolio-fixtures/"):
     n=u.rsplit("/",1)[-1].split(".")[0]
     if n in {"42","43","44","45","46","47"}:return r.fulfill(status=200,content_type="image/png",path=str(root/"tools/fixtures"/n))
    r.abort()
   p.route("https://**/*",image_route)
   p.goto(ready.read_text());p.locator('#nav [data-act=to4]').click();p.locator("#key").fill("only-a-test-fixture");p.locator('[data-act=auth]').click();p.get_by_text("演示账户",exact=True).wait_for()
   p.wait_for_timeout(3700);p.locator('#nav [data-act=to5]').click();p.locator("#query").fill("长任务")
   p.locator('#searchForm button').click()
   shape=p.locator(".loading-shape");shape.wait_for(timeout=2500)
   p.screenshot(path=str(out/"v012-实际加载布局.png"))
   # Play the real CSS animations at fixed time samples while the real request is in flight.
   # Crop only the original rendered SVG, then magnify for easing review.
   frames=[]; crop=shape.bounding_box()
   for i in range(40):
    if not shape.count():break
    shape.evaluate("(e,t)=>{for(const a of e.getAnimations({subtree:true})){a.pause();a.currentTime=t}}",i*40)
    if not shape.count():break
    src=Image.open(io.BytesIO(p.screenshot(clip=crop,timeout=1000))).convert("RGB").resize((230,230),Image.Resampling.LANCZOS)
    canvas=Image.new("RGB",(720,340),"#F8FAFF");d=ImageDraw.Draw(canvas);d.text((24,12),"Modfolio · 实际 SVG 加载动效",font=font(22),fill="#092E72");canvas.paste(src,(245,55));d.text((232,294),"正在搜索模组…",font=font(18),fill="#465368");frames.append(canvas)
   assert len(frames)>=16,len(frames)
   frames[0].save(out/"v012-九瓣加载动效特写.gif",save_all=True,append_images=frames[1:],duration=40,loop=0,optimize=True,disposal=2)
   print("Recorded",len(frames),"actual CSS animation frames; pending request and no numeric progress.")
   b.close()
 finally:
  if srv.poll() is None:srv.terminate()
