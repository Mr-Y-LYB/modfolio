"""Actual first-run coach marks, persistence and fixture account linking. No external account."""
import os,sys,pathlib,subprocess,tempfile,time,json,io
from PIL import Image
from playwright.sync_api import sync_playwright
root=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
rows=[];frames=[];durations=[];errors=[];external=[]
titles=["欢迎使用 Modfolio","登录 Nexus 账户","验证并连接","发现模组","收藏游戏分区","查看与下载","作者手册","安装工坊","传输测速","更新与反馈"]
def shot(p,label=None,record=False,hold=110):
 b=p.screenshot()
 if label:(out/label).write_bytes(b)
 if record:frames.append(Image.open(io.BytesIO(b)).convert("RGB").resize((1000,563),Image.Resampling.LANCZOS));durations.append(hold)
def test_bounds(p,w,h):
 p.wait_for_timeout(330)
 box=p.locator("#tourCard").bounding_box();assert box and box["x"]>=0 and box["y"]>=0 and box["x"]+box["width"]<=w+1 and box["y"]+box["height"]<=h+1,(w,h,box,p.locator("#tourTitle").inner_text())
 assert p.locator("#tourNext").is_visible()
 assert p.evaluate("()=>document.documentElement.scrollWidth<=innerWidth+1")
def show(p):p.locator("#tour[open]").wait_for()
def nextstep(p):p.locator("#tourNext").click()
def run_harness(td,seq,prefs):
 ready=pathlib.Path(td)/f"ready-{seq}";env={**os.environ,"MODFOLIO_UI_READY":str(ready),"MODFOLIO_UI_PREFS":str(prefs),"MODFOLIO_UI_SKIP_TOUR":"0","GOFLAGS":"-buildvcs=false"}
 srv=subprocess.Popen([os.environ["GO"],"test","-count=1","-run","^TestPreviewHarness$"],cwd=root,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 for _ in range(1000):
  if ready.exists():return srv,ready.read_text()
  if srv.poll() is not None:raise Exception(srv.stdout.read().decode())
  time.sleep(.05)
 raise Exception("fixture startup timeout")
def wire(p):
 p.on("pageerror",lambda e:errors.append(str(e)))
 def route(r):
  u=r.request.url
  if u.startswith("https://staticdelivery.nexusmods.com/modfolio-fixtures/"):
   n=u.rsplit("/",1)[-1].split(".")[0]
   if n in {"42","43","44","45","46","47"}:return r.fulfill(status=200,content_type="image/png",path=str(root/"tools/fixtures"/n))
  external.append(u);r.abort()
 p.route("https://**/*",route)
def wait_seen(p):
 p.wait_for_function("()=>!tourClosing")
 assert p.evaluate("async()=>!!(await api('state')).tourSeen")
with tempfile.TemporaryDirectory() as td, sync_playwright() as pl:
 prefs=pathlib.Path(td)/"prefs";srv,url=run_harness(td,1,prefs)
 br=pl.chromium.launch(executable_path=os.environ["MF_CHROME"],headless=True,args=["--no-sandbox","--disable-gpu","--disable-dev-shm-usage"])
 try:
  p=br.new_page(viewport={"width":1280,"height":720},locale="zh-CN")
  wire(p);p.goto(url);show(p);test_bounds(p,1280,720)
  assert p.locator("#tourPrev").is_hidden();assert not p.evaluate("async()=>!!(await api('state')).tourSeen")
  assert p.locator("#tourTitle").inner_text()==titles[0]
  shot(p,"Modfolio-导览-欢迎.png",True,900)
  for n in range(1,len(titles)):
   nextstep(p)
   for _ in range(3):shot(p,record=True,hold=85);p.wait_for_timeout(55)
   test_bounds(p,1280,720)
   assert p.locator("#tourTitle").inner_text()==titles[n],(n,p.locator("#tourTitle").inner_text())
   assert p.locator("#tourRing").get_attribute("width")!="0"
   assert p.locator("#tourShade").evaluate("e=>e.clientWidth")>=1279
   if n==1:assert p.locator("#tourExtra a").nth(0).get_attribute("href")=="https://users.nexusmods.com/auth/sign_in";assert p.locator("#tourExtra a").nth(1).get_attribute("href").endswith("?tab=api")
   shot(p,f"Modfolio-导览-{n+1:02d}.png",True,900)
  nextstep(p);p.locator("#tour[open]").wait_for(state="hidden");wait_seen(p)
  assert (prefs/"onboarding-v1.seen").read_text()=="seen\n";p.reload();p.locator("#nav button").first.wait_for();assert not p.locator("#tour").is_visible()
  p.locator("#nav [data-act=to4]").click();shot(p,"Modfolio-连接设置.png")
  p.locator('[data-act=tutorial]').click();show(p);p.keyboard.press("ArrowRight");assert p.locator("#tourTitle").inner_text()==titles[1];p.keyboard.press("ArrowLeft");assert p.locator("#tourTitle").inner_text()==titles[0]
  for _ in range(25):p.keyboard.press("Tab");assert p.evaluate("()=>document.activeElement.closest('#tour')!==null")
  p.keyboard.press("Escape");p.locator("#tour[open]").wait_for(state="hidden");wait_seen(p)
  assert p.locator("#accountForm").is_visible()
  # Key is never reused silently and wrong key has persistent inline error.
  p.locator("#key").fill("invalid-test-fixture");p.locator('[data-act=auth]').click();p.locator("#authMessage").filter(has_text="官方 API 401").wait_for();assert p.locator("#key").input_value()==""
  shot(p,"Modfolio-连接失败.png")
  p.locator("#key").fill("only-a-test-fixture");p.locator('[data-act=auth]').click();p.locator("#accountConnected").get_by_text("演示账户",exact=True).wait_for();shot(p,"Modfolio-连接成功.png")
  p.locator("#update").click();p.locator("#updateCheck").click();p.locator("#update-result").get_by_text("v0.1.4-preview.1 · 开发预览").wait_for();p.keyboard.press("Escape")
  p.locator('[data-act=logout]').click();p.locator("#accountForm").wait_for()
  # Actual small windows + dark/reduced motion.
  for w,h in [(640,480),(800,600),(1280,720),(1920,1080),(390,640)]:
   p.set_viewport_size({"width":w,"height":h})
   p.locator('[data-act=tutorial]').scroll_into_view_if_needed();p.locator('[data-act=tutorial]').click();show(p);assert p.locator("#toast").inner_text()==""
   for n in range(len(titles)):
    test_bounds(p,w,h)
    assert p.locator("#tourTitle").inner_text()==titles[n]
    if n==2 and (w,h)==(640,480):shot(p,"Modfolio-导览-小窗.png")
    nextstep(p)
   p.locator("#tour[open]").wait_for(state="hidden");wait_seen(p);rows.append({"viewport":[w,h],"steps":len(titles),"bounds":True})
  p.set_viewport_size({"width":1280,"height":720});p.locator("#theme").click();p.locator('[data-act=tutorial]').click();show(p);nextstep(p);nextstep(p);test_bounds(p,1280,720);shot(p,"Modfolio-导览-暗色.png")
  p.emulate_media(reduced_motion="reduce");nextstep(p);test_bounds(p,1280,720);assert p.locator("#tourCard").evaluate("e=>getComputedStyle(e).transitionDuration")=="0s" or p.locator("#tourCard").evaluate("e=>getComputedStyle(e).transitionProperty")=="none";assert p.evaluate("()=>document.getAnimations().length===0")
  p.locator("#tourSkip").click();p.locator("#tour[open]").wait_for(state="hidden");wait_seen(p)
  # Restart real fixture server on another localhost port preserving only prefs.
  p.evaluate("async()=>await api('quit')");srv.wait(timeout=10)
  srv,url2=run_harness(td,2,prefs);assert url.split("/#")[0]!=url2.split("/#")[0]
  p.goto(url2);p.locator("#nav button").first.wait_for();assert not p.locator("#tour").is_visible()
  p.locator('#nav [data-act=to4]').click();assert p.locator("#accountForm").is_visible();assert p.locator("#key").input_value()==""
  assert all("only-a-test-fixture" not in q.read_text(errors="ignore") for q in prefs.glob("*") if q.is_file())
  # A different fresh preference directory opens first run; connect shortcut exits to account.
  p.evaluate("async()=>await api('quit')");srv.wait(timeout=10);srv,url3=run_harness(td,3,pathlib.Path(td)/"fresh")
  p.goto(url3);show(p);nextstep(p);nextstep(p);p.locator("#tourConnect").click();p.locator("#tour[open]").wait_for(state="hidden");wait_seen(p);assert p.locator("#key").evaluate("e=>e===document.activeElement")
  assert not errors,errors;assert not external,external
  rows.append({"keyboard_focus":True,"restart_new_origin":True,"skip_persist":True,"full_complete":True,"replay":True,"auth_error_success":True,"preview_update":True,"direct_connect":True,"reduced_motion":True,"dark":True,"zero_external_requests":True})
  frames[0].save(out/"Modfolio-首次导览-实录.gif",save_all=True,append_images=frames[1:],duration=durations,loop=0,optimize=True,disposal=2)
  (out/"onboarding-check.json").write_text(json.dumps(rows,ensure_ascii=False,indent=2))
  print("PASS: 10-step first run, step navigation, actual anchors, five windows, Tab focus, Escape, replay, saved after restart, no key stored, fixture 401/success, preview update, direct connect, dark/reduced motion. No real accounts/external requests.")
 finally:
  if srv.poll() is None:srv.terminate()
  br.close()
