"""Exercise real app at representative Windows client-area sizes and display scales.
Browser CSS viewport + device scale factor is used; this is not native Windows testing."""
import os,sys,pathlib,subprocess,tempfile,time,json
from playwright.sync_api import sync_playwright
from PIL import Image,ImageDraw,ImageFont
root=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
sizes=[(640,480),(800,600),(1280,720),(1920,1080),(2560,1440)]
rows=[];issues=[]
with tempfile.TemporaryDirectory() as td:
 ready=pathlib.Path(td)/"ready";env={**os.environ,"MODFOLIO_UI_READY":str(ready),"MODFOLIO_UI_SKIP_TOUR":"1","GOFLAGS":"-buildvcs=false"}
 srv=subprocess.Popen([os.environ["GO"],"test","-count=1","-run","^TestPreviewHarness$"],cwd=root,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 try:
  for i in range(800):
   if ready.exists():break
   if srv.poll() is not None:raise Exception(srv.stdout.read().decode())
   time.sleep(.05)
  with sync_playwright() as pl:
   br=pl.chromium.launch(executable_path=os.environ["MF_CHROME"],headless=True,args=["--no-sandbox","--disable-gpu","--disable-dev-shm-usage"])
   initial=ready.read_text()
   def setup(page):
    page.on("pageerror",lambda e:issues.append(str(e)))
    def route(r):
     u=r.request.url
     if u.startswith("https://staticdelivery.nexusmods.com/modfolio-fixtures/"):
      n=u.rsplit("/",1)[-1].split(".")[0]
      if n in {"42","43","44","45","46","47"}:return r.fulfill(status=200,content_type="image/png",path=str(root/"tools/fixtures"/n))
     r.abort()
    page.route("https://**/*",route)
   def nav(p,i):p.locator(f"#nav [data-act=to{i}]").click()
   def check_page(p,w,h,i):
    sw=p.evaluate("document.documentElement.scrollWidth")
    assert sw<=w+1,(w,h,i,"overflow",sw)
    assert p.locator("#nav [aria-current=page]").count()==1
    assert not p.locator("[role=progressbar]").count()
   def check_dialog(p,w,h):
    d=p.locator("#dialog");assert d.is_visible()
    box=d.bounding_box()
    assert box["x"]>=-1 and box["y"]>=-1 and box["x"]+box["width"]<=w+1 and box["y"]+box["height"]<=h+1,(w,h,"dialog",box)
    assert p.evaluate("document.documentElement.scrollWidth")<=w+1
    p.locator("#close").scroll_into_view_if_needed()
    p.keyboard.press("Escape");assert not d.is_visible()
   p=br.new_page(viewport={"width":1280,"height":720},locale="zh-CN")
   setup(p);p.goto(initial);nav(p,4);p.locator("#key").fill("only-a-test-fixture");p.locator('[data-act=auth]').click();p.get_by_text("演示账户",exact=True).wait_for();p.wait_for_timeout(3700)
   nav(p,5);p.locator("#query").fill("环境");p.locator('#searchForm button').click();p.locator(".modtile[data-hit]").first.wait_for();p.locator(".modtile img").first.wait_for();p.wait_for_timeout(250)
   for w,h in sizes:
    p.set_viewport_size({"width":w,"height":h})
    # each of six actual routes at every requested window size
    for i in (0,1,2,3,4,5):nav(p,i);check_page(p,w,h,i)
    p.wait_for_timeout(220)
    p.screenshot(path=str(out/f"v012-Windows-{w}x{h}.png"))
    grid=p.locator(".modgrid").evaluate("x=>({columns:getComputedStyle(x).gridTemplateColumns.split(' ').length,width:x.clientWidth})")
    pageHeight=p.evaluate("document.documentElement.scrollHeight")
    p.locator("#update").click();check_dialog(p,w,h)
    # start the real fixture-backed search, cancel by switching pages at this size.
    nav(p,5);p.locator("#query").fill("环境");p.locator('#searchForm button').click();p.get_by_role("progressbar").wait_for()
    box=p.locator(".loading-shape").bounding_box();assert box and box["width"]>=40
    if (w,h) in [(640,480),(1920,1080)]:p.screenshot(path=str(out/f"v012-等待-{w}x{h}.png"))
    nav(p,4);assert not p.locator("[role=progressbar]").count()
    p.wait_for_timeout(1850);assert p.get_by_role("heading",name="连接设置").is_visible()
    nav(p,5);p.locator('[data-hit="0"]').click();p.get_by_role("heading",name="模组详情").wait_for()
    p.get_by_role("button",name="下载文件").click();wait=p.get_by_role("heading",name="下载前须知");wait.wait_for()
    cta=p.get_by_role("link",name="前往官网下载");cta.scroll_into_view_if_needed()
    assert cta.is_visible();check_dialog(p,w,h)
    nav(p,5)
    rows.append({"width":w,"height":h,"pages":6,"grid_columns":grid["columns"],"document_height":pageHeight,"modal":True,"actual_pending_cancel":True})
   # DPI simulations with high-DPI pixel dimensions and corresponding smaller logical viewport.
   for pixel_w,pixel_h,dpi in [(800,600,1.25),(1920,1080,1.5),(2560,1440,2.0)]:
    w,h=int(pixel_w/dpi),int(pixel_h/dpi)
    q=br.new_page(viewport={"width":w,"height":h},device_scale_factor=dpi,locale="zh-CN")
    setup(q);q.goto(initial);q.get_by_role("heading",name="发现模组").wait_for()
    for i in range(6):nav(q,i);check_page(q,w,h,i)
    q.locator("#update").click();check_dialog(q,w,h)
    rows.append({"physical":[pixel_w,pixel_h],"scale":dpi,"css":[w,h],"pages":6,"modal":True})
    q.close()
   # Rapid window resizes/fast route changes and theme clicks: no lingering motion/state.
   p.set_viewport_size({"width":640,"height":480})
   p.evaluate("""()=>{let b=document.querySelectorAll("#nav button");for(let i=0;i<30;i++)b[i%6].click();document.querySelector('#nav [data-act=to5]').click()}""")
   p.wait_for_timeout(450);assert p.locator('#nav [aria-current=page]').get_attribute("data-act")=="to5"
   left=p.evaluate("""document.getAnimations().map(a=>({state:a.playState,name:a.animationName||a.transitionProperty||"svg",target:a.effect?.target?.className?.baseVal||a.effect?.target?.className,fill:a.effect?.getTiming()?.fill}))""");assert not left,left
   p.locator("#theme").evaluate("b=>{b.click();b.click();b.click();b.click()}")
   p.wait_for_timeout(380)
   dark=p.evaluate("document.documentElement.hasAttribute('data-dark')")
   assert p.locator("#theme svg").get_attribute("data-glyph")==("sun" if dark else "moon")
   assert not issues,issues
   rows.append({"rapid_navigation_clicks":31,"fast_theme_clicks":4,"no_lingering_animations":True})
   (out/"windows-layout-check.json").write_text(json.dumps(rows,ensure_ascii=False,indent=2))
   print("PASS: 5 client sizes × 6 routes; 3 DPI profiles × 6 routes; modal bounds, download review scroll, genuine pending + cancel, rapid nav/theme, no horizontal overflow.")
   br.close()
 finally:
  if srv.poll() is None:srv.terminate()
