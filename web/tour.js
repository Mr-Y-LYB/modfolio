"use strict";
// Original coach marks using the current live screen rather than copied artwork.
// A native modal traps focus; the shade reveals but never activates app controls.
let tourIndex=0,tourOrigin=5,tourScroll=0,tourInitial=false,tourClosing=false,tourFrame=0,tourResize=null;
const tourSteps=[
 {title:"欢迎使用 Modfolio",glyph:"brand",body:"快速熟悉账户连接、模组查找与安装。",note:"开发预览 · 仅供个人或受邀测试。",page:5},
 {title:"登录 Nexus 账户",glyph:"shield",body:"先在官方网页登录，再到个人设置的 API Access 复制 Personal API Key。",note:"请在官网输入密码和验证码，不要在 Modfolio 输入账户密码。",page:4,target:["#accountAPI","#accountConnected"],links:true},
 {title:"验证并连接",glyph:"check",body:"把复制的测试 Key 粘贴到连接设置，点击「验证并连接」。成功后会显示账户昵称。",note:"Key 仅驻留当前会话；退出后重新验证。",page:4,target:["#key","#accountConnected"],connect:true},
 {title:"发现模组",glyph:"discover",body:"输入英文或中文关键词，也可粘贴 Nexus 官方模组链接。连接后读取可访问的真实内容。",note:"未连接时只展示演示，便于先体验。",page:5,target:["#searchForm"]},
 {title:"收藏游戏分区",glyph:"star",body:"点分区栏的 + 添加常用游戏；选择分区后搜索会限定在该游戏。",page:5,target:[".shelf"]},
 {title:"查看与下载",glyph:"download",body:"模组详情展示作者、版本和官方可获取的数据。点「下载文件」先看提醒，再去官网选择文件；评论也在官网查看。",note:"普通和 Premium 账户均遵守官网下载流程。",page:0,target:[".info-pane .actions",".stats"]},
 {title:"作者手册",glyph:"book",body:"安装前查看提取的前置要求、备份和操作步骤，也可展开作者原文核对。",note:"查不到可靠说明时，请直接参阅作者页面。",page:1,target:[".list .item",".card h2"]},
 {title:"安装工坊",glyph:"box",body:"选择 ZIP 先预检，再选择游戏目录、确认文件清单。其他格式仍可按作者说明自行安装。",note:"当前一键安装仅支持星露谷 Content Patcher 数据包；不覆盖或执行脚本。",page:2,target:[".install-grid .droparea",".install-grid .card .actions"]},
 {title:"传输测速",glyph:"gauge",body:"粘贴官网授权的 nxm 票据，测量本次连接实际速度；无需保存完整模组。",note:"不绕过普通用户限速；Premium 也取决于线路。",page:3,target:["#nxm"]},
 {title:"更新与反馈",glyph:"refresh",body:"右上角查看版本及更新，左侧 GitHub 和反馈问题可跳转项目仓库。",note:"检查不会自动安装。连接设置中随时重新打开本导览。",page:4,target:["#update"],finish:true}
];
function tourElement(){return document.getElementById("tour");}
function openTour(initial=false){
 const dialog=tourElement();
 if(dialog.open||tourClosing)return;
 cancelPending();if(dg.open)dg.close();clearTimeout(timer);$("#toast").textContent="";
 if(page===5&&$("#query"))qtext=$("#query").value;
 tourOrigin=page;tourScroll=window.scrollY;tourInitial=initial;tourIndex=0;
 document.documentElement.setAttribute("data-tour-open","");
 dialog.showModal();drawTour(true);
}
function tourTarget(step){
 return (step.target||[]).map(s=>document.querySelector(s)).find(el=>el&&el.getClientRects().length&&el.getBoundingClientRect().height>0);
}
function moveTour(){
 const dialog=tourElement();if(!dialog.open)return;
 const step=tourSteps[tourIndex],card=$("#tourCard"),svg=$("#tourShade");
 const w=dialog.clientWidth,h=dialog.clientHeight,edge=12,gap=16;
 svg.setAttribute("viewBox","0 0 "+w+" "+h);
 const t=tourTarget(step);let rect=null;
 if(t){const r=t.getBoundingClientRect();const x=Math.max(4,r.left-7),y=Math.max(4,r.top-7),right=Math.min(w-4,r.right+7),bottom=Math.min(h-4,r.bottom+7);if(right-x>10&&bottom-y>10)rect={x,y,w:right-x,h:bottom-y};}
 const setRect=(el,r)=>{for(const [k,v] of [["x",r?.x??w/2],["y",r?.y??h/2],["width",r?.w??0],["height",r?.h??0]])el.setAttribute(k,String(v));};
 const cut=$("#tourCut"),ring=$("#tourRing");
 setRect(cut,rect);setRect(ring,rect);ring.style.opacity=rect?"1":"0";
 const cw=card.offsetWidth,ch=card.offsetHeight,clamp=(v,lo,hi)=>Math.max(lo,Math.min(Math.max(lo,hi),v));
 const cx=(w-cw)/2,cy=(h-ch)/2;
 let pos={x:cx,y:cy};
 if(rect){
  const r=rect,cands=[
   {x:r.x+r.w+gap,y:r.y+(r.h-ch)/2},{x:r.x-cw-gap,y:r.y+(r.h-ch)/2},
   {x:r.x+(r.w-cw)/2,y:r.y+r.h+gap},{x:r.x+(r.w-cw)/2,y:r.y-ch-gap}
  ];
  let best=Infinity;
  for(const c of cands){
   const x=clamp(c.x,edge,w-cw-edge),y=clamp(c.y,edge,h-ch-edge);
   const overlap=Math.max(0,Math.min(x+cw,r.x+r.w)-Math.max(x,r.x))*Math.max(0,Math.min(y+ch,r.y+r.h)-Math.max(y,r.y));
   const penalty=overlap*100+Math.abs(x-c.x)+Math.abs(y-c.y);
   if(penalty<best){best=penalty;pos={x,y};}
  }
 }
 card.style.left=clamp(pos.x,edge,w-cw-edge)+"px";card.style.top=clamp(pos.y,edge,h-ch-edge)+"px";
}
function tourMoveSoon(){cancelAnimationFrame(tourFrame);tourFrame=requestAnimationFrame(moveTour);}
function drawTour(first=false){
 const s=tourSteps[tourIndex];render(s.page);
 window.scrollTo({top:0,behavior:"instant"});
 const t=tourTarget(s);if(t)t.scrollIntoView({block:"nearest",inline:"nearest",behavior:"instant"});
 const glyph=$("#tourGlyph");glyph.innerHTML=s.glyph==="brand"?'<img src="brand.svg" alt="">':icon(s.glyph);
 $("#tourTitle").textContent=s.title;
 $("#tourBody").textContent=s.body;
 $("#tourExtra").innerHTML="";
 if(s.note){const note=document.createElement("p");note.className="tour-note";note.textContent=s.note;$("#tourExtra").append(note);}
 const extra=$("#tourExtra");
 if(s.links&&!U.name)extra.insertAdjacentHTML("beforeend",'<div class="tour-links">'+link(loginURL,"官网登录")+link(access,"API Access")+'</div>');
 if(s.connect&&!U.name)extra.insertAdjacentHTML("beforeend",'<button type="button" class="textbtn tour-connect" id="tourConnect">现在去连接账户 '+icon("next",true)+'</button>');
 if((s.links||s.connect)&&U.name){const note=document.createElement("p");note.className="tour-note";note.textContent="当前账户已连接，无需再次输入密钥。";extra.append(note);}
 $("#tourCount").textContent=(tourIndex+1)+" / "+tourSteps.length;
 $("#tourProgress").innerHTML=tourSteps.map((_,i)=>'<span class="'+(i<=tourIndex?"done":"")+'"></span>').join("");
 $("#tourPrev").hidden=tourIndex===0;$("#tourPrev").innerHTML=icon("back",true)+"<span>上一步</span>";
 $("#tourNext").innerHTML=(s.finish?"完成导览":tourIndex===0?"开始导览":"下一步")+icon(s.finish?"check":"next",true);
 $("#tourNext").focus({preventScroll:true});
 if(first)$("#tourCard").classList.add("tour-initial");else $("#tourCard").classList.remove("tour-initial");
 const body=$("#tourCard .tour-content");body.scrollTop=0;
 body.getAnimations().forEach(a=>a.cancel());if(!matchMedia("(prefers-reduced-motion: reduce)").matches)body.animate([{opacity:.45,transform:"translateY(5px)"},{opacity:1,transform:"translateY(0)"}],{duration:185,easing:"cubic-bezier(.2,0,0,1)",fill:"none"});
 moveTour();tourMoveSoon();
}
function changeTour(direction){if(!tourElement().open||tourClosing)return;const i=tourIndex+direction;if(i<0)return;if(i>=tourSteps.length){finishGuide(false);return;}tourIndex=i;drawTour();}
async function finishGuide(connect=false){
 if(!tourElement().open||tourClosing)return;tourClosing=true;
 tourElement().close();document.documentElement.removeAttribute("data-tour-open");
 cancelAnimationFrame(tourFrame);
 render(connect?4:tourInitial?5:tourOrigin);
 window.scrollTo({top:connect||tourInitial?0:tourScroll,behavior:"instant"});
 if(connect&&$("#key"))$("#key").focus();else $("#page").focus({preventScroll:true});
 try{await api("tour-seen");}catch(e){msg(e.message||"导览状态未能保存，下次可能再次显示");}
 finally{tourClosing=false;}
}
document.addEventListener("DOMContentLoaded",()=>{
 const dialog=tourElement();
 $("#tourPrev").addEventListener("click",()=>changeTour(-1));$("#tourNext").addEventListener("click",()=>changeTour(1));$("#tourSkip").addEventListener("click",()=>finishGuide(false));
 dialog.addEventListener("click",e=>{if(e.target.closest("#tourConnect"))finishGuide(true);});
 dialog.addEventListener("cancel",e=>{e.preventDefault();finishGuide(false);});
 dialog.addEventListener("keydown",e=>{if(e.key==="Tab"){const controls=[...dialog.querySelectorAll("button,a[href]")].filter(el=>!el.hidden&&!el.disabled&&el.getClientRects().length);const first=controls[0],last=controls.at(-1);if(e.shiftKey&&document.activeElement===first){e.preventDefault();last.focus();}else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first.focus();}return;}if(e.key==="ArrowRight"){e.preventDefault();changeTour(1);}else if(e.key==="ArrowLeft"){e.preventDefault();changeTour(-1);}});
 window.addEventListener("resize",tourMoveSoon);window.addEventListener("scroll",tourMoveSoon,{passive:true});
 tourResize=new ResizeObserver(tourMoveSoon);tourResize.observe($("#tourCard"));
});
