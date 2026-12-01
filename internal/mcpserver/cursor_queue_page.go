package mcpserver

import (
	"net/http"
)

// serveCursorQueuePage 手机/浏览器入队壳（同机 Bearer；URL ?token=）。
func serveCursorQueuePage(w http.ResponseWriter, r *http.Request) {
	writeRestrictedCORS(w, r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(cursorQueueHTML))
}

// 刻意单文件、无构建：Web→本机队列的最小壳。
const cursorQueueHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"/>
<title>WWorkbench · Cursor 出队</title>
<style>
:root{--bg:#0f1218;--card:#171b24;--fg:#e8ecf4;--muted:#8b93a7;--line:#2a3142;--acc:#5b8def;--ok:#3dba7a;--bad:#e25b5b}
*{box-sizing:border-box}body{margin:0;font:15px/1.45 system-ui,-apple-system,sans-serif;background:var(--bg);color:var(--fg)}
main{max-width:560px;margin:0 auto;padding:20px 16px 48px}
h1{font-size:1.25rem;margin:0 0 .25rem}p.hint{color:var(--muted);margin:0 0 1.25rem;font-size:.9rem}
label{display:block;font-size:.8rem;color:var(--muted);margin:12px 0 6px}
input,textarea,select,button{width:100%;font:inherit;border-radius:10px;border:1px solid var(--line);background:var(--card);color:var(--fg);padding:10px 12px}
textarea{min-height:110px;resize:vertical}
button{background:var(--acc);border:none;font-weight:600;cursor:pointer;margin-top:14px}
button:disabled{opacity:.5;cursor:not-allowed}
.row{display:flex;gap:8px;align-items:center;margin-top:10px}
.row button{margin:0;flex:0 0 auto;width:auto;padding:8px 12px;background:transparent;border:1px solid var(--line)}
.jobs{margin-top:28px} .job{border:1px solid var(--line);border-radius:12px;padding:12px;margin:0 0 10px;background:var(--card)}
.job .meta{color:var(--muted);font-size:.8rem;margin-bottom:6px}
.job .st-done{color:var(--ok)} .job .st-failed{color:var(--bad)} .job .st-pending,.job .st-running{color:var(--acc)}
.job pre{white-space:pre-wrap;word-break:break-word;margin:8px 0 0;font-size:.85rem;color:var(--fg)}
.err{color:var(--bad);margin-top:10px}
.banner{background:#1a2333;border:1px solid var(--line);border-radius:12px;padding:10px 12px;margin:0 0 14px;font-size:.88rem;color:var(--muted);display:none}
.banner.on{display:block}.banner strong{color:var(--acc)}
.st-label{font-size:.75rem;color:var(--muted);margin-top:4px}
</style>
</head>
<body>
<main>
  <h1>Cursor 出队</h1>
  <p class="hint">入队后由 <strong>WWorkbench 本机 Drain</strong> 消费：后台 Agent +「运维/Cursor 代发」Skill（<strong>不弹侧栏</strong>）。不必在 Cursor 输入「处理出队」。正文已进 Cursor 后勿再粘贴（防自循环）。配 Redis 时真源在云 Streams。</p>
  <div id="banner" class="banner"></div>
  <label>项目</label>
  <select id="project"></select>
  <label>正文</label>
  <textarea id="text" placeholder="发给 Cursor 的消息…"></textarea>
  <button id="send" type="button">入队</button>
  <p id="err" class="err" hidden></p>
  <div class="jobs">
    <div class="row">
      <strong style="flex:1">队列</strong>
      <button type="button" id="refresh">刷新</button>
    </div>
    <div id="list"></div>
  </div>
</main>
<script>
const qs = new URLSearchParams(location.search);
const token = qs.get('token') || localStorage.getItem('wwb_mcp_token') || '';
if (qs.get('token')) localStorage.setItem('wwb_mcp_token', qs.get('token'));
const authHeaders = () => token ? {Authorization:'Bearer '+token,'Content-Type':'application/json'} : {'Content-Type':'application/json'};
const $ = (id) => document.getElementById(id);
const statusHint = {pending:'已入队，等待 WWB 侧栏 Agent 消费',running:'WWB Agent 处理中',done:'已完成',failed:'失败'};
function showErr(m){const e=$('err'); if(!m){e.hidden=true;e.textContent='';return;} e.hidden=false; e.textContent=m;}
async function api(path, opts={}) {
  const r = await fetch(path, {...opts, headers:{...authHeaders(), ...(opts.headers||{})}});
  const j = await r.json().catch(()=>({ok:false,error:r.statusText}));
  if (!r.ok || j.ok===false) throw new Error(j.error || ('HTTP '+r.status));
  return j;
}
async function loadProjects(){
  const j = await api('/v1/cursor-projects');
  const sel = $('project');
  sel.innerHTML = '';
  (j.projects||[]).forEach(p=>{
    const o=document.createElement('option');
    o.value=p.id; o.textContent=(p.name||p.id)+(p.localPath?' · '+p.localPath:'');
    o.dataset.path=p.localPath||'';
    sel.appendChild(o);
  });
  if (!(j.projects||[]).length){
    const o=document.createElement('option'); o.value=''; o.textContent='（无项目，请先在工作台建项）'; sel.appendChild(o);
  }
}
async function loadJobs(){
  const j = await api('/v1/cursor-jobs?limit=20');
  const box=$('list'); box.innerHTML='';
  const waiting=(j.jobs||[]).filter(x=>x.status==='pending'||x.status==='running');
  const ban=$('banner');
  if(waiting.length){
    ban.className='banner on';
    ban.innerHTML='有 <strong>'+waiting.length+'</strong> 条待消费。本机 WWorkbench Drain 应自动打开侧栏 Agent；若未动，确认设置里「启用本机 Worker」已开并重启工作台。';
  } else { ban.className='banner'; ban.textContent=''; }
  (j.jobs||[]).forEach(job=>{
    const d=document.createElement('div'); d.className='job';
    const st=job.status||'';
    d.innerHTML = '<div class="meta"><span class="st-'+st+'">'+st+'</span> · '+(job.source||'')+' · '+(job.id||'').slice(0,8)+'…</div>'+
      '<div>'+escapeHtml(job.text||'')+'</div>'+
      (statusHint[st]?('<div class="st-label">'+statusHint[st]+'</div>'):'')+
      (job.reply?('<pre>'+escapeHtml(job.reply)+'</pre>'):'')+
      (job.error?('<pre class="st-failed">'+escapeHtml(job.error)+'</pre>'):'');
    box.appendChild(d);
  });
  if (!(j.jobs||[]).length) box.textContent='暂无任务';
}
function escapeHtml(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;","\"":"&quot;","'":"&#39;"}[c]));}
$('send').onclick = async ()=>{
  showErr('');
  const text=$('text').value.trim();
  if(!text){showErr('请填写正文');return;}
  const sel=$('project'); const projectId=sel.value;
  if(!projectId){showErr('请选择项目');return;}
  $('send').disabled=true;
  try{
    await api('/v1/cursor-jobs',{method:'POST',body:JSON.stringify({text, projectId, source:'web', intent:'web enqueue'})});
    $('text').value='';
    await loadJobs();
  }catch(e){showErr(e.message||String(e));}
  finally{$('send').disabled=false;}
};
$('refresh').onclick=()=>loadJobs().catch(e=>showErr(e.message));
(async()=>{
  if(!token){showErr('缺少 token：打开设置页复制 MCP Token，用 ?token= 访问本页');return;}
  try{ await loadProjects(); await loadJobs(); setInterval(()=>loadJobs().catch(()=>{}), 5000);}
  catch(e){showErr(e.message||String(e));}
})();
</script>
</body>
</html>
`