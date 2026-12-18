package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1496 — Mars Sample Return Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 85% -10%,#4c0519,transparent),radial-gradient(820px 520px at -10% 110%,#431407,transparent),#140810;color:#fff1f2}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(251,113,133,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fecdd3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fb7185,#f43f5e);color:#2a0a12}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;line-height:1.05}.sub{color:#fda4af;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(251,113,133,.28);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4);margin-top:18px}
.chain{display:flex;flex-wrap:wrap;align-items:flex-end;gap:0;padding:14px 4px 4px}
.link{flex:1 1 14px;min-width:10px;height:4px;border-radius:2px;background:repeating-linear-gradient(90deg,#fb7185 0 7px,transparent 7px 13px);margin-bottom:64px;opacity:.75}
.tube{flex:none;background:none;border:0;cursor:pointer;color:#ffe4e6;text-align:center;padding:0 2px;font:inherit}
.capsule{position:relative;width:52px;height:132px;margin:auto;border:2px solid #fb7185;border-radius:26px;overflow:hidden;background:rgba(251,113,133,.08);transition:transform .25s,box-shadow .25s}
.tube:hover .capsule,.tube.sel .capsule{transform:translateY(-6px);box-shadow:0 0 26px rgba(251,113,133,.55)}
.capsule .fill{position:absolute;left:0;right:0;bottom:0;background:linear-gradient(180deg,#fda4af,#e11d48)}
.capsule .cap{position:absolute;top:0;left:0;right:0;height:18px;background:#fb7185}
.tube.attention .capsule{border-color:#fbbf24}.tube.attention .cap{background:#fbbf24}
.tube.blocked .capsule{border-color:#ef4444;border-style:dashed}.tube.blocked .cap{background:repeating-linear-gradient(45deg,#ef4444 0 6px,#7f1d1d 6px 12px)}
.tube .tid{display:block;font-weight:800;margin-top:8px}.tube .tm{display:block;color:#fda4af;font-size:12px}
.grid{display:grid;grid-template-columns:minmax(280px,1.15fr) 1fr;gap:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}.capsule{width:42px;height:108px}}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.05);border:1px solid rgba(251,113,133,.25);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block}.kpi span{color:#fda4af;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.bar{height:16px;border-radius:999px;background:#3f1220;overflow:hidden;margin-top:10px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#fb7185,#f43f5e);border-radius:999px;transition:width .6s}
.stages{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-top:8px}
.stage{border:1px solid rgba(251,113,133,.4);border-radius:999px;padding:8px 14px;background:rgba(255,255,255,.05);font-size:14px}
.stage.done{background:linear-gradient(90deg,#fb7185,#f43f5e);color:#2a0a12;font-weight:800}
.arrow{color:#fb7185;font-weight:800}
.alert{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.05);margin-top:10px;border-left:6px solid #fbbf24}
.alert.sev2{border-color:#ef4444}.alert.sev3{border-color:#e11d48;background:rgba(225,29,72,.16)}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(251,113,133,.35);background:#1c0a12;color:#fff1f2;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fb7185,#f43f5e);color:#2a0a12;cursor:pointer;margin-top:12px}
.note{color:#fda4af;font-size:14px;line-height:1.55;margin-top:14px}
.detail{font-size:16px;line-height:1.7}.detail b{color:#fda4af}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1496 · 127.0.0.1:14960</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="chain"></h2><p class="note" data-i18n="chainhint"></p>
<div class="chain" id="chain"></div>
<div class="stages" id="stages"></div></section>
<div class="grid">
<section class="card"><h2 data-i18n="detail"></h2><div class="detail" id="detail">–</div></section>
<section class="card"><h2 data-i18n="kpis"></h2><div class="kpis">
<div class="kpi"><span data-i18n="mass"></span><b id="k-mass">–</b></div>
<div class="kpi"><span data-i18n="sealed"></span><b id="k-sealed">–</b></div>
<div class="kpi"><span data-i18n="ready"></span><b id="k-ready">–</b></div>
<div class="kpi"><span data-i18n="alertsCount"></span><b id="k-alerts">–</b></div></div>
<p class="note"><span data-i18n="capacity"></span>: <strong id="k-cap">–</strong> · <span data-i18n="remaining"></span>: <strong id="k-rem">–</strong></p>
<div class="bar"><i id="massbar" style="width:0%"></i></div>
<p class="note" id="drop"></p></section>
</div>
<section class="card"><h2 data-i18n="alertlist"></h2><div id="alerts"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="plan"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Mars Sample Return Planner",subtitle:"Plan the chain that brings cached Mars sample tubes home: mass budget, sealing, cold chain and containment notes — local and private.",chain:"Sample tube chain",chainhint:"Each capsule is one tube, linked in manifest order. Fill height is mass; amber needs attention, dashed red is blocked. Click a tube for details.",detail:"Selected tube",kpis:"Chain indicators",mass:"Total mass",sealed:"Sealed",ready:"Ready tubes",alertsCount:"Containment alerts",capacity:"Return capacity",remaining:"Remaining",alertlist:"Containment notes",try:"Plan your own manifest",tryhint:"Paste JSON like the example ({\"capacity_g\":180,\"tubes\":[...]}) and plan locally.",plan:"Plan chain",limits:"Honest limits: an illustrative local planner with invented thresholds. It is not an official planetary-protection protocol and does not replace NASA/ESA mission rules, containment facilities or agency guidance.",sitelbl:"Site",massg:"Mass",temp:"Temperature",priority:"Priority",sealedYes:"sealed",sealedNo:"UNSEALED",status_ready:"ready",status_attention:"attention",status_blocked:"blocked",unsealed:"tube not sealed — containment break in the chain",hot:"above the cold-chain ceiling — thermal containment note",over_capacity:"total mass exceeds return capacity",noalerts:"No containment alerts. The chain is clean.",drop:"Leave behind first:",ok:"Plan updated.",err:"Invalid JSON or manifest.",stage_collect:"Collect",stage_seal:"Seal",stage_cache:"Cache",stage_fetch:"Fetch",stage_ascend:"Ascend",stage_return:"Return",stage_containment:"Containment receipt"},
pt:{title:"Planejador de Retorno de Amostras de Marte",subtitle:"Planeje a cadeia que traz os tubos de amostras de Marte para casa: orçamento de massa, selagem, cadeia de frio e notas de contenção — local e privado.",chain:"Cadeia de tubos de amostras",chainhint:"Cada cápsula é um tubo, ligado na ordem do manifesto. A altura do enchimento é a massa; âmbar pede atenção, vermelho tracejado está bloqueado. Clique num tubo para detalhes.",detail:"Tubo selecionado",kpis:"Indicadores da cadeia",mass:"Massa total",sealed:"Selados",ready:"Tubos prontos",alertsCount:"Alertas de contenção",capacity:"Capacidade de retorno",remaining:"Restante",alertlist:"Notas de contenção",try:"Planeje seu próprio manifesto",tryhint:"Cole JSON como o exemplo ({\"capacity_g\":180,\"tubes\":[...]}) e planeje localmente.",plan:"Planejar cadeia",limits:"Limites honestos: planejador local ilustrativo com limiares inventados. Não é um protocolo oficial de proteção planetária e não substitui regras de missão da NASA/ESA, instalações de contenção nem orientações de agências.",sitelbl:"Local de coleta",massg:"Massa",temp:"Temperatura",priority:"Prioridade",sealedYes:"selado",sealedNo:"NÃO SELADO",status_ready:"pronto",status_attention:"atenção",status_blocked:"bloqueado",unsealed:"tubo não selado — quebra de contenção na cadeia",hot:"acima do teto da cadeia de frio — nota de contenção térmica",over_capacity:"massa total excede a capacidade de retorno",noalerts:"Sem alertas de contenção. A cadeia está limpa.",drop:"Deixar para trás primeiro:",ok:"Plano atualizado.",err:"JSON ou manifesto inválido.",stage_collect:"Coletar",stage_seal:"Selar",stage_cache:"Depositar",stage_fetch:"Recuperar",stage_ascend:"Ascender",stage_return:"Retornar",stage_containment:"Recebimento em contenção"},
es:{title:"Planificador de Retorno de Muestras de Marte",subtitle:"Planifica la cadena que trae a casa los tubos de muestras de Marte: presupuesto de masa, sellado, cadena de frío y notas de contención — local y privado.",chain:"Cadena de tubos de muestras",chainhint:"Cada cápsula es un tubo, enlazado en orden de manifiesto. La altura del llenado es la masa; ámbar pide atención, rojo discontinuo está bloqueado. Haz clic en un tubo para ver detalles.",detail:"Tubo seleccionado",kpis:"Indicadores de la cadena",mass:"Masa total",sealed:"Sellados",ready:"Tubos listos",alertsCount:"Alertas de contención",capacity:"Capacidad de retorno",remaining:"Restante",alertlist:"Notas de contención",try:"Planifica tu propio manifiesto",tryhint:"Pega JSON como el ejemplo ({\"capacity_g\":180,\"tubes\":[...]}) y planifica localmente.",plan:"Planificar cadena",limits:"Límites honestos: planificador local ilustrativo con umbrales inventados. No es un protocolo oficial de protección planetaria y no sustituye las reglas de misión de NASA/ESA, las instalaciones de contención ni las indicaciones de agencias.",sitelbl:"Sitio de recogida",massg:"Masa",temp:"Temperatura",priority:"Prioridad",sealedYes:"sellado",sealedNo:"SIN SELLAR",status_ready:"listo",status_attention:"atención",status_blocked:"bloqueado",unsealed:"tubo sin sellar — ruptura de contención en la cadena",hot:"sobre el techo de la cadena de frío — nota de contención térmica",over_capacity:"la masa total supera la capacidad de retorno",noalerts:"Sin alertas de contención. La cadena está limpia.",drop:"Dejar atrás primero:",ok:"Plan actualizado.",err:"JSON o manifiesto no válido.",stage_collect:"Recoger",stage_seal:"Sellar",stage_cache:"Depositar",stage_fetch:"Recuperar",stage_ascend:"Ascender",stage_return:"Retornar",stage_containment:"Recepción en contención"}};
let lang=localStorage.getItem("ara1496-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 if(sel>=d.tubes.length)sel=0;
 document.getElementById("chain").innerHTML=d.tubes.map((x,i)=>(i?'<span class="link"></span>':"")+
  '<button class="tube '+x.status+(i===sel?" sel":"")+'" data-i="'+i+'"><span class="capsule"><span class="fill" style="height:'+Math.min(92,x.mass_g/20*100)+'%"></span><span class="cap"></span></span><span class="tid">'+x.id+'</span><span class="tm">'+x.mass_g.toFixed(1)+' g · P'+x.priority+'</span></button>').join("");
 document.querySelectorAll(".tube").forEach(b=>b.onclick=()=>{sel=+b.dataset.i;render();});
 const x=d.tubes[sel];
 document.getElementById("detail").innerHTML="<strong>"+x.id+"</strong> · "+t["status_"+x.status]+"<br><b>"+t.sitelbl+":</b> "+x.site+"<br><b>"+t.massg+":</b> "+x.mass_g.toFixed(1)+" g · <b>"+t.priority+":</b> P"+x.priority+"<br><b>"+t.temp+":</b> "+x.temp_c.toFixed(1)+" °C · "+(x.sealed?t.sealedYes:t.sealedNo);
 document.getElementById("stages").innerHTML=d.stages.map((s,i)=>(i?'<span class="arrow">→</span>':"")+'<span class="stage'+(s.done?" done":"")+'">'+t["stage_"+s.key]+" "+Math.round(s.pct)+"%</span>").join("");
 document.getElementById("k-mass").textContent=d.total_mass_g.toFixed(1)+" g";
 document.getElementById("k-sealed").textContent=d.sealed_pct.toFixed(0)+"% ("+d.sealed_count+"/"+d.count+")";
 document.getElementById("k-ready").textContent=d.ready_count+"/"+d.count;
 document.getElementById("k-alerts").textContent=d.alerts.length;
 document.getElementById("k-cap").textContent=d.capacity_g.toFixed(1)+" g ("+d.mass_pct.toFixed(1)+"%)";
 document.getElementById("k-rem").textContent=d.remaining_g.toFixed(1)+" g";
 document.getElementById("massbar").style.width=Math.min(100,d.mass_pct)+"%";
 document.getElementById("drop").textContent=d.drop_candidates.length?t.drop+" "+d.drop_candidates.join(", "):"";
 document.getElementById("alerts").innerHTML=d.alerts.length?d.alerts.map(a=>'<div class="alert sev'+a.severity+'"><strong>'+(a.tube||"—")+'</strong><span>'+t[a.code]+'</span></div>').join(""):'<p class="note">'+t.noalerts+"</p>";}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1496-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({capacity_g:180,temp_limit_c:-20,tubes:[{id:"T-01",site:"Jezero Delta Front",mass_g:16.4,sealed:true,temp_c:-38,priority:5},{id:"T-08",site:"Dune Field Edge",mass_g:12.3,sealed:false,temp_c:-12,priority:1}]},null,2);
apply();
</script></body></html>`
