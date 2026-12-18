package main

const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1600</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 500px at 85% -10%,#22d3ee33,transparent),#070b12;color:#e8eef7;min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:22px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:12px;align-items:center;flex-wrap:wrap}.badge{background:#22d3ee;color:#081018;font-weight:800;border-radius:999px;padding:6px 14px;font-size:22px}
h1{font-size:clamp(24px,4vw,40px);margin:0;line-height:1.1}.sub{color:#9fb2c8;margin:4px 0 0;max-width:640px}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button{background:#ffffff14;color:#e8eef7;border:1px solid #ffffff2a;border-radius:999px;padding:8px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#22d3ee;color:#081018;border-color:#22d3ee}
.hero{margin:20px 0;background:linear-gradient(145deg,#ffffff14,#ffffff06);border:1px solid #ffffff22;border-radius:24px;padding:20px;backdrop-filter:blur(10px);overflow:hidden}
.hero h2{margin:0 0 6px;color:#22d3ee;font-size:15px;letter-spacing:.14em;text-transform:uppercase}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(320px,100%),1fr));gap:16px}
.card{background:#ffffff0d;border:1px solid #ffffff1f;border-radius:20px;padding:18px;min-width:0}
.card h3{margin:0 0 10px;font-size:14px;letter-spacing:.1em;text-transform:uppercase;color:#9fb2c8}
textarea{width:100%;min-height:150px;background:#05080e;color:#d7f9e8;border:1px solid #ffffff26;border-radius:14px;padding:12px;font-family:ui-monospace,monospace;font-size:13px}
pre{white-space:pre-wrap;word-break:break-word;background:#05080e;border:1px solid #ffffff1c;border-radius:14px;padding:12px;min-height:150px;font-size:13px;margin:0}
.btns{display:flex;gap:10px;flex-wrap:wrap;margin-top:12px}
.btns button{border:0;border-radius:999px;padding:11px 20px;font-weight:800;cursor:pointer;background:#22d3ee;color:#081018}
.btns button.ghost{background:#ffffff14;color:#e8eef7;border:1px solid #ffffff2a}
.pill{display:inline-block;border:1px solid #22d3ee88;color:#22d3ee;border-radius:999px;padding:3px 12px;font-size:12px;font-weight:700}
footer{color:#7d90a8;font-size:13px;margin-top:22px}
.bench{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(150px,100%),1fr));gap:12px;margin:14px 0}.peg{background:#ffffff10;border:1px dashed #22d3ee66;border-radius:16px;padding:14px}.peg span{font-weight:700;text-transform:capitalize}.bar{height:10px;border-radius:99px;background:linear-gradient(90deg,#22d3ee,#a5f3fc);margin-top:12px}
</style></head><body><div class="wrap">
<header><div class="brand"><span class="badge">1600</span><div>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div></div>
<nav class="langs" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
</nav></header>
<section class="hero"><h2 data-i18n="hero"></h2><div class="bench"><div class="peg"><span>pendulum</span><div class="bar" style="width:82%"></div></div><div class="peg"><span>friction</span><div class="bar" style="width:64%"></div></div><div class="peg"><span>density</span><div class="bar" style="width:91%"></div></div><div class="peg"><span>sound</span><div class="bar" style="width:47%"></div></div><div class="peg"><span>bridge</span><div class="bar" style="width:73%"></div></div></div><p class="sub" data-i18n="note"></p></section>
<div class="grid">
<section class="card"><h3 data-i18n="input"></h3>
<textarea id="inp">{
 "materials": [
  "string",
  "coins",
  "ruler",
  "phone timer",
  "book",
  "cloth",
  "paper"
 ],
 "minutes": 45
}</textarea>
<div class="btns"><button id="run" data-i18n="run"></button>
<button id="demo" class="ghost" data-i18n="demo"></button></div>
<p><span class="pill" data-i18n="local"></span></p></section>
<section class="card"><h3 data-i18n="result"></h3><pre id="out"></pre></section>
</div>
<footer data-i18n="footer"></footer></div>
<script>
const I18N={"en":{"run":"Run analysis","demo":"Load demo","input":"Input (JSON)","result":"Result","local":"Local only · 127.0.0.1","footer":"Runs entirely on your machine. No account, no cloud, no telemetry.","waiting":"Press Run analysis or Load demo.","title":"Bancada · Everyday Physics","subtitle":"Plan safe physics experiments with things from home.","hero":"Kitchen physics bench","note":"Tell the bench what you have and how much time; it ranks experiments you can do now, with safety notes."},"pt":{"run":"Executar análise","demo":"Carregar demo","input":"Entrada (JSON)","result":"Resultado","local":"Somente local · 127.0.0.1","footer":"Roda inteiramente na sua máquina. Sem conta, sem nuvem, sem telemetria.","waiting":"Clique em Executar análise ou Carregar demo.","title":"Bancada · Física do Cotidiano","subtitle":"Planeje experimentos seguros de física com coisas de casa.","hero":"Bancada de física da cozinha","note":"Diga o que você tem e quanto tempo; a bancada ordena os experimentos que dá para fazer agora, com notas de segurança."},"es":{"run":"Ejecutar análisis","demo":"Cargar demo","input":"Entrada (JSON)","result":"Resultado","local":"Solo local · 127.0.0.1","footer":"Funciona totalmente en tu máquina. Sin cuenta, sin nube, sin telemetría.","waiting":"Pulsa Ejecutar análisis o Cargar demo.","title":"Bancada · Física Cotidiana","subtitle":"Planifica experimentos seguros de física con cosas de casa.","hero":"Banco de física de cocina","note":"Di qué tienes y cuánto tiempo; el banco ordena los experimentos que puedes hacer ahora, con notas de seguridad."}};
let lang=localStorage.getItem('ara1600-lang')||'en';
if(!I18N[lang])lang='en';
function apply(l){lang=l;localStorage.setItem('ara1600-lang',l);
document.documentElement.lang=(l==='pt'?'pt-BR':l);
document.querySelectorAll('[data-i18n]').forEach(function(el){el.textContent=I18N[l][el.getAttribute('data-i18n')]||'';});
document.querySelectorAll('[data-lang]').forEach(function(b){b.classList.toggle('on',b.getAttribute('data-lang')===l);});
var out=document.getElementById('out');if(!out.dataset.filled)out.textContent=I18N[l].waiting;}
document.querySelectorAll('[data-lang]').forEach(function(b){b.addEventListener('click',function(){apply(b.getAttribute('data-lang'));});});
function show(v){var o=document.getElementById('out');o.dataset.filled='1';o.textContent=(typeof v==='string')?v:JSON.stringify(v,null,2);}
document.getElementById('run').addEventListener('click',function(){
fetch('/api/plan',{method:'POST',headers:{'Content-Type':'application/json'},body:document.getElementById('inp').value})
.then(function(r){return r.json();}).then(show).catch(function(e){show(String(e));});});
document.getElementById('demo').addEventListener('click',function(){
fetch('/api/demo').then(function(r){return r.json();}).then(show).catch(function(e){show(String(e));});});
apply(lang);
</script></body></html>
`
