package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1920 — Meat Cuts Atlas</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#f59e0b33,transparent),radial-gradient(820px 520px at 112% 112%,#ef44442b,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#f59e0b,#ef4444);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0;margin-top:20px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #f59e0b}
.row.warn{border-left-color:#f87171}.row.best{border-left-color:#ef4444;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#f59e0b,#ef4444);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
.diagram{display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:10px;margin-top:14px}
.zone{border:2px dashed rgba(255,255,255,.25);border-radius:18px;padding:16px 12px;min-height:118px;background:rgba(255,255,255,.04);position:relative;overflow:hidden}
.zone:before{content:"";position:absolute;inset:0;background:repeating-linear-gradient(115deg,transparent 0 14px,rgba(255,255,255,.05) 14px 17px)}
.zone.on{border-style:solid;border-color:#f59e0b;background:linear-gradient(160deg,#f59e0b38,#ef444422);box-shadow:0 0 26px #f59e0b44}
.zone b{display:block;font-size:15px;text-transform:uppercase;letter-spacing:.1em;position:relative}
.zone span{color:#c8d6e4;font-size:14px;position:relative;display:block;margin-top:6px;line-height:1.5}
.legs{display:flex;justify-content:space-between;padding:0 34px}.legs i{width:14px;height:44px;background:linear-gradient(#f59e0b,#ef4444);border-radius:0 0 8px 8px;display:block}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1920</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2><div class="diagram" id="diagram"></div><div class="legs"><i></i><i></i></div></section>
<div class="kpis"><div class="kpi"><span data-i18n="cuts"></span><b id="k-cuts">–</b></div><div class="kpi"><span data-i18n="totalweight"></span><b id="k-weight">–</b></div><div class="kpi"><span data-i18n="longest"></span><b id="k-long">–</b></div><div class="kpi"><span data-i18n="warnings"></span><b id="k-warn">–</b></div></div>
<section class="card"><h2 data-i18n="list"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en":{"title":"Meat Cuts Atlas","subtitle":"Cuts, methods and doneness temperatures on one butcher diagram — private and offline.","hero":"Butcher cut diagram","list":"Cuts analysed","cuts":"Cuts","totalweight":"Total weight","longest":"Longest cook","warnings":"Safety warnings","minutes":"min","target":"target","pull":"pull at","rest":"rest","servings":"servings","safe":"meets safety minimum","unsafe":"below safety minimum","zone":"zone","try":"Analyse your cuts","tryhint":"Paste JSON like the example (items with cut, weight_g, thickness_cm, doneness) and analyse locally.","run":"Analyse cuts","ok":"Atlas updated.","err":"Invalid JSON or unknown cut/doneness.","limits":"Honest limits: times are estimates — verify with a probe thermometer. Doneness below the safety minimum carries real risk; this atlas flags it but does not make it safe."},"pt":{"title":"Atlas de Cortes de Carne","subtitle":"Cortes, métodos e temperaturas de ponto num diagrama de açougueiro — privado e offline.","hero":"Diagrama de cortes","list":"Cortes analisados","cuts":"Cortes","totalweight":"Peso total","longest":"Cocção mais longa","warnings":"Alertas de segurança","minutes":"min","target":"alvo","pull":"retirar a","rest":"descanso","servings":"porções","safe":"atinge o mínimo de segurança","unsafe":"abaixo do mínimo de segurança","zone":"zona","try":"Analise seus cortes","tryhint":"Cole JSON como o exemplo (items com cut, weight_g, thickness_cm, doneness) e analise localmente.","run":"Analisar cortes","ok":"Atlas atualizado.","err":"JSON inválido ou corte/ponto desconhecido.","limits":"Limites honestos: tempos são estimativas — confira com termômetro de sonda. Ponto abaixo do mínimo de segurança tem risco real; o atlas sinaliza, mas não torna seguro."},"es":{"title":"Atlas de Cortes de Carne","subtitle":"Cortes, métodos y temperaturas de punto en un diagrama de carnicero — privado y sin conexión.","hero":"Diagrama de cortes","list":"Cortes analizados","cuts":"Cortes","totalweight":"Peso total","longest":"Cocción más larga","warnings":"Alertas de seguridad","minutes":"min","target":"objetivo","pull":"retirar a","rest":"reposo","servings":"porciones","safe":"cumple el mínimo de seguridad","unsafe":"bajo el mínimo de seguridad","zone":"zona","try":"Analiza tus cortes","tryhint":"Pega JSON como el ejemplo (items con cut, weight_g, thickness_cm, doneness) y analiza localmente.","run":"Analizar cortes","ok":"Atlas actualizado.","err":"JSON no válido o corte/punto desconocido.","limits":"Límites honestos: los tiempos son estimaciones — verifica con termómetro de sonda. Un punto bajo el mínimo de seguridad tiene riesgo real; el atlas lo marca, pero no lo hace seguro."}};
let lang=localStorage.getItem("ara1920-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||"");
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function el(id){return document.getElementById(id);}
function esc(x){return String(x).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function render(){const d=data,t=I18N[lang];
 el("k-cuts").textContent=d.items.length; el("k-weight").textContent=(d.total_weight_g/1000).toFixed(2)+" kg";
 el("k-long").textContent=d.longest_cook_min+" "+t.minutes; el("k-warn").textContent=d.warnings;
 const zones=["chuck","rib","loin","round","shoulder","whole bird"];
 el("diagram").innerHTML=zones.map(z=>{const hit=d.items.filter(i=>i.zone===z);
  return '<div class="zone'+(hit.length?" on":"")+'"><b>'+z+'</b><span>'+hit.map(i=>esc(i.cut)+" · "+i.target_c+" °C").join("<br>")+'</span></div>';}).join("");
 el("rows").innerHTML=d.items.map(i=>'<div class="row'+(i.safe?"":" warn")+'"><strong>'+esc(i.cut)+'</strong><span>'+t.zone+" "+i.zone+" · "+i.method+" · "+i.doneness+" · "+t.target+" "+i.target_c+" °C · "+t.pull+" "+i.pull_c+" °C · "+i.cook_min+" "+t.minutes+" · "+t.rest+" "+i.rest_min+" "+t.minutes+" · "+i.servings+" "+t.servings+'</span><strong>'+(i.safe?t.safe:t.unsafe+" ("+i.safe_min_c+" °C)")+'</strong></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1920-lang",lang);apply();});
el("run").onclick=async()=>{try{const r=await fetch("/api/atlas",{method:"POST",headers:{"Content-Type":"application/json"},body:el("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
el("input").value=JSON.stringify({"items":[{"cut":"ribeye","weight_g":320,"thickness_cm":3.5,"doneness":"medium-rare"},{"cut":"brisket","weight_g":1800,"thickness_cm":8,"doneness":"well"},{"cut":"pork chop","weight_g":240,"thickness_cm":2.5,"doneness":"medium"},{"cut":"chicken breast","weight_g":200,"thickness_cm":2.5,"doneness":"well"},{"cut":"lamb rack","weight_g":600,"thickness_cm":4,"doneness":"medium"}]},null,2);
apply();
</script></body></html>
`
