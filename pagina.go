package main

// UI-objeto: prancheta de entregador — placa de madeira com prendedor de
// metal no topo, folha de romaneio presa, mapa de rotas desenhado à mão
// (ruas, alfinetes numerados e trajeto tracejado), etiquetas de encomenda
// com código de barras e carimbo de ENTREGUE. Sem CDN, sem fonte externa.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 501 — Logística &amp; Entregas · Prancheta</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#4c3a26;background-image:repeating-linear-gradient(90deg,#4c3a26 0 90px,#45341f 90px 92px);font-family:Verdana,Geneva,sans-serif;color:#3d2c17;padding:34px 12px}
.prancheta{max-width:920px;margin:0 auto;background:linear-gradient(160deg,#a9743f,#8a5a2e);border-radius:14px;padding:52px 26px 30px;position:relative;box-shadow:0 22px 48px rgba(0,0,0,.55)}
.prendedor{position:absolute;top:-14px;left:50%;transform:translateX(-50%);width:210px;height:52px;background:linear-gradient(#d9dde2,#9aa3ad);border-radius:10px 10px 6px 6px;box-shadow:0 5px 10px rgba(0,0,0,.4);text-align:center}
.prendedor:before{content:"";position:absolute;top:8px;left:50%;transform:translateX(-50%);width:74px;height:20px;border:5px solid #7d8791;border-bottom:0;border-radius:40px 40px 0 0}
.prendedor span{position:relative;top:30px;font-size:11px;letter-spacing:3px;color:#3c454e;font-weight:bold}
.folha{background:#fdf8ea;border-radius:3px;box-shadow:0 6px 18px rgba(0,0,0,.35);padding:26px 32px 30px;transform:rotate(-.4deg)}
h1{margin:0;font-size:29px;letter-spacing:1px;text-transform:uppercase}
.sub{color:#7a6547;margin:4px 0 6px;font-size:14px}
.resumo{display:flex;gap:10px;flex-wrap:wrap;margin:14px 0}
.quadro{border:2px solid #3d2c17;padding:8px 14px;background:#fffdf4;text-align:center;min-width:118px}
.quadro b{display:block;font-size:22px}.quadro small{letter-spacing:1px;text-transform:uppercase;font-size:10px;color:#7a6547}
.mapa{border:2px solid #b9a888;background:#eef2e2;margin:6px 0 18px}
.mapa svg{display:block;width:100%;height:auto}
h2{font-size:17px;text-transform:uppercase;letter-spacing:2px;border-bottom:3px double #3d2c17;padding-bottom:5px}
.etiquetas{display:grid;grid-template-columns:repeat(auto-fill,minmax(240px,1fr));gap:14px}
.etiqueta{position:relative;background:#fff;border:1.5px dashed #8a7a5c;padding:12px 14px 10px;box-shadow:2px 3px 0 rgba(61,44,23,.18)}
.etiqueta:nth-child(odd){transform:rotate(-.8deg)}.etiqueta:nth-child(even){transform:rotate(.7deg)}
.etiqueta .cod{font-weight:bold;letter-spacing:2px}
.etiqueta .dest{font-size:17px;margin:3px 0}
.etiqueta .meta{font-size:12.5px;color:#5c4a30;line-height:1.55}
.barras{height:26px;margin-top:8px;background:repeating-linear-gradient(90deg,#222 0 2px,#fff 2px 4px,#222 4px 7px,#fff 7px 9px,#222 9px 10px,#fff 10px 14px)}
.urgente{position:absolute;top:10px;right:10px;background:#b03a2e;color:#fff;font-size:10px;font-weight:bold;letter-spacing:1px;padding:3px 7px;transform:rotate(4deg)}
.selo{position:absolute;right:8px;bottom:34px;transform:rotate(-11deg);border:3px double #2e7d5b;color:#2e7d5b;font-weight:bold;letter-spacing:2px;padding:4px 10px;border-radius:5px;opacity:.88;background:rgba(255,255,255,.55)}
.selo.atraso{border-color:#c26d1b;color:#c26d1b}
.selo.vencida{border-color:#b03a2e;color:#b03a2e}
ol.rota{line-height:1.9;font-size:15px}
button.carimbar{font-family:inherit;background:#b03a2e;color:#fff;border:0;padding:11px 18px;border-radius:6px;cursor:pointer;font-weight:bold;letter-spacing:1px;box-shadow:0 4px 0 #7c271e}
button.carimbar:active{transform:translateY(3px);box-shadow:0 1px 0 #7c271e}
form{display:flex;gap:10px;flex-wrap:wrap;align-items:end;margin-top:12px}
label{font-size:12px;display:flex;flex-direction:column;gap:4px}
input{font-family:inherit;font-size:15px;padding:7px 9px;border:1px solid #b9a888;border-radius:5px;background:#fffdf4;width:104px}
button.calcular{font-family:inherit;background:#3d2c17;color:#fdf8ea;border:0;padding:10px 18px;border-radius:6px;cursor:pointer;font-size:15px}
#resultado-frete{font-size:18px;font-weight:bold}
.rodape{margin-top:22px;color:#8a7a5c;font-size:12.5px}
@media(max-width:640px){.folha{padding:20px 16px}.prancheta{padding:48px 12px 20px}}
</style></head><body>
<div class="prancheta">
<div class="prendedor"><span>DESPACHO · 501</span></div>
<div class="folha">
<h1>Romaneio do dia</h1>
<p class="sub">ARA 501 — Logística &amp; Entregas · rotas, fretes e prazos, só nesta máquina. Dados fictícios de exemplo · referência <span id="referencia">…</span>.</p>
<div class="resumo" id="resumo"></div>

<h2>Mapa da rota (desenhado na prancheta)</h2>
<div class="mapa"><svg viewBox="0 0 820 300" role="img" aria-label="Mapa desenhado da rota de entregas">
<rect width="820" height="300" fill="#eef2e2"/>
<g stroke="#cfd8bd" stroke-width="14"><path d="M0 70 H820"/><path d="M0 160 H820"/><path d="M0 245 H820"/><path d="M140 0 V300"/><path d="M330 0 V300"/><path d="M520 0 V300"/><path d="M690 0 V300"/></g>
<g stroke="#fff" stroke-width="2" stroke-dasharray="10 8"><path d="M0 70 H820"/><path d="M0 160 H820"/><path d="M0 245 H820"/><path d="M140 0 V300"/><path d="M330 0 V300"/><path d="M520 0 V300"/><path d="M690 0 V300"/></g>
<rect x="356" y="86" width="138" height="58" fill="#cfe0c2"/><text x="425" y="120" text-anchor="middle" font-size="13" fill="#5c7350">praça</text>
<path d="M70 245 L140 160 L330 160 L520 70 L690 70 L690 245" fill="none" stroke="#b03a2e" stroke-width="4" stroke-dasharray="12 8" stroke-linecap="round"/>
<g font-family="Verdana,sans-serif" font-size="13" font-weight="bold" text-anchor="middle">
<circle cx="70" cy="245" r="15" fill="#3d2c17"/><text x="70" y="250" fill="#fdf8ea">CD</text>
<circle cx="140" cy="160" r="14" fill="#b03a2e"/><text x="140" y="165" fill="#fff">1</text>
<circle cx="330" cy="160" r="14" fill="#b58900"/><text x="330" y="165" fill="#fff">2</text>
<circle cx="520" cy="70" r="14" fill="#38618c"/><text x="520" y="75" fill="#fff">3</text>
<circle cx="690" cy="245" r="14" fill="#38618c"/><text x="690" y="250" fill="#fff">4</text>
</g>
<g font-family="Verdana,sans-serif" font-size="12" fill="#5c4a30">
<text x="70" y="282" text-anchor="middle">base</text>
<text x="140" y="132" text-anchor="middle">E-105 Alto da Serra</text>
<text x="330" y="190" text-anchor="middle">E-103 Vila Nova</text>
<text x="520" y="42" text-anchor="middle">E-104 Centro</text>
<text x="690" y="282" text-anchor="middle">E-106 Distrito</text>
</g></svg></div>

<h2>Etiquetas das encomendas</h2>
<div class="etiquetas" id="etiquetas"></div>
<p style="margin-top:18px"><button class="carimbar" id="btn-carimbo" type="button">CARIMBAR PRÓXIMA ENTREGA</button>
<span id="aviso-carimbo" aria-live="polite"></span></p>

<h2>Ordem da rota</h2>
<ol class="rota" id="rota"></ol>

<h2>Calcular frete (sua tabela)</h2>
<form id="form-frete">
<label>Peso (kg)<input id="peso" type="number" step="0.1" value="2" required></label>
<label>Distância (km)<input id="km" type="number" step="0.1" value="5" required></label>
<label>Base (R$)<input id="base" type="number" step="0.01" value="12" required></label>
<label>R$/kg<input id="porkg" type="number" step="0.01" value="2.5" required></label>
<label>R$/km<input id="porkm" type="number" step="0.01" value="0.8" required></label>
<label><span>Urgente (+50%)</span><input id="urgente" type="checkbox" style="width:auto"></label>
<button class="calcular" type="submit">Calcular</button>
<span id="resultado-frete" aria-live="polite"></span>
</form>
<p class="rodape" id="observacao"></p>
<p class="rodape">Prancheta gerada localmente pelo ARA 501 · 127.0.0.1:5010 · nenhum dado sai da máquina.</p>
</div></div>
<script>
function brl(v){return 'R$ '+v.toFixed(2).replace('.',',').replace(/\B(?=(\d{3})+(?!\d))/g,'.')}
var abertas=[];
fetch('/api/demo').then(function(r){return r.json()}).then(function(d){
  document.getElementById('referencia').textContent=d.referencia;
  var quadros=[[d.entregues+'/'+d.total,'entregues'],[d.taxaEntrega.toFixed(1).replace('.',',')+'%','taxa do dia'],
    [d.atrasadas,'com atraso'],[brl(d.freteTotal),'frete total'],[d.distanciaRotaKm.toFixed(1).replace('.',',')+' km','rota aberta']];
  document.getElementById('resumo').innerHTML=quadros.map(function(q){
    return '<div class="quadro"><b>'+q[0]+'</b><small>'+q[1]+'</small></div>'}).join('');
  document.getElementById('etiquetas').innerHTML=d.entregas.map(function(e){
    var selo='';
    if(e.situacao==='entregue no prazo')selo='<span class="selo">ENTREGUE</span>';
    else if(e.situacao==='entregue com atraso')selo='<span class="selo atraso">ENTREGUE +'+e.atrasoMin+' MIN</span>';
    else if(e.situacao==='atrasada')selo='<span class="selo vencida">ATRASADA '+e.atrasoMin+' MIN</span>';
    return '<article class="etiqueta" id="etq-'+e.codigo+'">'+(e.urgente?'<span class="urgente">URGENTE</span>':'')+
      '<div class="cod">'+e.codigo+'</div><div class="dest">'+e.destinatario+'</div>'+
      '<div class="meta">'+e.bairro+' · '+e.pesoKg.toFixed(1).replace('.',',')+' kg · '+e.distanciaKm.toFixed(1).replace('.',',')+' km<br>'+
      'prazo '+e.prazo+'<br>frete '+brl(e.frete)+' · '+e.situacao+'</div><div class="barras"></div>'+selo+'</article>';
  }).join('');
  abertas=d.rota.slice();
  document.getElementById('rota').innerHTML=d.rota.map(function(p){
    return '<li><strong>'+p.codigo+'</strong> '+p.destinatario+' ('+p.bairro+') · prazo '+p.prazo+
      ' · '+p.distanciaKm.toFixed(1).replace('.',',')+' km · acumulado '+p.acumuladoKm.toFixed(1).replace('.',',')+' km</li>'}).join('');
  document.getElementById('observacao').textContent=d.observacao;
});
document.getElementById('btn-carimbo').addEventListener('click',function(){
  var proxima=abertas.shift();
  var aviso=document.getElementById('aviso-carimbo');
  if(!proxima){aviso.textContent=' Rota concluída: nada aberto para carimbar.';return}
  var etq=document.getElementById('etq-'+proxima.codigo);
  var selo=document.createElement('span');selo.className='selo';selo.textContent='ENTREGUE';
  etq.appendChild(selo);
  aviso.textContent=' '+proxima.codigo+' carimbada como entregue (só nesta tela).';
});
document.getElementById('form-frete').addEventListener('submit',function(ev){
  ev.preventDefault();
  var g=function(id){return parseFloat(document.getElementById(id).value)};
  fetch('/api/frete',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
    tabela:{base:g('base'),porKg:g('porkg'),porKm:g('porkm'),urgentePct:50},
    pesoKg:g('peso'),distanciaKm:g('km'),urgente:document.getElementById('urgente').checked})})
  .then(function(r){return r.json()}).then(function(d){
    document.getElementById('resultado-frete').textContent=d.erro?d.erro:('Frete: '+d.freteFormatado);
  });
});
</script></body></html>
`
