"use strict";
const $=s=>document.querySelector(s),p=$("#page"),dg=$("#dialog"),sh=$("#sheet");
const cap=location.hash.slice(1)||sessionStorage.getItem("mf-cap")||"";
if(cap)sessionStorage.setItem("mf-cap",cap);
history.replaceState(null,"",location.pathname);
const names=["模组详情","作者手册","安装工坊","传输测速","连接设置","发现模组"];
let version="0.1.1", favorites=[],scope="",qtext="",results=null,offset=0, pendingURL="",page=5,M=null,U={},plan=null,folder="",installed="",gstep=0,measurements=[],timer,themeTimer,busy=false,updating=false,upResult=null;
const official="https://www.nexusmods.com",access=official+"/users/myaccount?tab=api",caprule="https://help.nexusmods.com/article/96-download-speed-caps-adblockers-and-different-types-of-membership";
const repo="https://github.com/Mr-Y-LYB/modfolio",releases=repo+"/releases";
function esc(s){return String(s??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
const fmt=v=>v==null?"未提供":Number(v).toLocaleString("zh-CN");
function msg(s){$("#toast").textContent=s;clearTimeout(timer);timer=setTimeout(()=>$("#toast").textContent="",3600);}
async function api(action,value,file,object=false){
 let r=await fetch("/api/"+action,{method:"POST",headers:{"X-Modfolio-Session":cap,"Content-Type":file?"application/octet-stream":"application/json"},body:file||JSON.stringify(object?value:{value:value??""})});
 if(r.status===403)throw Error("会话已失效，请重新打开应用");
 let j=await r.json();if(!r.ok)throw Error(j.error||"操作未完成");return j.data;
}
const btn=(a,t,pri=false,disabled=false,glyph=actionIcons[a])=>'<button type="button" '+(disabled?'disabled ':'')+'class="btn '+(pri?'primary':'')+'" data-act="'+a+'">'+(glyph?icon(glyph,true):"")+esc(t)+'</button>';
const link=(u,t,pri=false,glyph="external")=>'<a class="btn '+(pri?'primary':'')+'" href="'+esc(u)+'" target="_blank" rel="noopener noreferrer">'+icon(glyph,true)+esc(t)+'</a>';
const card=(title,body)=>'<article class="card">'+(title?'<h2>'+esc(title)+'</h2>':"")+body+'</article>';
const actions=x=>'<div class="actions">'+x+'</div>';
const title=(text,extra="")=>'<div class="page-title"><h1>'+esc(text)+'</h1>'+extra+'</div>';
const tag=x=>'<span class="tag">'+esc(x)+'</span>';
const rule=x=>'<div class="rule">'+esc(x)+'</div>';
const detail=(t,b)=>'<details><summary>'+esc(t)+'</summary>'+b+'</details>';
const hint=x=>'<p class="hint">'+esc(x)+'</p>';
const row=(kind,t,s)=>'<div class="row"><em>'+icon(kind)+'</em><div><strong>'+esc(t)+'</strong><small>'+esc(s)+'</small></div></div>';
const item=(i,t,s)=>'<li class="item"><span class="num">'+String(i).padStart(2,"0")+'</span><div><strong>'+esc(t)+'</strong><p>'+esc(s)+'</p></div></li>';
const translated={"Requires SMAPI and Content Patcher.":"需要先安装 SMAPI 和 Content Patcher。","Back up your save before installing.":"安装前备份游戏存档。","Extract the Moonleaf folder into Stardew Valley/Mods.":"将 Moonleaf 文件夹解压至 Stardew Valley/Mods。","Launch the game through SMAPI.":"通过 SMAPI 启动游戏。","Do not combine this pack with another greenhouse recolor.":"不要同时使用其他温室改色包。"};
function localize(text){
 if(translated[text])return translated[text];let a;
 for(const [re,fn] of [[/^Requires? ([\w .,+-]+)\.?$/i,x=>"前置要求："+x],[/^Back ?up your saves? before (?:installation|installing)\.?$/i,()=>"安装前备份存档。"],[/^Extract (?:the )?([\w ._/-]+) (?:to|into) ([\w ._/:\\-]+)\.?$/i,(x,y)=>"将 "+x+" 解压到 "+y],[/^Launch (?:the )?game (?:via|through|with) ([\w ._-]+)\.?$/i,x=>"通过 "+x+" 启动游戏。"]]){
  a=text.match(re);if(a)return fn(...a.slice(1).map(x=>x.replace(/\.$/,"")));
 }
 return text;
}
function instructionList(){return M.Steps?.length?'<ol class="list">'+M.Steps.map((s,i)=>item(i+1,s.Label,localize(s.Text))).join("")+'</ol>':rule("未识别到安装步骤，请查看作者原文。");}
function media(pic=M.Picture){return pic?'<img class="modpic" alt="官方模组主图" src="'+esc(pic)+'">':M.Demo?'<img class="modpic" alt="原创演示插画" src="garden.svg">':'<div class="modpic blank">'+icon("picture")+'</div>';}
function page0(){
 return title("模组详情")+'<div class="modhead">'+media()+'<section><div class="modline">'+(M.Demo?tag("演示模组"):"")+'<span class="meta">'+esc(M.Game)+'</span></div><h2>'+esc(M.Name)+'</h2><p class="muted">'+esc(M.Author||"未知作者")+' · v'+esc(M.Version||"—")+'</p><p class="description">'+esc(M.Summary||"作者未提供简介")+'</p><div class="stats"><span><b>'+fmt(M.Downloads)+'</b> 下载</span><span><b>'+fmt(M.Endorsements)+'</b> 认可</span></div>'+actions(btn("files","下载文件",true,M.Demo)+(M.Demo?"":link(M.URL+"?tab=posts","评论",false,"chat")+(M.UploaderProfile?link(M.UploaderProfile,"上传者"):"")))+'</section></div>'+card("作者说明",detail("作者完整描述",'<pre>'+esc(M.Description||"无公开描述")+'</pre>')+(M.Demo?hint("数字与内容均为演示。"):hint(M.Notice||"数据来源：Nexus API")))+"";
}
function page1(){
 return title("作者手册",M.Demo?tag("演示模组"):link(M.URL,"作者页面"))+card(M.Name,hint(M.Author||"未注明作者")+instructionList()+detail("作者原文",'<pre>'+esc(M.Description||"无公开描述")+'</pre>')+hint("仅提取可识别条目；未可靠翻译的内容保留原文。"));
}
function page2(){
 let info=plan?'<div class="package"><strong>'+esc(plan.Name)+'</strong><span>v'+esc(plan.Version)+' · '+plan.Files.length+' 文件 · '+fmt(plan.Size)+' B</span></div>'+detail("文件清单",'<pre>'+esc(plan.Files.join("\n"))+'</pre>'):'<div class="droparea">'+icon("zip")+'<strong>选择下载的 ZIP</strong>'+hint("预检不会写入游戏文件。")+'</div>';
 return title("安装工坊")+'<div class="grid install-grid">'+card("内容包",hint("支持：星露谷 · Content Patcher 纯数据 ZIP")+info+actions(btn("zip","选择 ZIP",!plan)+btn("sample","演示包"))+'<input type="file" id="zipfile" class="off" accept=".zip">')+card("安装目标",row("folder","游戏根目录",folder||"尚未选择")+actions(btn("folder","选择目录"))+rule("同名目录不覆盖。请核对包名、版本和作者说明。")+actions(btn("confirm","一键安装",true,!folder||!plan))+(installed?'<p class="badge">已安装 '+esc(installed)+'</p>'+btn("undo","撤回本次安装"):""))+'</div>'+detail("其他格式与自主安装",'<p>其他游戏、FOMOD、DLL 或脚本需自主安装。前置 SMAPI / Content Patcher 须预装；撤回仅移动未改动的本次文件。</p>'+actions(btn("to1","查看作者手册")));
}
function page3(){return title("传输测速")+'<div class="grid">'+card("实测",hint("粘贴当前模组官网签发的 nxm 链接；每次最多 8 MB，不保存文件。")+'<label class="sr" for="nxm">官网 nxm 票据</label><input id="nxm" type="password" autocomplete="off" placeholder="nxm://…">'+actions(btn("measure","开始测速",true))+ (measurements.length?'<div class="metric-line"><span class="metric">'+measurements[0].MBps.toFixed(2)+'</span> MB/s</div>'+hint(fmt(measurements[0].Bytes)+' B · '+measurements[0].Seconds.toFixed(3)+' 秒 · 含首字节等待'):hint("暂无实测")))+card("官方限速",row("shield","约 1.5 MB/s","普通用户 · 启用广告拦截")+row("gauge","约 3 MB/s","普通用户 · 未拦截广告")+row("star","平台不限速","Premium · 取决于实际线路")+actions(link(caprule,"官方规则")) )+'</div>';}
const how=[["官网登录","在官网输入账户密码及验证码。", "https://users.nexusmods.com/auth/sign_in","前往官网"],["API Access","打开个人设置中的 API Access。",access,"打开设置"],["个人测试 Key","在官网生成或复制 Personal API Key。",access,"打开 API Access"],["验证连接","回到右侧输入密钥并验证。","",""]];
function guide(){const g=how[gstep];return '<div class="guideDots">'+how.map((_,i)=>'<i class="'+(i<=gstep?'on':'')+'"></i>').join("")+'<small>'+(gstep+1)+' / 4</small></div><h3>'+g[0]+'</h3>'+hint(g[1])+actions((g[2]?link(g[2],g[3]):"")+(gstep>0?btn("prev","上一步"):"")+(gstep<3?btn("next","下一步",true):""));}
function page4(){
 return title("连接设置")+ (U.name?card("Nexus 账户",row("shield",U.name,U.is_premium?"Premium 会员":"非 Premium")+actions(btn("logout","断开连接"))):'<div class="grid">'+card("获取测试密钥",guide())+card("连接账户",'<label for="key">Personal API Key</label><input type="password" id="key" autocomplete="off" spellcheck="false" placeholder="在本机粘贴">'+actions(btn("auth","验证并连接",true))+hint("仅个人测试；密钥不保存。请勿分享。") )+'</div>');
}
const builtins=[["stardewvalley","星露谷物语"],["skyrimspecialedition","上古卷轴 V：天际特别版"],["cyberpunk2077","赛博朋克 2077"],["astroneer","异星探险家"]];
const gameChip=(domain,name)=>'<button type="button" class="chip '+(domain===scope?'selected':'')+'" aria-pressed="'+(domain===scope)+'" data-scope="'+esc(domain)+'">'+esc(name)+'</button>';
function discovery(){
 const hits=results?.nodes?.length?results.nodes.map((r,i)=>'<button class="hit" data-hit="'+i+'">'+(r.pictureUrl?'<img loading="lazy" alt="" src="'+esc(r.pictureUrl)+'">':'<span class="coverlet">'+icon("picture")+'</span>')+'<span><strong>'+esc(r.name)+'</strong><small>'+esc(r.game.name)+' · '+esc(r.author||"作者未提供")+'</small></span><b>'+fmt(r.downloads)+'<small>下载</small></b>'+icon("next",true)+'</button>').join(""):hint("没有匹配结果");
 const shelf='<div class="shelf"><span class="muted">我的游戏</span>'+gameChip("","全站")+favorites.map(g=>gameChip(g.domainName,g.name)).join("")+'<button type="button" class="iconbtn" data-act="fav" title="管理分区" aria-label="管理分区">'+icon("plus")+'</button></div>';
 return title("发现模组")+ '<form class="band discoverform" id="searchForm"><input id="query" aria-label="搜索模组" placeholder="模组名称或 N 网链接" value="'+esc(qtext)+'"><button class="btn primary" type="submit">'+icon("search",true)+'搜索</button></form>'+shelf+(results?card("搜索结果 "+fmt(results.totalCount)+(results.demo?" · 演示":""),'<div class="list">'+hits+'</div>'+actions((offset>0?btn("pgprev","上一页"):"")+(offset+12<results.totalCount?btn("pgnext","下一页"):""))):U.name?'<div class="empty">'+icon("discover")+'<p>搜索模组名称，或粘贴官网链接</p></div>':card("离线演示",'<button class="hit demo-hit" data-act="demoview"><img src="garden.svg" alt="温室插画"><span><strong>月叶温室</strong><small>星露谷物语 · 演示</small></span>'+icon("next")+'</button>'+hint("连接账户后可读取真实模组。")));
}
function favSheet(){
 const x=favorites.map(g=>'<div class="favrow"><span>'+esc(g.name)+' <small>'+esc(g.domainName)+'</small></span><button type="button" class="iconbtn" aria-label="移除 '+esc(g.name)+'" data-unfav="'+esc(g.domainName)+'">'+icon("remove")+'</button></div>').join("");
 show('<h2>游戏分区</h2>'+x+'<div class="shelf">'+builtins.map(g=>'<button class="chip" type="button" data-suggest="'+g[0]+'">'+g[1]+'</button>').join("")+'</div><label>官网分区名<input id="gd" placeholder="stardewvalley"></label><label>显示名称<input id="gn" placeholder="星露谷物语"></label>'+actions(btn("savefav","保存",true)));
}
function feedbackURL(){const body="## 问题描述\n\n## 复现步骤\n1. \n2. \n\n## 预期 / 实际结果\n\n## 环境\n- 模笺版本：v"+version+"\n- Windows 版本：\n\n请勿附上 API Key、下载票据、登录信息或私人文件路径。";return repo+"/issues/new?title="+encodeURIComponent("[Bug] ")+"&body="+encodeURIComponent(body);}
function utility(){
 const sideLink=(u,t,g)=>'<a href="'+esc(u)+'" target="_blank" rel="noopener noreferrer" class="side">'+icon(g)+esc(t)+'</a>';
 $("#utility").innerHTML='<div class="utility-links">'+sideLink(repo,"GitHub","github")+sideLink(feedbackURL(),"反馈问题","chat")+'<button id="theme" type="button" class="side">'+icon(document.documentElement.hasAttribute("data-dark")?"sun":"moon")+'切换主题</button><button id="quit" type="button" class="side">'+icon("power")+'退出</button></div><span class="version">v'+esc(version)+'</span>';
}
function updateDetails(){
 if(!dg.open||sh.dataset.kind!=="updates")return;
 const x=upResult;
 $("#update-status").textContent=updating?"正在检查…":x?x.Message:"点击检查更新";
 const r=$("#update-result");r.innerHTML=x&&x.Status==="new"?'<div class="release"><strong>'+esc(x.Latest)+'</strong><pre>'+esc(x.Notes||"发布说明请见 GitHub")+'</pre></div>':x?.Latest?hint("最新稳定版 "+x.Latest):"";
 $("#updateCheck").disabled=updating;
}
function updateSheet(){show('<h2>版本与更新</h2><div class="versionline"><div><strong>模笺</strong><p>v'+esc(version)+'</p></div><span id="update-status" role="status"></span></div><div id="update-result"></div><div class="actions"><button class="btn primary" id="updateCheck" type="button" data-act="checkupdate">'+icon("refresh",true)+'检查更新</button>'+link(releases,"发布记录")+'</div>',"updates");updateDetails();}
function show(html,kind="generic"){sh.dataset.kind=kind;sh.innerHTML=html;if(!dg.open)dg.showModal();}
function render(n=page){
 page=n;$("#crumb").textContent="Modfolio";$("#connection").innerHTML='<em></em>'+esc(U.name||"未连接 Nexus");
 document.querySelectorAll("#nav button").forEach(el=>{const active=+el.dataset.act.slice(2)===page;el.classList.toggle("active",active);if(active)el.setAttribute("aria-current","page");else el.removeAttribute("aria-current");});
 p.innerHTML=[page0,page1,page2,page3,page4,discovery][page]();p.classList.remove("enter");void p.offsetWidth;p.classList.add("enter");
}
async function runSearch(next=0){const v=$("#query").value.trim();if(!v)throw Error("请输入模组名称或官网链接");qtext=v;
 if(v.startsWith("https://")){pendingURL=v;if(!U.name){render(4);msg("请先连接账户");return;}M=await api("load",v);pendingURL="";render(0);return;}
 if([...v].length<2)throw Error("请输入至少两个字符");results=await api("search",{query:v,domain:scope,offset:next},null,true);offset=next;render(5);
}
document.addEventListener("submit",async ev=>{if(ev.target.id!=="searchForm")return;ev.preventDefault();if(busy)return;busy=true;try{await runSearch();}catch(e){msg(e.message);}finally{busy=false;}});
document.addEventListener("click",async ev=>{
 const h=ev.target.closest("[data-hit],[data-scope],[data-suggest],[data-unfav]");if(!h||busy)return;busy=true;
 try{
  if(h.dataset.scope!==undefined){scope=h.dataset.scope;results=null;qtext=$("#query").value;render(5);if(qtext)await runSearch();return;}
  if(h.dataset.suggest){const g=builtins.find(x=>x[0]===h.dataset.suggest);$("#gd").value=g[0];$("#gn").value=g[1];return;}
  if(h.dataset.unfav){favorites=await api("fav",{domain:h.dataset.unfav,remove:true},null,true);if(scope===h.dataset.unfav){scope="";results=null;}dg.close();render(5);return;}
  const m=results.nodes[+h.dataset.hit];M=m.url==="demo:moonleaf"?await api("demo"):await api("load",m.url);render(0);
 }catch(e){msg(e.message);}finally{busy=false;}
});
document.addEventListener("click",async e=>{
 const el=e.target.closest("[data-act]");if(!el)return;const a=el.dataset.act;
 // Update panel never starts an automatic download and has no access to the Nexus key.
 if(a==="updates"){updateSheet();return;}
 if(a==="checkupdate"){if(updating)return;updating=true;upResult=null;updateDetails();try{upResult=await api("update");}catch(x){upResult={Status:"error",Message:"更新检查失败，请重试"};}finally{updating=false;updateDetails();}return;}
 if(a==="fav"){favSheet();return;}
 if(a.startsWith("to")){if(busy)return;if(dg.open)dg.close();render(+a[2]);return;}
 if(a==="files"){if(M.Demo){msg("当前是演示模组");return;}show('<h2>下载前须知</h2>'+instructionList()+actions(link(M.URL+"?tab=files","前往官网下载",true,"download")));return;}
 if(a==="confirm"){if(!folder||!plan)return;show('<h2>确认写入</h2><p class="path">'+esc(folder)+'/Mods/'+esc(plan.ID)+'</p>'+rule(plan.Files.length+" 个文件；发生冲突时停止。")+actions(btn("install","确认安装",true)));return;}
 if(a==="prev"||a==="next"){gstep=Math.min(3,Math.max(0,gstep+(a==="prev"?-1:1)));render(4);return;}
 if(a==="zip"){$("#zipfile").click();return;}
 if(busy)return;busy=true;el.disabled=true;
 try{
  if(a==="demoview"){M=await api("demo");render(0);}
  if(a==="savefav"){favorites=await api("fav",{domain:$("#gd").value,name:$("#gn").value},null,true);dg.close();render(5);msg("分区已保存");}
  if(a==="pgprev"||a==="pgnext")await runSearch(Math.max(0,offset+(a==="pgnext"?12:-12)));
  if(a==="auth"){const input=$("#key");let k=input.value;input.value="";U=await api("auth",k);k="";M=(await api("state")).mod;results=null;render(4);msg("已连接");if(pendingURL){let target=pendingURL;M=await api("load",target);pendingURL="";render(0);}}
  if(a==="logout"){await api("logout");U={};results=null;M=(await api("state")).mod;render(4);msg("已断开连接");}
  if(a==="sample"){plan=await api("sample");render(2);msg("预检通过");}
  if(a==="folder"){folder=await api("folder");installed="";render(2);}
  if(a==="install"){dg.close();installed=await api("install");plan=null;render(2);msg("安装完成");}
  if(a==="undo"){await api("undo");installed="";render(2);msg("本次文件已移出 Mods");}
  if(a==="measure"){const input=$("#nxm"),v=input.value;input.value="";msg("测速中…");measurements.unshift(await api("speed",v));render(3);}
 }catch(x){msg(x.message);}finally{busy=false;el.disabled=false;}
});
document.addEventListener("change",async e=>{if(e.target.id!=="zipfile"||!e.target.files[0]||busy)return;busy=true;const f=e.target.files[0];plan=null;try{if(f.size>32*1024*1024)throw Error("ZIP 超过 32 MiB，请自主安装");plan=await api("preview",null,f);msg("预检通过");}catch(x){msg(x.message);}finally{busy=false;render(2);}});
$("#utility").addEventListener("click",async e=>{
 const el=e.target.closest("button");if(el?.id==="theme"){document.documentElement.toggleAttribute("data-dark");clearTimeout(themeTimer);const swap=()=>{const svg=el.querySelector("svg");if(svg?.isConnected)svg.outerHTML=icon(document.documentElement.hasAttribute("data-dark")?"sun":"moon");};matchMedia("(prefers-reduced-motion: reduce)").matches?swap():themeTimer=setTimeout(swap,300);}
 if(el?.id==="quit"){try{await api("quit");document.body.textContent="模笺已退出。";window.close();}catch(x){msg(x.message);}}
});
(async()=>{try{
 const s=await api("state");version=s.version||version;M=s.mod;U=s.user;folder=s.game;installed=s.installed;favorites=await api("games");
 $("#nav").innerHTML=[5,0,1,2,3,4].map(i=>'<button type="button" data-act="to'+i+'">'+icon(navIcons[i])+names[i]+'</button>').join("");
 $("#update").innerHTML=icon("refresh",true)+"<span>更新</span>";$("#close").innerHTML=icon("close");utility();render(5);setInterval(()=>api("ping").catch(()=>{}),30000);
}catch(x){p.textContent=x.message;}})();
