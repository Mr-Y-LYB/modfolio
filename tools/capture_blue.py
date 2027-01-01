"""Render the actual blue-white UI candidate using the synthetic account and local images."""
import os,sys,pathlib,subprocess,tempfile,time
from playwright.sync_api import sync_playwright
root=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory() as td:
 ready=pathlib.Path(td)/"ready";env={**os.environ,"MODFOLIO_UI_READY":str(ready),"MODFOLIO_UI_SKIP_TOUR":"1","GOFLAGS":"-buildvcs=false"}
 srv=subprocess.Popen([os.environ["GO"],"test","-count=1","-run","^TestPreviewHarness$"],cwd=root,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 try:
  for i in range(800):
   if ready.exists():break
   if srv.poll() is not None:raise Exception(srv.stdout.read().decode())
   time.sleep(.05)
  with sync_playwright() as pl:
   b=pl.chromium.launch(executable_path=os.environ["MF_CHROME"],headless=True,args=["--no-sandbox","--disable-gpu"])
   p=b.new_page(viewport={"width":1280,"height":944},locale="zh-CN")
   def route(r):
    u=r.request.url
    if u.startswith("https://staticdelivery.nexusmods.com/modfolio-fixtures/"):
     n=u.rsplit("/",1)[-1].split(".")[0]
     if n in {"42","43","44","45","46","47"}:return r.fulfill(status=200,content_type="image/png",path=str(root/"tools/fixtures"/n))
    r.abort()
   p.route("https://**/*",route);p.goto(ready.read_text())
   p.get_by_role("heading",name="发现模组").wait_for()
   assert p.title()=="Modfolio" and p.locator(".brand strong").inner_text()=="Modfolio"
   assert p.locator(".brand-icon").evaluate("e=>e.complete&&e.naturalWidth>0")
   p.locator('#nav [data-act=to4]').click();p.locator("#key").fill("only-a-test-fixture");p.locator('[data-act=auth]').click();p.get_by_text("演示账户",exact=True).wait_for();p.wait_for_timeout(3700)
   p.locator('#nav [data-act=to5]').click();p.locator("#query").fill("环境");p.locator('#searchForm button').click();p.locator(".loading-shape").wait_for();p.wait_for_timeout(180);p.screenshot(path=str(out/"Modfolio-蓝白九瓣加载.png"))
   p.locator(".modtile[data-hit]").first.wait_for();p.wait_for_function("Array.from(document.querySelectorAll('.modtile img')).every(i=>i.complete&&i.naturalWidth>0)");p.wait_for_timeout(250)
   p.screenshot(path=str(out/"Modfolio-蓝白首页.png"))
   p.locator('#theme').click();p.wait_for_timeout(400);p.screenshot(path=str(out/"Modfolio-深色蓝.png"))
   p.locator('#theme').click();p.set_viewport_size({"width":640,"height":480});p.wait_for_timeout(400)
   assert p.evaluate("document.documentElement.scrollWidth<=innerWidth+1")
   p.screenshot(path=str(out/"Modfolio-蓝白小窗.png"))
   p.set_viewport_size({"width":1280,"height":944});p.locator("#update").click();assert p.locator('.versionline strong').inner_text()=="Modfolio";p.wait_for_timeout(250);p.screenshot(path=str(out/"Modfolio-英文名版本窗口.png"))
   print("PASS: UI brand name, title, actual SVG asset, light/dark, blue loading, short window and version window.")
   b.close()
 finally:
  if srv.poll() is None:srv.terminate()
