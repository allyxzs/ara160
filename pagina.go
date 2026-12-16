package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Pagina: preto, vidro, neon lima; teclado desenhado como herói e
// PPM em número enorme, com precisão ao vivo.
func Pagina() string {
	linhas := []string{"1234567890", "QWERTYUIOP", "ASDFGHJKLÇ", "ZXCVBNM"}
	var teclado strings.Builder
	for _, linha := range linhas {
		teclado.WriteString(`<div class="linha">`)
		for _, tecla := range linha {
			fmt.Fprintf(&teclado, `<span class="tecla" data-tecla="%c">%c</span>`, tecla, tecla)
		}
		teclado.WriteString(`</div>`)
	}
	textosJSON, _ := json.Marshal(Textos)
	return fmt.Sprintf(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 160 · Digitação Fluente</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#f7fee7;
background:radial-gradient(900px 500px at 85%% -10%%,#1a2e05 0,transparent 60%%),
radial-gradient(700px 500px at -10%% 40%%,#101a05 0,transparent 55%%),#050805;min-height:100vh}
.wrap{max-width:1180px;margin:auto;padding:28px 22px 60px}
nav{display:flex;gap:10px;flex-wrap:wrap;margin-bottom:22px}
nav span{padding:8px 16px;border-radius:999px;background:rgba(163,230,53,.12);
border:1px solid rgba(190,242,100,.4);font-size:14px}nav b{color:#bef264}
.card{background:rgba(26,46,5,.45);border:1px solid rgba(190,242,100,.3);border-radius:28px;
padding:28px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.5)}
.hero{display:grid;grid-template-columns:1.25fr .75fr;gap:22px}@media(max-width:900px){.hero{grid-template-columns:1fr}}
h1{font-size:50px;margin:6px 0;line-height:1.03}h1 em{color:#a3e635;font-style:normal}
.sub{color:#d9f99d;font-size:17px;line-height:1.55}
.teclado{margin-top:24px;display:grid;gap:9px}
.linha{display:flex;gap:9px;justify-content:center}
.tecla{width:52px;height:52px;display:grid;place-items:center;border-radius:13px;font-weight:700;
background:rgba(163,230,53,.07);border:1px solid rgba(190,242,100,.35);color:#ecfccb;transition:all .12s}
.tecla.acesa{background:#a3e635;color:#1a2e05;box-shadow:0 0 26px rgba(163,230,53,.8);transform:translateY(2px)}
.ppm{text-align:center}.ppm .numero{font-size:150px;font-weight:800;color:#a3e635;line-height:1;
text-shadow:0 0 60px rgba(163,230,53,.45)}
.ppm .rotulo{color:#bef264;letter-spacing:3px;text-transform:uppercase}
.stats{display:flex;justify-content:space-around;margin-top:20px}.stats b{font-size:36px;color:#bef264;display:block}
.stats small{color:#a3b18a}
h2{font-size:28px;margin:38px 0 6px}.hint{color:#bef264;margin:0 0 16px}
.pilulas{display:flex;gap:10px;flex-wrap:wrap;margin-bottom:16px}
.pilulas button{font:inherit;padding:9px 18px;border-radius:999px;cursor:pointer;
background:rgba(163,230,53,.1);border:1px solid rgba(190,242,100,.45);color:#ecfccb}
.pilulas button.ativo{background:#a3e635;color:#1a2e05;font-weight:700}
#alvo{font-size:26px;line-height:1.65;letter-spacing:.4px;font-family:ui-monospace,monospace}
#alvo .ok{color:#a3e635}#alvo .erro{color:#f87171;text-decoration:underline}
#alvo .atual{background:rgba(163,230,53,.3);border-radius:4px}
textarea{width:100%%;min-height:84px;font:inherit;font-size:20px;border-radius:16px;padding:14px;margin-top:16px;
background:rgba(5,8,5,.8);border:1px solid rgba(190,242,100,.45);color:#f7fee7}
button.acao{font:inherit;font-weight:700;border:0;border-radius:14px;padding:12px 18px;
background:#65a30d;color:white;cursor:pointer;margin-top:12px}
</style></head><body><div class="wrap">
<nav><span><b>ARA 160</b> · Digitação Fluente</span><span>Velocidade e precisão</span>
<span>127.0.0.1:1600 · local e privado</span></nav>
<section class="hero">
<div class="card"><h1>Dedos calmos,<br><em>palavras rápidas</em>.</h1>
<p class="sub">Teste de digitação com precisão ao vivo: o cronômetro começa na
primeira tecla, o teclado acende com você e o PPM sobe em tempo real.</p>
<div class="teclado">%s</div></div>
<div class="card ppm"><div class="rotulo">palavras por minuto</div>
<div class="numero" id="ppm">0</div>
<div class="stats"><div><b id="precisao">100%%</b><small>precisão</small></div>
<div><b id="tempo">0s</b><small>tempo</small></div>
<div><b id="nivel">—</b><small>nível</small></div></div></div></section>

<h2>Teste de digitação</h2><p class="hint">Escolha um texto e digite na caixa — sem olhar para o teclado, se conseguir.</p>
<div class="card"><div class="pilulas" id="pilulas"></div>
<div id="alvo"></div>
<textarea id="entrada" placeholder="Comece a digitar aqui…" autocomplete="off"></textarea>
<button class="acao" onclick="reiniciar()">Reiniciar teste</button></div>
</div><script>
const textos=%s;let atual=2,inicio=null,intervalo=null;
const alvoEl=document.getElementById('alvo'),entrada=document.getElementById('entrada');
const pilulas=document.getElementById('pilulas');
textos.forEach((t,i)=>{const b=document.createElement('button');
b.textContent=t.nivel+' · '+t.titulo;b.onclick=()=>{atual=i;reiniciar()};pilulas.appendChild(b)});
function nivel(ppm){return ppm<20?'iniciante':ppm<35?'básico':ppm<50?'intermediário':ppm<70?'avançado':'profissional'}
function desenhar(){const alvo=textos[atual].texto,dig=entrada.value;
alvoEl.innerHTML=[...alvo].map((c,i)=>{const cls=i<dig.length?(dig[i]===c?'ok':'erro'):(i===dig.length?'atual':'');
return '<span class="'+cls+'">'+c+'</span>'}).join('');
[...pilulas.children].forEach((b,i)=>b.classList.toggle('ativo',i===atual))}
function medir(){const alvo=textos[atual].texto,dig=entrada.value;
if(!inicio||!dig.length)return;
const seg=(Date.now()-inicio)/1000;let ok=0;
for(let i=0;i<Math.min(alvo.length,dig.length);i++)if(dig[i]===alvo[i])ok++;
const ppm=Math.round((ok/5)/(seg/60));
document.getElementById('ppm').textContent=ppm;
document.getElementById('precisao').textContent=Math.round(ok/dig.length*100)+'%%';
document.getElementById('tempo').textContent=seg.toFixed(0)+'s';
document.getElementById('nivel').textContent=nivel(ppm);
if(dig.length>=alvo.length)clearInterval(intervalo)}
entrada.addEventListener('input',()=>{if(!inicio){inicio=Date.now();
intervalo=setInterval(medir,250)}desenhar();medir()});
entrada.addEventListener('keydown',e=>{const t=document.querySelector(
'.tecla[data-tecla="'+e.key.toUpperCase()+'"]');
if(t){t.classList.add('acesa');setTimeout(()=>t.classList.remove('acesa'),160)}});
function reiniciar(){inicio=null;clearInterval(intervalo);entrada.value='';
document.getElementById('ppm').textContent='0';
document.getElementById('precisao').textContent='100%%';
document.getElementById('tempo').textContent='0s';
document.getElementById('nivel').textContent='—';desenhar();entrada.focus()}
desenhar();
</script></body></html>`, teclado.String(), textosJSON)
}
