package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1088 · Public Lighting Guardian</title>
<style>
:root{--acc:#ff6b6b;--acc2:#ffb35c;--bg:#070b16;--txt:#eef2ff;--mut:#9aa7c7;--line:rgba(255,255,255,.12)}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:radial-gradient(900px 500px at 85% -10%,color-mix(in srgb,var(--acc) 22%,transparent),transparent),radial-gradient(700px 420px at -10% 110%,color-mix(in srgb,var(--acc2) 16%,transparent),transparent),var(--bg);color:var(--txt);min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:28px 20px 48px}
header.top{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:16px;align-items:center;flex-wrap:wrap}
.mark{width:58px;height:58px;border-radius:18px;background:linear-gradient(140deg,var(--acc),var(--acc2));display:grid;place-items:center;font-weight:900;color:#0a0f1e;font-size:19px;box-shadow:0 10px 30px -10px var(--acc)}
h1{margin:0;font-size:clamp(24px,4vw,38px);line-height:1.1}
.tag{color:var(--mut);margin:4px 0 0}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);border:1px solid var(--line);border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:var(--mut);font-weight:800;padding:8px 16px;border-radius:999px;cursor:pointer}
.langs button.on{background:var(--acc);color:#0a0f1e}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px;margin:26px 0}
.kpi{background:rgba(255,255,255,.05);border:1px solid var(--line);border-radius:20px;padding:18px;backdrop-filter:blur(8px)}
.kpi b{display:block;font-size:clamp(26px,3.4vw,40px);line-height:1.05;background:linear-gradient(90deg,var(--acc),var(--acc2));-webkit-background-clip:text;background-clip:text;color:transparent}
.kpi span{color:var(--mut);font-size:13px}
.card{background:rgba(255,255,255,.045);border:1px solid var(--line);border-radius:24px;padding:22px;margin:16px 0;backdrop-filter:blur(8px)}
.card h2{margin:0 0 4px;font-size:22px}.sub{color:var(--mut);margin:0 0 18px}
.card h3{margin:0 0 14px}
.rows{display:flex;flex-direction:column;gap:8px}
.row{display:flex;justify-content:space-between;gap:14px;flex-wrap:wrap;border-bottom:1px dashed var(--line);padding-bottom:8px;color:var(--mut)}
.row b{color:var(--txt)}
.pill{border:1px solid var(--glow,var(--acc));color:var(--glow,var(--acc));border-radius:999px;padding:2px 12px;font-size:12px;font-weight:800}
.note{color:var(--mut);font-size:14px;line-height:1.55}
footer{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;color:var(--mut);font-size:13px;margin-top:22px}
.matrix{display:flex;flex-direction:column;gap:8px;overflow-x:auto}.mrow{display:grid;grid-template-columns:minmax(150px,1.4fr) repeat(3,minmax(90px,1fr)) 74px;gap:10px;align-items:center;background:rgba(255,255,255,.04);border:1px solid var(--line);border-radius:16px;padding:12px 16px;min-width:560px}.mhead{background:transparent;border:0;color:var(--mut);font-size:12px;text-transform:uppercase;letter-spacing:.08em}.mname{font-weight:700}.cell{position:relative;background:rgba(255,255,255,.06);border-radius:10px;height:26px;overflow:hidden}.cell i{position:absolute;inset:0 auto 0 0;background:linear-gradient(90deg,#ffb35c,var(--acc));opacity:.55}.cell b{position:relative;padding:3px 10px;display:block}.score{font-size:30px;font-weight:800;color:var(--glow);text-align:right}.queue{margin:0;padding-left:22px;display:flex;flex-direction:column;gap:10px}.queue li{display:flex;flex-wrap:wrap;gap:8px;align-items:center}.act{color:var(--mut)}
</style>
</head>
<body>
<div class="wrap">
<header class="top">
  <div class="brand"><div class="mark">1088</div>
    <div><h1 data-i18n="name">Public Lighting Guardian</h1><p class="tag" data-i18n="tagline"></p></div></div>
  <nav class="langs" aria-label="Language">
    <button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
  </nav>
</header>
<section class="kpis">
  <div class="kpi"><b id="k1v">–</b><span data-i18n="k1"></span></div>
  <div class="kpi"><b id="k2v">–</b><span data-i18n="k2"></span></div>
  <div class="kpi"><b id="k3v">–</b><span data-i18n="k3"></span></div>
  <div class="kpi"><b id="k4v">–</b><span data-i18n="k4"></span></div>
</section>
<section class="card"><h2 data-i18n="hero"></h2><p class="sub" data-i18n="heroSub"></p><div id="hero"></div></section>
<section class="card" id="detail"></section>
<section class="card"><p class="note" data-i18n="note"></p></section>
<footer><span data-i18n="local"></span><span data-i18n="demoData"></span><span>ARA 1088 · 127.0.0.1:10880</span></footer>
</div>
<script>
var I18N = {
 "en": {
  "name": "Public Lighting Guardian",
  "tagline": "Risk seen early is an accident that never happens.",
  "hero": "Risk matrix by street segment",
  "heroSub": "Outages, exposed wiring and vandalism scored per segment — sorted by priority.",
  "k1": "Segments watched",
  "k2": "Critical / high",
  "k3": "Highest risk score",
  "k4": "Exposed wiring points",
  "a": "outages",
  "b": "exposed wiring",
  "c": "vandalism",
  "d": "risk",
  "e": "priority",
  "f": "next action",
  "good": "Low",
  "watch": "Medium",
  "critical": "Critical",
  "high": "High",
  "act_fix": "Isolate and repair wiring now",
  "act_patrol": "Patrol + anti-vandalism fittings",
  "act_inspect": "Schedule inspection this week",
  "act_watch": "Keep on routine watch",
  "detail": "Priority queue",
  "note": "Demo data is fictional and fixed. Scores are a triage heuristic from reported counts — they do not replace a field inspection or the utility's safety procedures. Exposed wiring: keep distance and call the utility/emergency number.",
  "local": "Local & private · 127.0.0.1 only · no telemetry",
  "demoData": "Deterministic offline demo"
 },
 "pt": {
  "name": "Guardião de Iluminação Pública",
  "tagline": "Risco visto cedo é acidente que não acontece.",
  "hero": "Matriz de risco por trecho",
  "heroSub": "Apagões, fiação exposta e vandalismo pontuados por trecho — ordenado por prioridade.",
  "k1": "Trechos vigiados",
  "k2": "Críticos / altos",
  "k3": "Maior pontuação de risco",
  "k4": "Pontos de fiação exposta",
  "a": "apagões",
  "b": "fiação exposta",
  "c": "vandalismo",
  "d": "risco",
  "e": "prioridade",
  "f": "próxima ação",
  "good": "Baixo",
  "watch": "Médio",
  "critical": "Crítico",
  "high": "Alto",
  "act_fix": "Isolar e reparar a fiação já",
  "act_patrol": "Ronda + luminárias antivandalismo",
  "act_inspect": "Agendar inspeção nesta semana",
  "act_watch": "Manter na ronda de rotina",
  "detail": "Fila de prioridade",
  "note": "Dados da demo são fictícios e fixos. A pontuação é uma heurística de triagem a partir de contagens relatadas — não substitui inspeção de campo nem os procedimentos de segurança da concessionária. Fiação exposta: mantenha distância e ligue para a concessionária/emergência.",
  "local": "Local e privado · só 127.0.0.1 · sem telemetria",
  "demoData": "Demo offline determinística"
 },
 "es": {
  "name": "Guardián del Alumbrado Público",
  "tagline": "Riesgo visto temprano es accidente que no ocurre.",
  "hero": "Matriz de riesgo por tramo",
  "heroSub": "Apagones, cableado expuesto y vandalismo puntuados por tramo — ordenado por prioridad.",
  "k1": "Tramos vigilados",
  "k2": "Críticos / altos",
  "k3": "Mayor puntuación de riesgo",
  "k4": "Puntos de cableado expuesto",
  "a": "apagones",
  "b": "cableado expuesto",
  "c": "vandalismo",
  "d": "riesgo",
  "e": "prioridad",
  "f": "próxima acción",
  "good": "Bajo",
  "watch": "Medio",
  "critical": "Crítico",
  "high": "Alto",
  "act_fix": "Aislar y reparar el cableado ya",
  "act_patrol": "Ronda + luminarias antivandálicas",
  "act_inspect": "Programar inspección esta semana",
  "act_watch": "Mantener en ronda de rutina",
  "detail": "Cola de prioridad",
  "note": "Los datos de la demo son ficticios y fijos. La puntuación es una heurística de triaje desde conteos relatados — no reemplaza la inspección de campo ni los procedimientos de seguridad de la concesionaria. Cableado expuesto: mantén distancia y llama a la concesionaria/emergencias.",
  "local": "Local y privado · solo 127.0.0.1 · sin telemetría",
  "demoData": "Demo sin conexión determinista"
 }
};
var DEMO = {"agent": "ara1088", "reference_date": "2026-12-17", "segments": [{"name": "Terminal Norte", "outages": 4, "exposed_wiring": 4, "vandalism": 3, "age_years": 22, "foot_traffic": 10, "risk": 100.0, "priority": "critical", "action": "fix"}, {"name": "Beco do Mercado", "outages": 11, "exposed_wiring": 2, "vandalism": 6, "age_years": 15, "foot_traffic": 6, "risk": 100.0, "priority": "critical", "action": "patrol"}, {"name": "Av. Central — quadra 4", "outages": 6, "exposed_wiring": 3, "vandalism": 2, "age_years": 18, "foot_traffic": 9, "risk": 90.4, "priority": "critical", "action": "fix"}, {"name": "Passarela do Rio", "outages": 4, "exposed_wiring": 1, "vandalism": 3, "age_years": 12, "foot_traffic": 7, "risk": 58.8, "priority": "high", "action": "inspect"}, {"name": "Rua das Flores", "outages": 2, "exposed_wiring": 0, "vandalism": 1, "age_years": 6, "foot_traffic": 5, "risk": 23.2, "priority": "good", "action": "watch"}, {"name": "Praça da Matriz", "outages": 1, "exposed_wiring": 0, "vandalism": 0, "age_years": 4, "foot_traffic": 8, "risk": 16.4, "priority": "good", "action": "watch"}], "summary": {"segments": 6, "critical_high": 4, "max_risk": 100.0, "exposed_wiring": 10}};
var lang = localStorage.getItem('ara1088-lang') || 'en';
if (!I18N[lang]) lang = 'en';
function t(k){ return I18N[lang][k] || k; }
function row(label, value){ return '<div class="row"><span>'+label+'</span><b>'+value+'</b></div>'; }
function setKpis(v){ for (var i=0;i<4;i++) document.getElementById('k'+(i+1)+'v').textContent = v[i]; }

function heat(v){ return v>=70?'#ff4757':(v>=45?'#ff6b6b':(v>=25?'#ffb35c':'#3ddc84')); }
function renderHero(d){
  var html = '<div class="matrix"><div class="mrow mhead"><span></span><span>'+t('a')+'</span><span>'
    + t('b')+'</span><span>'+t('c')+'</span><span>'+t('d')+'</span></div>';
  d.segments.forEach(function(s){
    html += '<div class="mrow"><span class="mname">'+s.name+'</span>'
      + cell(s.outages, 12) + cell(s.exposed_wiring, 5) + cell(s.vandalism, 7)
      + '<span class="score" style="--glow:'+heat(s.risk)+'">'+s.risk.toFixed(0)+'</span></div>';
  });
  html += '</div>';
  document.getElementById('hero').innerHTML = html;
  var html2 = '<h3>'+t('detail')+'</h3><ol class="queue">';
  d.segments.forEach(function(s){
    html2 += '<li><b>'+s.name+'</b> <span class="pill" style="--glow:'+heat(s.risk)+'">'+t(s.priority)+'</span>'
      + '<span class="act">'+t('act_'+s.action)+'</span></li>';
  });
  document.getElementById('detail').innerHTML = html2 + '</ol>';
}
function cell(v, max){
  var p = Math.min(100, v/max*100);
  return '<span class="cell"><i style="width:'+p+'%"></i><b>'+v+'</b></span>';
}

function renderAll(){
  document.documentElement.lang = lang === 'pt' ? 'pt-BR' : lang;
  document.title = 'ARA 1088 · ' + t('name');
  Array.prototype.forEach.call(document.querySelectorAll('[data-i18n]'), function(el){
    el.textContent = t(el.getAttribute('data-i18n'));
  });
  Array.prototype.forEach.call(document.querySelectorAll('[data-lang]'), function(el){
    el.classList.toggle('on', el.getAttribute('data-lang') === lang);
  });
  setKpis([d.summary.segments, d.summary.critical_high, d.summary.max_risk.toFixed(0), d.summary.exposed_wiring]);
  renderHero(DEMO);
}
Array.prototype.forEach.call(document.querySelectorAll('[data-lang]'), function(el){
  el.addEventListener('click', function(){
    lang = el.getAttribute('data-lang');
    localStorage.setItem('ara1088-lang', lang);
    renderAll();
  });
});
renderAll();
fetch('/api/demo').then(function(r){ return r.json(); }).then(function(d){ DEMO = d; renderAll(); }).catch(function(){});
</script>
</body>
</html>
`
