package main

// Trilingual page (EN default, PT, ES), gauge-arc UI.
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1516 — Credit Score Explainer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,sans-serif;background:radial-gradient(900px 520px at 8% -10%,#34d39933,transparent),radial-gradient(800px 500px at 112% 112%,#34d39922,transparent),#0a0f14;color:#eef6f2}
.wrap{max-width:1160px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7e1;font-weight:700;cursor:pointer}
.pill button.on{background:#34d399;color:#0a1408}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 6px;line-height:1.05}.sub{color:#b9cdc4;max-width:760px;line-height:1.55;font-size:18px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(320px,100%),1fr));gap:16px;margin-top:18px}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:26px;padding:22px;backdrop-filter:blur(14px);min-width:0}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(150px,100%),1fr));gap:12px}
.stat{background:rgba(255,255,255,.06);border:1px solid #34d39955;border-radius:20px;padding:16px;min-width:0}
.stat span{display:block;color:#a9bfb4;font-size:13px;overflow-wrap:anywhere}.stat b{font-size:clamp(24px,4vw,38px);display:block;margin-top:6px;color:#34d399;overflow-wrap:anywhere}
.hero strong{font-size:clamp(34px,6vw,58px);color:#34d399}
.gauge{text-align:center}.gauge svg{width:min(420px,90%)}.gauge strong{display:block;margin-top:-52px}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.055);margin-top:10px;border:1px solid rgba(255,255,255,.08)}
.row small{color:#a9bfb4;flex:1 1 220px;overflow-wrap:anywhere}.row b{color:#34d399;overflow-wrap:anywhere}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#0c141a;color:#eef6f2;padding:14px;font-family:ui-monospace,monospace;font-size:13px}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;background:linear-gradient(90deg,#34d399,#34d399bb);color:#0a1408;cursor:pointer;margin-top:12px;font-size:16px}
pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#0c141a;border-radius:16px;padding:16px;font-size:12.5px;max-height:420px;overflow:auto}
.note{color:#a9bfb4;font-size:14px;line-height:1.6;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 12px">ARA 1516</strong><span style="padding:8px 6px" data-i18n="localOnly"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid"><section class="card"><h2 data-i18n="hero"></h2><div class="hero gauge"><svg viewBox="0 0 320 180" role="img"><path d="M30 160 A130 130 0 0 1 290 160" fill="none" stroke="rgba(255,255,255,.15)" stroke-width="26" stroke-linecap="round"/><path id="arc" d="M30 160 A130 130 0 0 1 290 160" fill="none" stroke="#34d399" stroke-width="26" stroke-linecap="round" stroke-dasharray="408" stroke-dashoffset="160"/></svg><strong id="headline">–</strong></div></section>
<section class="card"><div class="stats">
<div class="stat"><span data-i18n="stat1"></span><b id="s1">–</b></div>
<div class="stat"><span data-i18n="stat2"></span><b id="s2">–</b></div>
<div class="stat"><span data-i18n="stat3"></span><b id="s3">–</b></div>
<div class="stat"><span data-i18n="stat4"></span><b id="s4">–</b></div>
</div></section></div>
<section class="card" style="margin-top:16px"><h2 data-i18n="rowsTitle"></h2><div id="rows"></div></section>
<section class="card" style="margin-top:16px"><h2 data-i18n="tryTitle"></h2><p class="note" data-i18n="tryHint"></p>
<textarea id="input" aria-label="JSON"></textarea><br><button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p>
<h3 data-i18n="resultTitle"></h3><pre id="out"></pre></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={
en:{"title": "Credit Score Explainer", "subtitle": "See which factors move your score — and which lever to pull first.", "hero": "Score gauge", "stat1": "Illustrative score", "stat2": "Band", "stat3": "Utilization", "stat4": "Top potential gain", "rowsTitle": "Factor contributions", "tryTitle": "Try it with your data", "tryHint": "Paste JSON with payment_history_pct, utilization_pct, credit_age_years, account_mix (0–5) and inquiries_12m.", "run": "Explain my score", "ok": "Updated locally.", "err": "Invalid JSON or values — check the example shape.", "resultTitle": "Full result (JSON)", "limits": "Educational explainer only — this is not your real credit score, not a credit bureau and not financial or legal advice. Real scores use proprietary models and data held by bureaus; check your official report, dispute errors through official channels and seek qualified advice for debt decisions.", "localOnly": "Local only · 127.0.0.1 · no cloud, no telemetry"},
pt:{"title": "Explicador de Score de Crédito", "subtitle": "Veja quais fatores movem seu score — e qual alavanca puxar primeiro.", "hero": "Medidor de score", "stat1": "Score ilustrativo", "stat2": "Faixa", "stat3": "Uso do limite", "stat4": "Maior ganho potencial", "rowsTitle": "Contribuição dos fatores", "tryTitle": "Teste com seus dados", "tryHint": "Cole JSON com payment_history_pct, utilization_pct, credit_age_years, account_mix (0–5) e inquiries_12m.", "run": "Explicar meu score", "ok": "Atualizado localmente.", "err": "JSON ou valores inválidos — confira o formato do exemplo.", "resultTitle": "Resultado completo (JSON)", "limits": "Apenas explicador educacional — este não é seu score real, não é um birô de crédito e não é aconselhamento financeiro nem jurídico. Scores reais usam modelos proprietários e dados dos birôs; consulte seu relatório oficial, conteste erros pelos canais oficiais e busque orientação qualificada para decisões de dívida.", "localOnly": "Só local · 127.0.0.1 · sem nuvem, sem telemetria"},
es:{"title": "Explicador de Puntaje de Crédito", "subtitle": "Mira qué factores mueven tu puntaje y qué palanca tocar primero.", "hero": "Medidor de puntaje", "stat1": "Puntaje ilustrativo", "stat2": "Franja", "stat3": "Uso del límite", "stat4": "Mayor ganancia potencial", "rowsTitle": "Aporte de los factores", "tryTitle": "Pruébalo con tus datos", "tryHint": "Pega JSON con payment_history_pct, utilization_pct, credit_age_years, account_mix (0–5) e inquiries_12m.", "run": "Explicar mi puntaje", "ok": "Actualizado localmente.", "err": "JSON o valores no válidos: revisa el formato del ejemplo.", "resultTitle": "Resultado completo (JSON)", "limits": "Solo un explicador educativo: no es tu puntaje real, no es un buró de crédito ni asesoramiento financiero o legal. Los puntajes reales usan modelos propietarios y datos de los burós; consulta tu informe oficial, impugna errores por canales oficiales y busca asesoría calificada para decisiones de deuda.", "localOnly": "Solo local · 127.0.0.1 · sin nube ni telemetría"},
};
const EXAMPLE={"payment_history_pct": 92, "utilization_pct": 46, "credit_age_years": 6, "account_mix": 3, "inquiries_12m": 2};
let lang=localStorage.getItem("ara1516-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function render(){ if(!data)return;
 document.getElementById("headline").textContent=data.headline;
 data.stats.forEach(function(s,i){document.getElementById("s"+(i+1)).textContent=s.value;});
 document.getElementById("rows").innerHTML=data.rows.map(function(r){
   return '<div class="row"><strong>'+esc(r.title)+'</strong><small>'+esc(r.detail)+'</small><b>'+esc(r.value)+'</b></div>';}).join("");
 document.getElementById("out").textContent=JSON.stringify(data,null,2);
 var arc=document.getElementById("arc"); if(arc&&data.score){arc.style.strokeDashoffset=String(408*(1-(data.score-300)/700));}
}
function apply(){document.documentElement.lang=(lang==="pt"?"pt-BR":lang);
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n];});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 render();}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara1516-lang",lang);apply();};});
document.getElementById("run").onclick=async function(){try{
 var r=await fetch("/api/score",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw new Error("bad"); data=await r.json(); render();
 document.getElementById("msg").textContent=I18N[lang].ok;
}catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify(EXAMPLE,null,2);
fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;apply();});
apply();
</script></body></html>
`
