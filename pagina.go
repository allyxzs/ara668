package main

// A UI é a fachada de um restaurante: parede de tijolos, toldo listrado,
// placa verde com o nome e as estrelas douradas acendendo conforme a média
// ponderada, vitrine com o cardápio (temas), quadro de giz com a fila de
// resposta e campainha de alertas. Nada de painel genérico.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 668 · Coletor de Avaliações</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3d2a18;
background:#8a4b38;background-image:repeating-linear-gradient(0deg,#96553f 0 26px,#7c4230 26px 30px),
repeating-linear-gradient(90deg,transparent 0 58px,rgba(0,0,0,.18) 58px 62px)}
.fachada{max-width:980px;margin:0 auto;padding:0 14px 48px}
.toldo{height:64px;margin:0 -14px;background:repeating-linear-gradient(90deg,#2e4634 0 56px,#f3e2c7 56px 112px);
border-bottom:6px solid #22362a;border-radius:0 0 18px 18px;box-shadow:0 10px 18px rgba(0,0,0,.35)}
.placa{margin:26px auto 0;background:#2e4634;border:5px solid #c9a227;border-radius:12px;color:#f7ead2;
text-align:center;padding:20px 16px 14px;box-shadow:0 8px 22px rgba(0,0,0,.45),inset 0 0 0 2px #22362a}
.placa small{letter-spacing:.35em;text-transform:uppercase;color:#d8c690;font-size:11px}
.placa h1{margin:4px 0 2px;font-size:clamp(28px,5vw,44px);font-weight:700}
.placa p{margin:2px 0 8px;font-style:italic;color:#e8dcc0}
.estrelas{font-size:44px;line-height:1;letter-spacing:8px}
.estrelas .acesa{color:#e8b921;text-shadow:0 0 14px rgba(232,185,33,.85),0 2px 0 #8a6a10}
.estrelas .meia{color:#a98a3a}.estrelas .apagada{color:#55685a}
.media{font-size:17px;margin-top:6px}.media b{color:#e8b921;font-size:22px}
.vitrine{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:22px}
@media(max-width:720px){.vitrine{grid-template-columns:1fr}}
.quadro{background:#f7ead2;border:8px solid #5b3a22;border-radius:6px;padding:16px 18px;
box-shadow:0 8px 18px rgba(0,0,0,.4)}
.quadro h2{margin:0 0 10px;font-size:19px;border-bottom:2px dashed #b08d57;padding-bottom:6px}
.quadro.giz{background:#26332b;color:#eef3e6;border-color:#4a3220}
.quadro.giz h2{border-color:#5b6b5e}
.linha{display:flex;justify-content:space-between;gap:10px;padding:5px 0;border-bottom:1px dotted #cbb27f}
.barra{height:12px;background:#e5d3ae;border-radius:6px;overflow:hidden;margin:3px 0 8px}
.barra i{display:block;height:100%;background:#c9a227}
.item{border-left:4px solid #c9a227;padding:6px 10px;margin:10px 0;background:rgba(255,255,255,.06)}
.item.baixa{border-color:#d64541}
.item .sug{font-style:italic;color:#cfe0c8;font-size:14px;margin-top:4px}
.campainha{background:#7c2d26;color:#fbe9e7;border:5px solid #c9a227;border-radius:12px;
padding:14px 18px;margin-top:18px;box-shadow:0 8px 18px rgba(0,0,0,.4)}
.campainha h2{margin:0 0 6px;font-size:18px}
.balcao{background:#f7ead2;border:8px solid #5b3a22;border-radius:6px;padding:16px 18px;margin-top:18px}
textarea{width:100%;min-height:130px;font-family:ui-monospace,monospace;font-size:12.5px;
background:#fffaf0;border:1px solid #b08d57;border-radius:6px;padding:10px}
button{font-family:inherit;font-size:16px;background:#2e4634;color:#f7ead2;border:2px solid #c9a227;
border-radius:8px;padding:9px 20px;cursor:pointer;margin-top:10px}
button:hover{background:#3a5a44}
.rodape{text-align:center;color:#f0ddba;margin-top:22px;font-size:13.5px;font-style:italic}
</style></head><body><div class="fachada">
<div class="toldo"></div>
<header class="placa"><small>família ARA 6xx · automação &amp; integrações</small>
<h1>Coletor de Avaliações</h1>
<p>avaliações reunidas e respondidas num só lugar</p>
<div class="estrelas" id="estrelas">☆☆☆☆☆</div>
<div class="media" id="media">acendendo a placa…</div></header>

<div class="vitrine">
<section class="quadro"><h2>Cardápio da reputação — por fonte</h2><div id="fontes"></div>
<h2 style="margin-top:16px">Temas mais pedidos</h2><div id="temas"></div></section>
<section class="quadro giz"><h2>Quadro de giz — fila de resposta</h2><div id="fila"></div></section>
</div>

<section class="campainha" id="alertas" hidden><h2>🔔 Campainha — alertas de nota baixa</h2><div id="alertas-lista"></div></section>

<section class="balcao"><h2 style="margin-top:0">Balcão de importação</h2>
<p>Cole o JSON das suas avaliações (exportado por você de cada fonte). Nada sai desta máquina:
o coletor não consulta Google, iFood nem ninguém — quem traz os dados é você.</p>
<textarea id="entrada" spellcheck="false"></textarea>
<button id="analisar">Pendurar na fachada</button>
<span id="erro" style="color:#a33;margin-left:10px"></span></section>

<p class="rodape">ARA 668 · servidor só em 127.0.0.1:6680 · sugestões são rascunhos — revise antes de responder</p>
</div>
<script>
const $=id=>document.getElementById(id);
function estrelas(m){let h='';for(let i=1;i<=5;i++){const c=m>=i-.25?'acesa':(m>=i-.75?'meia':'apagada');h+='<span class="'+c+'">★</span>'}return h}
function mostrar(r){
 $('estrelas').innerHTML=estrelas(r.media_ponderada);
 $('media').innerHTML='média ponderada <b>'+r.media_ponderada.toFixed(2)+'</b> · '+r.total+' avaliações · '+r.respondidas+' respondidas ('+r.percentual_respondidas.toFixed(0)+'%)';
 $('fontes').innerHTML=r.por_fonte.map(f=>'<div class="linha"><span>'+f.fonte+' <small>('+f.total+' · peso '+f.peso+')</small></span><b>'+f.media.toFixed(2)+'</b></div><div class="barra"><i style="width:'+(f.media/5*100)+'%"></i></div>').join('');
 $('temas').innerHTML=r.temas.map(t=>'<div class="linha"><span>'+t.tema+'</span><span>'+t.mencoes+' menções · média '+t.media.toFixed(2)+'</span></div>').join('')||'<p>nenhum tema reconhecido</p>';
 $('fila').innerHTML=r.fila_resposta.map(it=>'<div class="item'+(it.nota<=2?' baixa':'')+'"><b>'+it.nota+'★ '+it.autor+'</b> <small>'+it.fonte+' · '+it.data+(it.tema?' · '+it.tema:'')+'</small><div class="sug">“'+it.sugestao+'”</div></div>').join('')||'<p>fila vazia — tudo respondido 🎉</p>';
 $('alertas').hidden=r.alertas.length===0;
 $('alertas-lista').innerHTML=r.alertas.map(a=>'<div>⚠ <b>'+a.autor+'</b> ('+a.fonte+') nota '+a.nota+' — '+a.motivo+'</div>').join('');
}
fetch('/api/demo').then(r=>r.json()).then(r=>{mostrar(r);
 $('entrada').value=JSON.stringify({pesos:{Google:2,iFood:1},avaliacoes:[
  {id:'x1',fonte:'Google',autor:'Você',nota:5,data:'2026-12-14',texto:'Atendimento ótimo e comida deliciosa',respondida:false},
  {id:'x2',fonte:'iFood',autor:'Cliente',nota:2,data:'2026-12-14',texto:'Demora e prato frio',respondida:false}]},null,2);});
$('analisar').onclick=async()=>{$('erro').textContent='';
 try{const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},body:$('entrada').value});
 const j=await r.json();if(!r.ok)throw new Error(j.erro||r.status);mostrar(j);}
 catch(e){$('erro').textContent='erro: '+e.message}};
</script></body></html>`
