package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1144 — Hearing Plan</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#4a1030,transparent),radial-gradient(850px 540px at 112% 112%,#2e1065,transparent),#14081d;color:#fdf2f8}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fbcfe8;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ec4899,#8b5cf6);color:#fff}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#e9d5ff;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,1.25fr) minmax(260px,1fr);gap:18px;margin-top:22px}
@media(max-width:840px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4);min-width:0}
.stair{display:flex;align-items:flex-end;gap:8px;height:300px;border-bottom:3px solid rgba(244,114,182,.55);padding-top:34px}
.step{flex:1 1 0;min-width:0;border-radius:14px 14px 4px 4px;position:relative;background:linear-gradient(180deg,#f472b6,#8b5cf6);box-shadow:0 0 22px rgba(217,70,239,.35);transition:height .6s}
.step b{position:absolute;top:-30px;left:50%;transform:translateX(-50%);font-size:clamp(12px,2vw,19px);white-space:nowrap}
.step span{position:absolute;bottom:-30px;left:50%;transform:translateX(-50%);color:#f9a8d4;font-size:13px;white-space:nowrap}
.step .star{position:absolute;top:-52px;left:50%;transform:translateX(-50%);color:#facc15;font-size:18px}
.stairwrap{padding-bottom:38px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:clamp(26px,4vw,38px);display:block;overflow-wrap:anywhere}.kpi span{color:#e9d5ff;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.wrow{display:flex;flex-wrap:wrap;gap:8px 14px;align-items:center;justify-content:space-between;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #d946ef}
.wrow.mile{border-color:#facc15}.tag{display:inline-block;border-radius:999px;padding:3px 10px;background:rgba(217,70,239,.22);border:1px solid rgba(244,114,182,.5);font-size:12px;margin:2px}
textarea{width:100%;min-height:120px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#1b0a26;color:#fdf2f8;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#ec4899,#8b5cf6);color:#fff;cursor:pointer;margin-top:12px}
.note{color:#e9d5ff;font-size:14px;line-height:1.6;margin-top:16px}
.warn{border:1px solid rgba(250,204,21,.55);background:rgba(250,204,21,.08);border-radius:18px;padding:16px 20px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1144</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="stair"></h2><div class="stairwrap"><div class="stair" id="stair"></div></div>
<p class="note" data-i18n="stairhint"></p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="sessions"></span><b id="k-sessions">–</b></div>
<div class="kpi"><span data-i18n="minutes"></span><b id="k-minutes">–</b></div>
<div class="kpi"><span data-i18n="drop"></span><b id="k-drop">–</b></div>
<div class="kpi"><span data-i18n="pauseEvery"></span><b id="k-pause">–</b></div></div>
<h2 data-i18n="safety"></h2><div id="safety"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="weeklist"></h2><div id="weeks"></div></section>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="build"></button>
<p id="msg" class="note"></p></section>
<p class="note warn" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Hearing Plan",subtitle:"A gradual, week-by-week plan to step listening volume down with quiet pauses and rotating habits — local and private.",stair:"Volume staircase",stairhint:"Each step is the weekly volume cap: it only goes down, never up. ★ marks a 4-week milestone review.",indicators:"Plan totals",sessions:"Sessions",minutes:"Total minutes",drop:"Avg weekly drop",pauseEvery:"Quiet pause every",safety:"Safety notes",weeklist:"Week by week",week:"Week",cap:"cap",block:"listening block",pause:"quiet pause",milestone:"Milestone review",try:"Build your plan",tryhint:"Paste a profile JSON (goal, weeks 2–12, minutes_per_day 5–120, start_volume_pct, target_volume_pct lower than start, focus codes) and build locally.",build:"Build plan",limits:"Honest limits: a gradual-habit organizer only — not medical advice, diagnosis or treatment, and no substitute for an ENT doctor, speech therapist or audiologist. Sudden hearing loss: seek professional care urgently, the same day. Persistent ringing (tinnitus): see a professional. Never raise volume or noise exposure to compensate.",ok:"Plan updated.",err:"Invalid profile — check the ranges and focus codes.",quiet_breaks:"Quiet breaks",lower_volume_step:"Lower-volume step",caption_practice:"Caption practice",conversation_practice:"Conversation practice",noise_check:"Noise check",diary_review:"Diary review",note_quiet_breaks:"Take quiet breaks away from loud sound; never compensate by turning the volume up afterwards.",note_lower_volume_step:"Lower in small steps, at or below the weekly cap; never raise volume to chase clarity.",note_caption_practice:"Use captions as support; move closer or cut background noise instead of raising volume.",note_conversation_practice:"Practice in a quiet room; stop if listening feels painful or exhausting.",note_noise_check:"Reduce background noise at the source; do not mask it with louder audio.",note_diary_review:"Log ringing, pain or sudden changes and seek professional care promptly if they appear."},
pt:{title:"Plano de Audição",subtitle:"Plano gradual, semana a semana, para baixar o volume de escuta com pausas silenciosas e hábitos em rotação — local e privado.",stair:"Escada de volume",stairhint:"Cada degrau é o teto de volume da semana: só desce, nunca sobe. ★ marca a revisão de marco a cada 4 semanas.",indicators:"Totais do plano",sessions:"Sessões",minutes:"Minutos totais",drop:"Queda semanal média",pauseEvery:"Pausa silenciosa a cada",safety:"Notas de segurança",weeklist:"Semana a semana",week:"Semana",cap:"teto",block:"bloco de escuta",pause:"pausa silenciosa",milestone:"Revisão de marco",try:"Monte seu plano",tryhint:"Cole o JSON do perfil (goal, weeks 2–12, minutes_per_day 5–120, start_volume_pct, target_volume_pct menor que o inicial, códigos em focus) e monte localmente.",build:"Montar plano",limits:"Limites honestos: apenas um organizador de hábitos graduais — não é aconselhamento médico, diagnóstico nem tratamento, e não substitui otorrino, fonoaudiólogo ou audiologista. Perda auditiva súbita: procure atendimento profissional com urgência, no mesmo dia. Zumbido persistente: procure um profissional. Nunca aumente o volume nem a exposição a ruído para compensar.",ok:"Plano atualizado.",err:"Perfil inválido — confira os intervalos e os códigos de foco.",quiet_breaks:"Pausas silenciosas",lower_volume_step:"Passo de volume menor",caption_practice:"Prática com legendas",conversation_practice:"Prática de conversa",noise_check:"Checagem de ruído",diary_review:"Revisão do diário",note_quiet_breaks:"Faça pausas silenciosas longe de som alto; nunca compense aumentando o volume depois.",note_lower_volume_step:"Baixe em passos pequenos, no teto semanal ou abaixo; nunca aumente para buscar clareza.",note_caption_practice:"Use legendas como apoio; aproxime-se ou reduza o ruído de fundo em vez de aumentar o volume.",note_conversation_practice:"Pratique em ambiente silencioso; pare se escutar doer ou cansar.",note_noise_check:"Reduza o ruído de fundo na fonte; não o mascare com áudio mais alto.",note_diary_review:"Registre zumbido, dor ou mudanças súbitas e procure um profissional prontamente se aparecerem."},
es:{title:"Plan Auditivo",subtitle:"Plan gradual, semana a semana, para bajar el volumen de escucha con pausas silenciosas y hábitos en rotación — local y privado.",stair:"Escalera de volumen",stairhint:"Cada peldaño es el techo de volumen semanal: solo baja, nunca sube. ★ marca la revisión de hito cada 4 semanas.",indicators:"Totales del plan",sessions:"Sesiones",minutes:"Minutos totales",drop:"Bajada semanal media",pauseEvery:"Pausa silenciosa cada",safety:"Notas de seguridad",weeklist:"Semana a semana",week:"Semana",cap:"techo",block:"bloque de escucha",pause:"pausa silenciosa",milestone:"Revisión de hito",try:"Crea tu plan",tryhint:"Pega el JSON del perfil (goal, weeks 2–12, minutes_per_day 5–120, start_volume_pct, target_volume_pct menor que el inicial, códigos en focus) y créalo localmente.",build:"Crear plan",limits:"Límites honestos: solo un organizador de hábitos graduales — no es consejo médico, diagnóstico ni tratamiento, y no sustituye a un otorrino, logopeda o audiólogo. Pérdida auditiva súbita: busca atención profesional con urgencia, el mismo día. Zumbido persistente: consulta a un profesional. Nunca subas el volumen ni la exposición al ruido para compensar.",ok:"Plan actualizado.",err:"Perfil no válido — revisa los rangos y los códigos de enfoque.",quiet_breaks:"Pausas silenciosas",lower_volume_step:"Paso de volumen menor",caption_practice:"Práctica con subtítulos",conversation_practice:"Práctica de conversación",noise_check:"Revisión de ruido",diary_review:"Revisión del diario",note_quiet_breaks:"Haz pausas silenciosas lejos del sonido alto; nunca compenses subiendo el volumen después.",note_lower_volume_step:"Baja en pasos pequeños, en el techo semanal o por debajo; nunca subas para buscar claridad.",note_caption_practice:"Usa subtítulos como apoyo; acércate o reduce el ruido de fondo en vez de subir el volumen.",note_conversation_practice:"Practica en un ambiente silencioso; detente si escuchar duele o cansa.",note_noise_check:"Reduce el ruido de fondo en la fuente; no lo enmascares con audio más alto.",note_diary_review:"Registra zumbido, dolor o cambios súbitos y busca un profesional pronto si aparecen."}};
let lang=localStorage.getItem("ara1144-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("stair").innerHTML=d.weeks.map(w=>'<div class="step" style="height:'+w.volume_cap_pct+'%">'+(w.milestone?'<i class="star">★</i>':'')+'<b>'+w.volume_cap_pct+'%</b><span>'+t.week+' '+w.week+'</span></div>').join("");
 document.getElementById("k-sessions").textContent=d.summary.total_sessions;
 document.getElementById("k-minutes").textContent=d.summary.total_minutes;
 document.getElementById("k-drop").textContent=d.summary.avg_weekly_drop_pct+"%";
 document.getElementById("k-pause").textContent=d.summary.break_every_min+" min";
 document.getElementById("safety").innerHTML=d.safety_notes.map(n=>'<p class="note"><strong>'+t[n.code]+':</strong> '+t["note_"+n.code]+'</p>').join("");
 document.getElementById("weeks").innerHTML=d.weeks.map(w=>'<div class="wrow'+(w.milestone?" mile":"")+'"><strong>'+t.week+' '+w.week+' · '+t.cap+' '+w.volume_cap_pct+'%</strong><span>'+t.block+' '+w.listening_block_min+' min · '+t.pause+' '+w.break_min+' min</span><span>'+w.tasks.map(c=>'<span class="tag">'+t[c]+'</span>').join("")+(w.milestone?' <span class="tag">★ '+t.milestone+'</span>':"")+'</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1144-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({goal:"Listen comfortably at a lower volume",weeks:8,minutes_per_day:45,start_volume_pct:80,target_volume_pct:50,focus:["lower_volume_step","quiet_breaks","caption_practice","diary_review"]},null,2);
apply();
</script></body></html>`
