"use strict";
// Local task controller. A loader represents a pending request, never estimated completion.
let pending=null;
const cancelError=()=>new DOMException("已取消","AbortError");
const taskNames={search:"正在搜索模组",load:"正在读取模组详情",auth:"正在验证账户",speed:"正在连接下载节点并测速",update:"正在检查更新",sample:"正在检查内容包",preview:"正在检查 ZIP"};
function loadingArtwork(long=false){
 if(long)return '<div class="loader-linear" aria-hidden="true"><span></span></div>';
 return '<span class="loading-shape" aria-hidden="true"><svg viewBox="0 0 48 48"><path d="M45.03 24.00 C45.03 24.82 44.78 25.63 44.38 26.38 C43.97 27.14 43.44 27.83 42.96 28.49 C42.48 29.16 42.08 29.80 41.83 30.49 C41.57 31.18 41.47 31.93 41.41 32.74 C41.35 33.56 41.32 34.44 41.14 35.27 C40.96 36.11 40.63 36.89 40.11 37.52 C39.59 38.14 38.87 38.60 38.08 38.92 C37.29 39.24 36.43 39.43 35.64 39.63 C34.84 39.83 34.12 40.06 33.48 40.43 C32.85 40.80 32.29 41.31 31.72 41.89 C31.15 42.48 30.56 43.13 29.88 43.65 C29.21 44.18 28.46 44.57 27.65 44.71 C26.85 44.85 26.01 44.74 25.19 44.48 C24.38 44.22 23.60 43.81 22.87 43.45 C22.13 43.10 21.43 42.81 20.71 42.68 C19.98 42.55 19.22 42.58 18.41 42.67 C17.60 42.75 16.73 42.87 15.87 42.84 C15.02 42.81 14.19 42.62 13.49 42.21 C12.78 41.80 12.20 41.18 11.75 40.46 C11.30 39.73 10.96 38.92 10.63 38.17 C10.29 37.43 9.94 36.76 9.47 36.19 C9.00 35.63 8.40 35.17 7.72 34.71 C7.05 34.25 6.30 33.78 5.67 33.21 C5.03 32.64 4.52 31.96 4.24 31.19 C3.96 30.43 3.92 29.58 4.04 28.73 C4.16 27.89 4.43 27.05 4.65 26.26 C4.87 25.48 5.03 24.74 5.03 24.00 C5.03 23.26 4.87 22.52 4.65 21.74 C4.43 20.95 4.16 20.11 4.04 19.27 C3.92 18.42 3.96 17.57 4.24 16.81 C4.52 16.04 5.03 15.36 5.67 14.79 C6.30 14.22 7.05 13.75 7.72 13.29 C8.40 12.83 9.00 12.37 9.47 11.81 C9.94 11.24 10.29 10.57 10.63 9.83 C10.96 9.08 11.30 8.27 11.75 7.54 C12.20 6.82 12.78 6.20 13.48 5.79 C14.19 5.38 15.02 5.19 15.87 5.16 C16.73 5.13 17.60 5.25 18.41 5.33 C19.22 5.42 19.98 5.45 20.71 5.32 C21.43 5.19 22.13 4.90 22.87 4.55 C23.60 4.19 24.38 3.78 25.19 3.52 C26.01 3.26 26.85 3.15 27.65 3.29 C28.46 3.43 29.21 3.82 29.88 4.35 C30.56 4.87 31.15 5.52 31.72 6.11 C32.29 6.69 32.85 7.20 33.48 7.57 C34.12 7.94 34.84 8.17 35.64 8.37 C36.43 8.57 37.29 8.76 38.08 9.08 C38.87 9.40 39.59 9.86 40.11 10.48 C40.63 11.11 40.96 11.89 41.14 12.73 C41.32 13.56 41.35 14.44 41.41 15.26 C41.47 16.07 41.57 16.82 41.83 17.51 C42.08 18.20 42.48 18.84 42.96 19.51 C43.44 20.17 43.97 20.86 44.38 21.62 C44.78 22.37 45.03 23.18 45.03 24.00 Z"/></svg></span>';
}
function clearWait(t){
 clearTimeout(t.delay);clearTimeout(t.extend);
 const e=t.region;if(e?.isConnected){e.replaceChildren();e.removeAttribute("aria-busy");}
 const hidden=t.hidden;if(hidden?.isConnected)hidden.hidden=false;
 if(t.busyEl?.isConnected)t.busyEl.removeAttribute("aria-busy");
}
function cancelPending(){
 if(!pending)return;const t=pending;pending=null;t.controller.abort();clearWait(t);
}
function drawWait(t,long=false){
 if(pending!==t||!t.region?.isConnected)return;
 const centered=t.kind==="search"||t.kind==="load";
 if(centered&&t.hidden)t.hidden.hidden=true;
 t.region.innerHTML='<div class="loadgroup '+(centered?"contents-center ":"")+(long?"is-linear":"")+'"><div class="load-progress" role="progressbar" aria-label="'+esc(taskNames[t.kind]||"正在处理")+'">'+loadingArtwork(long)+'</div><span class="load-label" role="status" aria-live="polite">'+esc(taskNames[t.kind]||"正在处理")+'…</span><button type="button" class="textbtn" data-act="cancelwait">取消</button></div>';
}
async function taskAPI(kind,value,file,object=false){
 cancelPending();
 const controller=new AbortController();
 const t={kind,controller,region:$(kind==="update"?"#update-wait":kind==="auth"?"#authWait":kind==="sample"||kind==="preview"?"#packageWait":kind==="speed"?"#speedWait":"#waitRegion")||$("#waitRegion"),hidden:(kind==="search"||kind==="load")?$("#resultsSlot"):null,busyEl:kind==="update"?$("#update-result"):(kind==="search"||kind==="load")?$("#resultsSlot"):null};
 pending=t;
 t.busyEl?.setAttribute("aria-busy","true");
 const long=kind==="speed"||kind==="preview";
 t.delay=setTimeout(()=>drawWait(t,long),140);
 if(!long)t.extend=setTimeout(()=>drawWait(t,true),5000);
 try{
  const data=await api(kind,value,file,object,controller.signal);
  if(pending!==t||controller.signal.aborted)throw cancelError();
  return data;
 }finally{if(pending===t){pending=null;clearWait(t);}}
}
function handleErr(x){if(x?.name!=="AbortError")msg(x.message||"操作未完成");}
