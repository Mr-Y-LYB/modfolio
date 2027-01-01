"""Capture current real UI and actual SVG paths/animations. Only external API replies are fixtures."""
import os,sys,pathlib,subprocess,tempfile,time,io
from PIL import Image,ImageDraw,ImageFont
from playwright.sync_api import sync_playwright
here=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(sys.argv[1]).resolve()
out.mkdir(parents=True,exist_ok=True);go=os.environ.get("GO","go")
fontp=os.environ.get("MF_FONT","/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc")
f=lambda n:ImageFont.truetype(fontp,n)
def shot(p):
 return Image.open(io.BytesIO(p.screenshot())).convert("RGB")
def gif(frames,delays,name):
 frames=[x.resize((950,570),Image.Resampling.LANCZOS) if x.size!=(950,570) else x for x in frames]
 frames[0].save(out/name,save_all=True,append_images=frames[1:],duration=delays,loop=0,optimize=True,disposal=2)
def step(p,sel,ms):
 p.evaluate('([s,t])=>{for(const e of document.querySelectorAll(s)){for(const a of e.getAnimations({subtree:true})){a.pause();a.currentTime=t}}}',[sel,ms])
def wait_title(p,s):
 p.get_by_role("heading",name=s,exact=True).first.wait_for()
with tempfile.TemporaryDirectory() as td:
 ready=pathlib.Path(td)/"ready";env={**os.environ,"MODFOLIO_UI_READY":str(ready),"GOFLAGS":"-buildvcs=false"};srv=subprocess.Popen([go,"test","-count=1","-run","^TestPreviewHarness$"],cwd=here,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 try:
  for _ in range(900):
   if ready.exists():break
   if srv.poll()!=None:raise Exception(srv.stdout.read().decode())
   time.sleep(.05)
  with sync_playwright() as pl:
   browser=pl.chromium.launch(executable_path=os.environ.get("MF_CHROME","/usr/bin/chromium"),headless=True,args=["--no-sandbox","--disable-dev-shm-usage","--disable-gpu"])
   p=browser.new_page(viewport={"width":1200,"height":720},device_scale_factor=1,locale="zh-CN")
   errs=[];p.on("pageerror",lambda e:errs.append(str(e)))
   p.goto(ready.read_text());wait_title(p,"发现模组")
   p.wait_for_timeout(240);p.screenshot(path=str(out/"01-发现页.png"))
   frames=[shot(p)];hold=[950]
   for i in (0,1,2,3,4,5):
    p.locator(f"#nav [data-act=to{i}]").click()
    for t,ms in ((12,70),(78,90),(160,130),(330,900)):
     step(p,"#page,#nav",t);frames.append(shot(p));hold.append(ms)
   gif(frames,hold,"02-六页切换.gif")
   p.locator('[data-act=fav]').click();p.locator('[data-suggest=stardewvalley]').click();p.locator('[data-act=savefav]').click();p.locator('[data-scope=stardewvalley]').wait_for();p.reload();p.locator('[data-scope=stardewvalley]').click()
   p.locator('#query').fill('Moonleaf');p.locator('#searchForm button').click();p.locator('[data-hit]').wait_for();p.wait_for_timeout(200);p.screenshot(path=str(out/"03-搜索与收藏.png"))
   p.locator('[data-hit]').click();wait_title(p,"模组详情");p.wait_for_timeout(220);p.screenshot(path=str(out/"04-模组详情.png"))
   p.locator('#nav [data-act=to1]').click();p.locator("details summary").click();assert "Extract" in p.locator("pre").inner_text()
   p.locator('#nav [data-act=to2]').click();p.locator('[data-act=sample]').click();p.get_by_text("月叶温室（演示）",exact=True).wait_for();assert p.locator('[data-act=confirm]').is_disabled();p.locator('details summary').first.click();assert 'manifest.json' in p.locator('pre').inner_text()
   p.locator('#nav [data-act=to5]').click();p.locator('#query').fill('https://www.nexusmods.com/stardewvalley/mods/42');p.locator('#searchForm button').click();wait_title(p,"连接设置")
   p.wait_for_timeout(300);login=[]
   for i in range(4):
    if i:p.locator('[data-act=next]').click()
    if i==3:p.locator('#key').fill('only-a-test-fixture')
    p.wait_for_timeout(220);login.append(shot(p))
   p.locator('[data-act=auth]').click();p.wait_for_selector('h2:has-text("协议测试条目")');wait_title(p,"模组详情")
   assert p.get_by_text('176',exact=True).is_visible()
   assert p.get_by_role('link',name='评论').get_attribute("href").endswith("?tab=posts")
   p.locator('[data-act=files]').click();p.locator('dialog').wait_for();assert "下载前须知" in p.locator('#sheet').inner_text();p.keyboard.press("Escape");assert not p.locator('dialog').is_visible()
   p.locator('#nav [data-act=to4]').click();p.get_by_text("演示账户（模拟验证）",exact=True).last.wait_for();p.wait_for_timeout(3700);login.append(shot(p));gif(login,[1800]*5,"05-简化连接步骤.gif")
   p.get_by_role("button",name="断开连接").click();p.locator("#key").wait_for();p.wait_for_timeout(3700)
   # Capture update review including real confirmation and sanitized synthetic release.
   p.locator('#update').click();wait_title(p,"版本与更新");p.wait_for_timeout(210)
   p.screenshot(path=str(out/"06-更新窗口.png"));uf=[shot(p)];ud=[900]
   p.locator('#updateCheck').click();p.get_by_text("发现新版本",exact=True).wait_for()
   p.wait_for_timeout(160);assert 'v0.1.2' in p.locator('#update-result').inner_text();uf.append(shot(p));ud.append(1700)
   # Template is a draft open link, no issue is submitted or external page navigated.
   p.keyboard.press("Escape")
   href=p.get_by_role("link",name="反馈问题").get_attribute("href");assert href.startswith("https://github.com/Mr-Y-LYB/modfolio/issues/new?");assert "only-a-test-fixture" not in href
   assert p.get_by_role("link",name="GitHub").get_attribute("href")=="https://github.com/Mr-Y-LYB/modfolio"
   p.screenshot(path=str(out/"07-仓库与反馈入口.png"))
   gif(uf,ud,"08-更新流程演示.gif")
   # Dark and narrow-window, keyboard focus and reduced motion.
   p.locator("#theme").evaluate("b=>{b.click();b.click();b.click();b.click()}")
   p.wait_for_timeout(350);assert p.locator("#theme svg").get_attribute("data-glyph")=="moon"
   p.locator("#theme").click();p.locator('#nav [data-act=to5]').click();p.wait_for_timeout(300);p.screenshot(path=str(out/"09-深色界面.png"))
   p.locator("#nav [data-act=to3]").focus();p.keyboard.press("Enter");wait_title(p,"传输测速")
   p.wait_for_timeout(400);assert p.locator("#nav [data-act=to3]").evaluate("el=>el===document.activeElement")
   p.emulate_media(reduced_motion="reduce");p.locator("#nav [data-act=to1]").click();assert p.locator("#page").evaluate("e=>e.getAnimations().length")==0
   assert p.locator("#nav [data-act=to1] svg").evaluate("e=>e.getAnimations({subtree:true}).length")==0
   for w in (390,820,1200):
    p.set_viewport_size({"width":w,"height":720})
    for i in range(6):
     p.locator(f"#nav [data-act=to{i}]").click();assert p.evaluate("document.documentElement.scrollWidth<=innerWidth+1"),(w,i)
   # Functional animation audit on the actual glyph functions in a temporary test-only palette.
   p.set_viewport_size({"width":1200,"height":720});p.emulate_media(reduced_motion="no-preference")
   p.evaluate("""()=>{document.documentElement.removeAttribute('data-dark');const aside=document.querySelector('aside');aside.style.display='none';document.body.style.display='block';document.querySelector('header').style.display='none';const pp=document.querySelector('#page');pp.classList.remove('enter');pp.innerHTML='<h1>SVG 交互动效</h1><div id="palette" class="shelf" role="group"></div>';const labels={discover:'发现',detail:'详情',book:'书页',box:'内容包',gauge:'测速',tune:'设置',search:'搜索',star:'收藏',picture:'预览',download:'下载',zip:'ZIP',sample:'示例',folder:'文件夹',check:'确认',write:'安装',undo:'撤回',back:'返回',next:'前进',shield:'验证',logout:'断开',sun:'明亮',moon:'暗色',power:'退出',github:'仓库',chat:'反馈',refresh:'更新',external:'外链',close:'关闭',plus:'添加',remove:'移除'};const x=document.querySelector('#palette');x.style.cssText='display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:12px;margin-top:24px';x.innerHTML=Object.keys(glyphs).map(k=>'<button class="card testing-icon" type="button" aria-label="'+k+'">'+icon(k)+'<span>'+labels[k]+'</span></button>').join('');x.querySelectorAll('button').forEach(b=>{b.style.cssText='height:99px;display:flex;align-items:center;justify-content:center;flex-direction:column;gap:9px;margin:0;background:var(--panel)';b.querySelector('svg').style.cssText='width:38px;height:38px';});}""")
   # Set properties directly via DOM; not arbitrary inline CSS/JS in production.
   stat=p.evaluate("""()=>({icons:[...document.querySelectorAll('.testing-icon')].length,allAnimated:Object.values(glyphs).every(g=>Object.keys(g[1]).length>0)})""")
   assert stat["icons"]==30 and stat["allAnimated"],stat
   baseline=shot(p);gifFrames=[baseline];gifDelays=[450]
   for tm in (15,55,100,145,190,235,280,296):
    p.evaluate("""t=>{document.querySelectorAll('.testing-icon').forEach(b=>{b.click();for(const a of b.getAnimations({subtree:true})){a.pause();a.currentTime=t;}})}""",tm)
    gifFrames.append(shot(p));gifDelays.append(45 if tm<296 else 600)
   gif(gifFrames,gifDelays,"10-SVG图标动效.gif")
   results=p.evaluate("""()=>{let count=0;for(const b of document.querySelectorAll('.testing-icon')){for(const a of b.getAnimations({subtree:true})){a.cancel()}b.click();if(b.getAnimations({subtree:true}).length)count++}return count}""")
   assert results==30,results;p.wait_for_timeout(420);assert p.evaluate("document.querySelector('#palette').getAnimations({subtree:true}).length")==0
   p.emulate_media(reduced_motion="reduce");assert p.evaluate("""()=>{document.querySelectorAll('.testing-icon').forEach(b=>b.click());return document.querySelector('#palette').getAnimations({subtree:true}).length}""")==0
   assert not errs,errs
   print("PASS: 6 real pages · 18 layouts · search, game favorites across reload, detail, author, download reminder, actual sample preview, disabled install confirmation, synthetic login/logout, repo and draft bug URL, new release panel, theme, keyboard focus, 30 SVG click animations + cleanup + reduced motion.")
   browser.close()
 finally:
  if srv.poll() is None:srv.terminate()
