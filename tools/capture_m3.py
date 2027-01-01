"""Visual acceptance for local M3 candidate only. No real Nexus or GitHub account."""
import os,sys,pathlib,subprocess,tempfile,time,io,json,statistics,threading
from PIL import Image,ImageDraw,ImageFont
from playwright.sync_api import sync_playwright
here=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
go=os.environ["GO"];chrome=os.environ["MF_CHROME"];f=lambda n:ImageFont.truetype("/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",n)
raw=[];detail_frames=[]
def shot(page):return Image.open(io.BytesIO(page.screenshot())).convert("RGB")
def gf(frames,holds,name):
 frames=[x.resize((1000,740),Image.Resampling.LANCZOS) for x in frames]
 frames[0].save(out/name,save_all=True,append_images=frames[1:],duration=holds,loop=0,optimize=True,disposal=2)
def wait(p,t):p.get_by_role("heading",name=t,exact=True).first.wait_for()
def nav(p,i):p.locator(f"#nav [data-act=to{i}]").click()
def snap(p,name):p.wait_for_timeout(210);p.screenshot(path=str(out/name))
def motion(p,label,action,condition,filename=None):
 fs=[shot(p)];hs=[500]
 action()
 p.get_by_role("progressbar").first.wait_for(timeout=3000)
 # Record genuine moving frames while the in-flight request is active.
 shape=[]
 times=time.monotonic()
 for _ in range(14):
  if not p.get_by_role("progressbar").count():break
  shape.append(p.evaluate("document.querySelector('.loading-shape path')?getComputedStyle(document.querySelector('.loading-shape path')).d:null"))
  current=shot(p);fs.append(current);hs.append(95)
  if label=="search":
   box=p.evaluate("""()=>{const e=document.querySelector(".loading-shape");if(!e)return null;const r=e.getBoundingClientRect();return {x:r.x,y:r.y}}""")
   if box:
    x,y=round(box["x"]),round(box["y"]);q=current.crop((x-4,y-4,x+52,y+52)).resize((235,235),Image.Resampling.LANCZOS)
    tile=Image.new("RGB",(1000,740),"#f5f1f9");tile.paste(q,(382,220));dd=ImageDraw.Draw(tile);dd.text((45,32),"Material 3 · 实际加载局部",font=f(31),fill="#21164f");dd.text((45,90),"本机模拟请求期间录制，实心九瓣旋转及微幅形变。",font=f(22),fill="#49454f");detail_frames.append(tile)
  p.wait_for_timeout(70)
 condition()
 p.wait_for_timeout(190);fs.append(shot(p));hs.append(1200)
 if filename:gf(fs,hs,filename)
 raw.append({"operation":label,"observed_frames":len(fs),"observed_shape_changed":len(set(shape))>1})
 assert p.get_by_role("progressbar").count()==0
 return fs,hs
with tempfile.TemporaryDirectory() as td:
 ready=pathlib.Path(td)/"ready";env={**os.environ,"MODFOLIO_UI_READY":str(ready),"MODFOLIO_UI_SKIP_TOUR":"1","GOFLAGS":"-buildvcs=false"};srv=subprocess.Popen([go,"test","-count=1","-run","^TestPreviewHarness$"],cwd=here,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 try:
  for _ in range(1000):
   if ready.exists():break
   if srv.poll()!=None:raise Exception(srv.stdout.read().decode())
   time.sleep(.05)
  with sync_playwright() as pl:
   br=pl.chromium.launch(executable_path=chrome,headless=True,args=["--no-sandbox","--disable-dev-shm-usage","--disable-gpu"])
   p=br.new_page(viewport={"width":1280,"height":944},device_scale_factor=1,locale="zh-CN")
   errors=[];externals=[]
   p.on("pageerror",lambda e:errors.append(str(e)))
   # Fixture API supplies an allowlisted host URL; intercept it to original local images only.
   def route_image(route):
    u=route.request.url
    if u.startswith("https://staticdelivery.nexusmods.com/modfolio-fixtures/"):
     n=u.rsplit("/",1)[-1].split(".")[0]
     if n in {"42","43","44","45","46","47"}:return route.fulfill(status=200,content_type="image/png",path=str(here/"tools/fixtures"/n))
    externals.append(u);route.abort()
   p.route("https://**/*",route_image)
   p.goto(ready.read_text());wait(p,"发现模组")
   p.evaluate("""()=>{window.loaderCount=0;new MutationObserver(()=>{if(document.querySelector('[role=progressbar]'))window.loaderCount++}).observe(document.body,{childList:true,subtree:true});}""")
   p.locator("#query").fill("Moonleaf");p.locator('#searchForm button').click();p.locator(".modtile[data-hit]").first.wait_for();p.wait_for_timeout(350)
   assert p.evaluate("window.loaderCount")==0, "loader flashed on fast offline request"
   p.reload();wait(p,"发现模组")
   snap(p,"M3-离线入口.png")
   nav(p,4);wait(p,"连接设置");snap(p,"M3-登录设置.png")
   p.locator("#key").fill("only-a-test-fixture")
   fa,ha=motion(p,"auth",lambda:p.locator('[data-act=auth]').click(),lambda:p.get_by_text("演示账户",exact=True).wait_for(), "M3-登录验证动效.gif")
   p.wait_for_timeout(3700);nav(p,5);p.locator("#query").fill("环境")
   fs,hs=motion(p,"search",lambda:p.locator('#searchForm button').click(),lambda:p.locator('.modtile[data-hit]').first.wait_for(),"M3-搜索加载.gif")
   assert p.locator(".modtile[data-hit]").count()==6
   gf(detail_frames,[150]*len(detail_frames),"M3-加载形变特写.gif")
   p.wait_for_function("Array.from(document.querySelectorAll('.modtile img')).every(i=>i.complete && i.naturalWidth>0)")
   snap(p,"M3-发现与模组网格.png")
   fd,hd=motion(p,"detail",lambda:p.locator('[data-hit="0"]').click(),lambda:wait(p,"模组详情"),"M3-详情加载.gif")
   p.wait_for_function("document.querySelector('.modpic').naturalWidth>0")
   snap(p,"M3-模组详情.png")
   assert "12,840" in p.locator(".stats").inner_text()
   p.locator('[data-act=files]').click();wait(p,"下载前须知");snap(p,"M3-下载提醒.png");p.keyboard.press("Escape")
   nav(p,1);snap(p,"M3-作者手册.png")
   nav(p,2);fzip,hzip=motion(p,"sample",lambda:p.locator('[data-act=sample]').click(),lambda:p.get_by_text("月叶温室（演示）",exact=True).wait_for())
   assert p.locator('[data-act=confirm]').is_disabled();snap(p,"M3-安装工坊.png")
   nav(p,3);snap(p,"M3-传输测速.png")
   p.locator('#update').click();wait(p,"版本与更新")
   fu,hu=motion(p,"update",lambda:p.locator('#updateCheck').click(),lambda:p.get_by_text("发现新版本",exact=True).wait_for(),"M3-更新等待.gif")
   snap(p,"M3-版本更新.png");assert 'v0.1.4-preview.1' in p.locator('#update-result').inner_text()
   p.keyboard.press("Escape")
   gif_frames=fa+fs+fd+fu;gif_holds=ha+hs+hd+hu
   gf(gif_frames,gif_holds,"M3-完整等待与结果.gif")
   # Cancellations: navigation and an explicit cancel must never restore a stale request.
   nav(p,5);p.locator("#query").fill("环境");p.locator('#searchForm button').click();p.get_by_role("progressbar").wait_for();nav(p,4)
   p.wait_for_timeout(2050);wait(p,"连接设置");assert not p.locator('[role=progressbar]').count();assert p.evaluate("pending===null")
   nav(p,5);p.locator('#searchForm button').click();p.get_by_role("progressbar").wait_for();p.locator('[data-act=cancelwait]').click()
   p.wait_for_timeout(2050);assert not p.locator('[role=progressbar]').count();assert p.evaluate("pending===null")
   # Error ends pending and restores previous result view.
   p.locator("#query").fill("故障模拟");p.locator('#searchForm button').click();p.get_by_role("progressbar").wait_for();p.get_by_text("官方 API 503",exact=False).last.wait_for();assert not p.locator('[role=progressbar]').count()
   # Test genuine long pending state after five seconds; never a fabricated percent.
   p.locator("#query").fill("长任务");p.locator('#searchForm button').click();p.locator(".loader-linear").wait_for(timeout=8000)
   assert not p.get_by_role("progressbar").get_attribute("aria-valuenow");p.screenshot(path=str(out/"M3-长等待线性进度.png"));p.locator(".modtile[data-hit]").first.wait_for();assert not p.get_by_role("progressbar").count()
   # Theme and width: actual connected search grid with all synthetic thumbnails.
   p.locator("#query").fill("环境");p.locator('#searchForm button').click();p.locator(".modtile[data-hit]").first.wait_for();p.wait_for_timeout(2000)
   p.locator("#theme").click();snap(p,"M3-深色发现.png")
   p.set_viewport_size({"width":820,"height":944});snap(p,"M3-中宽导航栏.png")
   p.locator("#theme").click();p.set_viewport_size({"width":1280,"height":944})
   p.emulate_media(reduced_motion="reduce");p.locator("#query").fill("环境");p.locator('#searchForm button').click();p.get_by_role("progressbar").wait_for()
   assert p.locator(".loading-shape svg").evaluate("e=>getComputedStyle(e).animationName")== "none"
   assert p.locator(".loading-shape").is_visible();p.locator(".modtile[data-hit]").first.wait_for()
   for w in (390,820,1280):
    p.set_viewport_size({"width":w,"height":944})
    for i in range(6):
     nav(p,i);assert p.evaluate("document.documentElement.scrollWidth<=innerWidth+1"),(w,i)
   p.set_viewport_size({"width":1280,"height":944});p.emulate_media(reduced_motion="no-preference")
   nav(p,5);p.locator("#nav [data-act=to5]").focus();p.keyboard.press("Enter");assert p.locator("#nav [data-act=to5]").evaluate("el=>document.activeElement===el")
   assert p.get_by_role("link",name="反馈问题").get_attribute("href").startswith("https://github.com/Mr-Y-LYB/modfolio/issues/new?")
   assert not externals,externals
   assert not errors,errors
   assert all(x["observed_frames"]>=3 for x in raw),raw
   assert any(x["observed_shape_changed"] for x in raw),raw
   (out/"observations.json").write_text(json.dumps(raw,ensure_ascii=False,indent=2))
   print("PASS: actual search/detail/login/update/ZIP pending; morph observed; 5s linear waiting; navigation and explicit cancel; 503 error; reduced motion; light/dark; six pages × three widths; keyboard focus; all images local. No real accounts or external networking.")
   br.close()
 finally:
  if srv.poll() is None:srv.terminate()
