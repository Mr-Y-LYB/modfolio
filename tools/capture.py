"""Render real application screens and exercise UI; only the Nexus host is a local fixture.
Requires Python 3.10+, Pillow, Playwright, Chromium, and a Go compiler. See README.
"""
import os,sys,pathlib,subprocess,tempfile,time,io,json
from PIL import Image,ImageDraw,ImageFont
from playwright.sync_api import sync_playwright
here=pathlib.Path(__file__).resolve().parents[1]; out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
go=os.environ.get("GO","go");fontp=os.environ.get("MF_FONT","/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc")
f=lambda n:ImageFont.truetype(fontp,n); theme="#163d33"
def slab(img,title,detail,tag):
 a=Image.new("RGB",(1000,668),"#f5f4ed");d=ImageDraw.Draw(a);d.rectangle((0,0,1000,79),fill=theme);d.text((25,9),title,font=f(23),fill="#fbf7e9");d.text((27,48),detail,font=f(13),fill="#ccdbc9");d.text((855,18),tag,font=f(15),fill="#eeb69b");im=img.resize((1000,589),Image.Resampling.LANCZOS);a.paste(im,(0,79));return a
def png(page):return Image.open(io.BytesIO(page.screenshot())).convert("RGB")
def savegif(frames,delays,name):
 frames[0].save(out/name,save_all=True,append_images=frames[1:],duration=delays,loop=0,optimize=True,disposal=2)
with tempfile.TemporaryDirectory() as temp:
 ready=pathlib.Path(temp)/"ready";env={**os.environ,"MODFOLIO_UI_READY":str(ready),"GOFLAGS":"-buildvcs=false"}; srv=subprocess.Popen([go,"test","-count=1","-run","^TestPreviewHarness$"],cwd=here,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 try:
  for _ in range(800):
   if ready.exists():break
   if srv.poll() is not None:raise Exception(srv.stdout.read().decode())
   time.sleep(.05)
  with sync_playwright() as pl:
   br=pl.chromium.launch(executable_path=os.environ.get("MF_CHROME","/usr/bin/chromium"),headless=True,args=["--no-sandbox","--disable-dev-shm-usage","--disable-gpu"]);page=br.new_page(viewport={"width":1250,"height":736},device_scale_factor=1,locale="zh-CN",color_scheme="light");errs=[];page.on("pageerror",lambda exc:errs.append(str(exc)));page.goto(ready.read_text());page.locator("h1").wait_for();page.wait_for_timeout(350);assert page.locator("h1").inner_text()=="发现模组";page.screenshot(path=str(out/"01-工作台.png"))
   frames=[png(page)];hold=[1400]
   for idx in (0,1,2,3,4,5):
    page.locator(f"#nav [data-act=to{idx}]").click()
    for tm,delay in ((25,65),(75,65),(150,90),(245,1250)):
     page.evaluate('t=>{for(const a of document.querySelector("#page").getAnimations()){a.pause();a.currentTime=t}}',tm);frames.append(png(page));hold.append(delay)
   frames=[x.resize((900,530),Image.Resampling.LANCZOS) for x in frames];savegif(frames,hold,"02-全页面动效.gif")
   page.locator("[data-act=fav]").click();page.locator("[data-suggest=stardewvalley]").click();page.locator("[data-act=savefav]").click();page.locator("[data-scope=stardewvalley]").wait_for();page.reload();page.locator("[data-scope=stardewvalley]").click();page.locator("#query").fill("Moonleaf");page.locator("#searchForm button").click();page.locator("[data-hit]").wait_for();page.wait_for_timeout(300);page.screenshot(path=str(out/"06-搜索与游戏分区.png"));page.locator("[data-hit]").click();page.get_by_role("heading",name="模组详情",exact=True).wait_for()
   page.locator("[data-act=to1]").first.click();page.locator("details summary").click();assert "extract" in page.locator("pre").inner_text().lower()
   page.locator("[data-act=files]").click();assert page.locator("dialog").is_visible();page.keyboard.press("Escape");assert not page.locator("dialog").is_visible()
   page.locator("#nav [data-act=to2]").click();page.locator("[data-act=sample]").click();page.get_by_text("Modfolio.Moonleaf",exact=False).first.wait_for();assert page.locator("[data-act=confirm]").is_disabled();page.locator("details summary").click();assert "manifest.json" in page.locator("pre").inner_text()
   page.locator("#nav [data-act=to0]").click();page.locator("#url").fill("https://www.nexusmods.com/stardewvalley/mods/42");page.locator("[data-act=load]").click();assert page.locator("h1").inner_text()=="连接 Nexus 账户"
   page.wait_for_timeout(4300)
   guides=[];texts=[("01  在官方浏览器登录","核对 users.nexusmods.com；在官网输入邮箱或用户名、密码，并按账户配置完成二步验证。"),("02  打开 API Access","登录后在个人设置打开 API Access；也可直接点击此页的官方入口。"),("03  取得个人测试密钥","找到 Personal API Key，按官网提示生成或显示并复制。不要向聊天或第三方发送。"),("04  回到模笺验证","粘贴到本机掩码框并点击验证。本图使用合成测试串；不是已注册应用 SSO。"),("05  核对连接结果","检查显示的账户与会员档，再读取真实模组；离开时点击断开。本页为本地模拟成功响应。")]
   for i in range(4):
    if i:page.locator('[data-act=next]').click()
    if i==3:page.locator("#key").fill("only-a-test-fixture")
    page.wait_for_timeout(280);guides.append(slab(png(page),*texts[i],f"GUIDE 0{i+1}/05"))
   page.locator('[data-act=auth]').click();page.get_by_text("演示账户（模拟验证）",exact=True).wait_for();page.wait_for_timeout(4200);guides.append(slab(png(page),*texts[4],"GUIDE 05/05"));savegif(guides,[2400]*5,"03-官网登录与连接向导.gif")
   poster=Image.new("RGB",(1000,5*340+60),"#edf0e6");pd=ImageDraw.Draw(poster);pd.text((20,12),"模笺  /  完整账户连接流程（含模拟验证）",font=f(22),fill=theme)
   for i,g in enumerate(guides):
    y=60+340*i;poster.paste(g.crop((0,0,1000,79)),(0,y));poster.paste(g.crop((156,213,1000,610)).resize((573,265)),(14,y+78));pd.text((602,y+110),["官网登录：邮箱/用户名 + 密码\n按要求完成双重认证，\n客户端从不代收密码。","官网设置 → API Access\n确认域名，进入个人密钥区域。","个人测试阶段：生成 / 显示\nPersonal API Key 并复制。","返回模笺 → 粘贴 → 验证并连接\n密钥不回显、不持久保存。","核对账户与等级。\n离开时可断开；本图成功态\n是本地合成账户，不是真实登录。"][i],font=f(17),fill=theme,spacing=11)
   poster.save(out/"04-登录步骤长图.png",optimize=True)
   page.locator("#nav [data-act=to5]").click();page.locator("#query").fill("Moonleaf");page.locator("#searchForm button").click();page.locator("[data-hit]").filter(has_text="协议测试条目").wait_for();page.locator("[data-hit]").click();page.get_by_role("heading",name="模组详情",exact=True).wait_for();assert page.locator("#url").input_value().endswith("/42");page.locator("[data-act=load]").click();page.get_by_text("协议测试条目",exact=True).wait_for();assert page.get_by_text("176",exact=True).is_visible();assert page.get_by_role("link",name="查看评论").get_attribute("href").endswith("?tab=posts")
   page.locator("#nav [data-act=to4]").click();page.locator("[data-act=logout]").click();page.locator("#key").wait_for()
   page.locator("#theme").click();page.locator("#nav [data-act=to0]").click();page.wait_for_timeout(4400);page.screenshot(path=str(out/"05-深色工作台.png"));page.keyboard.press("Tab");assert page.evaluate("document.activeElement!==document.body")
   page.emulate_media(reduced_motion="reduce");page.locator("#nav [data-act=to3]").click();assert page.locator("#page").evaluate("el=>el.getAnimations().length")==0
   for w in (390,820,1250):
    page.set_viewport_size({"width":w,"height":736})
    for i in range(6):
     page.locator(f"#nav [data-act=to{i}]").click();assert page.evaluate("document.documentElement.scrollWidth<=window.innerWidth+1"),(w,i)
   assert not errs,errs;print("PASS: six pages, search, game filter and favorites persistence, transition frames, detail disclosure, download warning, sample archive preview + confirm gate, credential validation and logout (mock API), lookup + count + comments, keyboard, dark, reduced motion, 18 responsive combinations.")
   page.locator("#quit").click() if page.locator("#quit").is_visible() else None
   br.close()
 finally:
  if srv.poll() is None:srv.terminate()
