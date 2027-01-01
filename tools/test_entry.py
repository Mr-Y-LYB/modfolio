"""Smoke test the actual executable entry point, with isolated local prefs and no external requests."""
import os,pathlib,subprocess,tempfile,time
from playwright.sync_api import sync_playwright
exe=pathlib.Path(os.environ["MF_ENTRY"]).resolve()
with tempfile.TemporaryDirectory() as td, sync_playwright() as pl:
 env={**os.environ,"XDG_CONFIG_HOME":td}
 br=pl.chromium.launch(executable_path=os.environ["MF_CHROME"],headless=True,args=["--no-sandbox","--disable-gpu"])
 p=br.new_page(viewport={"width":1280,"height":720},locale="zh-CN")
 external=[];p.route("https://**/*",lambda r:(external.append(r.request.url),r.abort()))
 def start():
  q=subprocess.Popen([str(exe),"--preview"],env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
  url=q.stdout.readline().strip();assert url.startswith("http://127.0.0.1:") and "/#" in url
  p.goto(url);p.locator("#nav button").first.wait_for()
  return q,url
 q,url=start()
 try:
  p.locator("#tour[open]").wait_for()
  p.locator("#tourSkip").click();p.wait_for_function("()=>!tourClosing")
  assert pathlib.Path(td,"Modfolio","onboarding-v1.seen").read_text()=="seen\n"
  p.evaluate("async()=>await api('quit')");q.wait(timeout=6)
  q,newurl=start();assert newurl.split("/#")[0]!=url.split("/#")[0]
  assert not p.locator("#tour").is_visible()
  p.locator("#nav [data-act=to4]").click();assert p.locator("#key").input_value()==""
  p.locator('[data-act=tutorial]').click();p.locator("#tour[open]").wait_for();p.locator("#tourSkip").click();p.wait_for_function("()=>!tourClosing")
  assert not external,external
  print("PASS: built executable entry, isolated configuration; first-run marker survives process restart and random port, replay works, no account or external network.")
 finally:
  if q.poll() is None:q.terminate()
  br.close()
