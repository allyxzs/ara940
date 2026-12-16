package main

// paginaHTML é a pista de atletismo: raias de terra batida com número,
// corredor por competidor, cronômetro da largada, pódio e cartões do
// árbitro com os alertas de armadilha. Sem CDN, sem rede externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 940 — Benchmarks de IA · Pista Honesta</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif;
         background:#2e5d3a; color:#fdf6e3; }
  header { display:flex; align-items:center; gap:18px; padding:18px 26px 6px; flex-wrap:wrap; }
  h1 { margin:0; font-size:30px; letter-spacing:.5px; }
  .slogan { font-style:italic; color:#cfe3cf; margin:2px 0 0; }
  .aviso { margin:10px 26px; padding:10px 14px; background:#24492d;
           border:1px dashed #f4c542; border-radius:8px; font-size:14px; }
  /* cronômetro de pulso do árbitro */
  .cronometro { margin-left:auto; width:118px; height:118px; border-radius:50%;
    background:#1c1c1e; border:6px solid #c0c8ce; position:relative;
    box-shadow:0 4px 14px rgba(0,0,0,.45); flex:0 0 auto; }
  .cronometro::before { content:""; position:absolute; top:-22px; left:50%;
    transform:translateX(-50%); width:34px; height:18px; background:#c0c8ce;
    border-radius:6px 6px 0 0; }
  .cronometro .tempo { position:absolute; inset:0; display:flex; align-items:center;
    justify-content:center; font-family:"Courier New",monospace; font-size:22px;
    font-weight:bold; color:#f4c542; }
  .cronometro .rotulo { position:absolute; bottom:18px; width:100%; text-align:center;
    font-size:10px; letter-spacing:2px; color:#cfe3cf; }
  .controles { padding:6px 26px 14px; display:flex; gap:12px; align-items:center; flex-wrap:wrap; }
  button { font-family:inherit; font-size:16px; cursor:pointer; border:none;
    background:#f4c542; color:#3a2a10; padding:10px 22px; border-radius:999px;
    font-weight:bold; box-shadow:0 3px 0 #a97e1e; }
  button:active { transform:translateY(2px); box-shadow:0 1px 0 #a97e1e; }
  /* a pista */
  .pista { margin:0 26px; background:#b5523c; border:4px solid #8f3d2b;
    border-radius:10px; padding:10px 0 4px; position:relative; overflow:hidden;
    box-shadow:inset 0 0 60px rgba(0,0,0,.25); }
  .chegada { position:absolute; top:0; bottom:0; right:64px; width:14px;
    background:repeating-conic-gradient(#fdf6e3 0 25%, #222 0 50%) 0 0/14px 14px; }
  .raia { display:flex; align-items:center; gap:10px; height:58px; padding:0 14px;
    border-bottom:3px dashed #fdf6e3; position:relative; }
  .raia:last-child { border-bottom:none; }
  .numero { font-family:"Courier New",monospace; font-size:24px; font-weight:bold;
    width:30px; text-align:center; color:#fdf6e3; text-shadow:1px 1px 0 #8f3d2b; }
  .quem { width:190px; flex:0 0 auto; }
  .quem b { display:block; font-size:15px; line-height:1.1; }
  .quem span { font-size:12px; font-style:italic; color:#f3d9c8; }
  .trilho { flex:1; position:relative; height:100%; }
  .bigode { position:absolute; top:50%; height:5px; background:rgba(253,246,227,.85);
    transform:translateY(-50%); border-radius:3px; }
  .corredor { position:absolute; top:50%; width:34px; height:34px; border-radius:50%;
    transform:translate(-50%,-50%); border:3px solid #fdf6e3; display:flex;
    align-items:center; justify-content:center; font-family:"Courier New",monospace;
    font-weight:bold; color:#222; transition:left 1.6s cubic-bezier(.2,.7,.3,1);
    box-shadow:0 3px 6px rgba(0,0,0,.4); }
  .marca { width:118px; flex:0 0 auto; font-family:"Courier New",monospace; font-size:13px; }
  /* pódio */
  .podio { display:flex; align-items:flex-end; justify-content:center; gap:8px;
    margin:26px 26px 6px; }
  .degrau { width:190px; text-align:center; }
  .degrau .nome { font-size:15px; margin-bottom:6px; min-height:36px; }
  .bloco { background:#e8ddc8; color:#5a4a2a; border:2px solid #8a7a5a;
    display:flex; align-items:center; justify-content:center;
    font-size:30px; font-weight:bold; }
  /* cartões do árbitro */
  .cartoes { margin:16px 26px; display:grid; gap:10px;
    grid-template-columns:repeat(auto-fit,minmax(300px,1fr)); }
  .cartao { background:#f7e26b; color:#4a3a10; border-radius:8px; padding:12px 16px;
    font-size:14px; box-shadow:0 3px 8px rgba(0,0,0,.3); transform:rotate(-.4deg); }
  .cartao b { display:block; margin-bottom:4px; }
  .armadilhas { margin:6px 26px 20px; background:#24492d; border-radius:8px; padding:14px 20px; }
  .armadilhas li { margin:5px 0; }
  details { margin:0 26px 30px; }
  textarea { width:100%; min-height:150px; font-family:"Courier New",monospace;
    font-size:13px; border-radius:8px; border:2px solid #8a7a5a; padding:10px;
    background:#fdf6e3; color:#333; }
  table { border-collapse:collapse; margin:14px 26px; background:#24492d; }
  th, td { padding:7px 12px; border-bottom:1px solid #3a6b47; font-size:14px; text-align:left; }
  .erro { color:#ffb3a0; font-weight:bold; padding:0 26px; }
</style>
</head>
<body>
<header>
  <div>
    <h1>🏟 ARA 940 — Benchmarks de IA</h1>
    <p class="slogan">modelos comparados com testes honestos e abertos — na pista, sem truque</p>
  </div>
  <div class="cronometro"><div class="tempo" id="tempo">00.00</div><div class="rotulo">CRONÔMETRO</div></div>
</header>
<p class="aviso"><b>Simulação rotulada:</b> os competidores são estratégias de regras/heurísticas
locais (exata, heurística, aproximada, memorizador, chute) — <b>não são LLMs</b>.
A bateria é de tarefas de brinquedo (aritmética, lógica, texto, extração), metade pública e
metade reserva (held-out). Latência e custo são simulados por fórmula. Nada sai desta máquina.</p>
<div class="controles">
  <button id="largada">🏁 Largada (rodar a demo)</button>
  <span id="resumo"></span>
</div>
<div class="pista" id="pista"><div class="chegada"></div></div>
<div class="podio" id="podio"></div>
<div class="cartoes" id="cartoes"></div>
<div id="tabela"></div>
<div class="armadilhas"><b>Armadilhas que o árbitro sinaliza</b><ul id="armadilhas"></ul></div>
<details>
  <summary>Montar minha própria bateria (JSON)</summary>
  <p>Estratégias: <code>exata</code>, <code>heuristica</code>, <code>aproximada</code>,
  <code>memorizador</code>, <code>chute</code>. Use <code>relata_apenas</code> para simular cherry-picking.</p>
  <textarea id="entrada"></textarea>
  <p><button id="avaliar">Avaliar minha bateria</button></p>
  <p class="erro" id="erro"></p>
</details>
<script>
const cores = ["#f4c542","#c0c8ce","#cd7f32","#7fb3d5","#b39ddb","#81c784","#ef9a9a","#fff59d"];
const pct = v => (v*100).toFixed(1).replace(".",",") + "%";
let crono = null;
function cronometrar() {
  const el = document.getElementById("tempo");
  const inicio = performance.now();
  clearInterval(crono);
  crono = setInterval(() => {
    const s = (performance.now() - inicio) / 1000;
    el.textContent = s.toFixed(2).padStart(5, "0");
    if (s >= 1.6) { clearInterval(crono); el.textContent = "01.60"; }
  }, 30);
}
function desenhar(r) {
  document.getElementById("resumo").textContent =
    r.titulo + " · " + r.total_itens + " itens · semente " + r.semente;
  const pista = document.getElementById("pista");
  pista.innerHTML = '<div class="chegada"></div>';
  r.modelos.forEach((m, i) => {
    const raia = document.createElement("div");
    raia.className = "raia";
    raia.innerHTML =
      '<div class="numero">' + m.posicao + '</div>' +
      '<div class="quem"><b></b><span></span></div>' +
      '<div class="trilho"><div class="bigode"></div><div class="corredor">' + m.posicao + '</div></div>' +
      '<div class="marca">' + pct(m.acuracia) + '<br>IC95 ' + pct(m.ic95_min) + '–' + pct(m.ic95_max) + '</div>';
    raia.querySelector(".quem b").textContent = m.nome;
    raia.querySelector(".quem span").textContent = m.rotulo;
    const bigode = raia.querySelector(".bigode");
    bigode.style.left = (m.ic95_min*100) + "%";
    bigode.style.width = ((m.ic95_max - m.ic95_min)*100) + "%";
    const corredor = raia.querySelector(".corredor");
    corredor.style.background = cores[i % cores.length];
    corredor.style.left = "0%";
    pista.appendChild(raia);
    requestAnimationFrame(() => requestAnimationFrame(() => {
      corredor.style.left = (m.acuracia*100) + "%";
    }));
  });
  const alturas = {1:96, 2:68, 3:46};
  const ordem = [r.modelos[1], r.modelos[0], r.modelos[2]].filter(Boolean);
  const podio = document.getElementById("podio");
  podio.innerHTML = "";
  ordem.forEach(m => {
    const d = document.createElement("div");
    d.className = "degrau";
    d.innerHTML = '<div class="nome"></div><div class="bloco" style="height:' +
      alturas[m.posicao] + 'px">' + m.posicao + '</div>';
    d.querySelector(".nome").textContent = m.nome + " · " + pct(m.acuracia);
    podio.appendChild(d);
  });
  const cartoes = document.getElementById("cartoes");
  cartoes.innerHTML = "";
  r.modelos.forEach(m => m.alertas.forEach(a => {
    const c = document.createElement("div");
    c.className = "cartao";
    c.innerHTML = "<b>🟨 Cartão do árbitro — </b><span></span>";
    c.querySelector("b").textContent += m.nome;
    c.querySelector("span").textContent = a;
    cartoes.appendChild(c);
  }));
  let html = "<table><tr><th>#</th><th>Competidor</th><th>Acertos</th><th>Público</th>" +
    "<th>Reserva</th><th>Latência (sim.)</th><th>Custo (sim.)</th></tr>";
  r.modelos.forEach(m => {
    html += "<tr><td>" + m.posicao + "</td><td>" + m.nome + "</td><td>" + m.acertos + "/" +
      m.total + "</td><td>" + pct(m.conjunto_publico.acuracia) + "</td><td>" +
      pct(m.conjunto_reserva.acuracia) + "</td><td>" + m.latencia_media_ms_simulada +
      " ms</td><td>" + m.custo_total_simulado + "</td></tr>";
  });
  document.getElementById("tabela").innerHTML = html + "</table>";
  document.getElementById("armadilhas").innerHTML =
    r.armadilhas_explicadas.map(a => "<li>" + a + "</li>").join("");
}
async function largada() {
  cronometrar();
  const r = await (await fetch("/api/demo")).json();
  desenhar(r);
}
document.getElementById("largada").addEventListener("click", largada);
document.getElementById("entrada").value = JSON.stringify({
  titulo: "Minha bateria", semente: 7, itens_por_categoria: 20,
  modelos: [
    {nome:"Regra Exata", estrategia:"exata", latencia_base_ms:12, custo_por_item:0.004},
    {nome:"Memorizador", estrategia:"memorizador", latencia_base_ms:3, custo_por_item:0.001},
    {nome:"Vitrine", estrategia:"heuristica", latencia_base_ms:5, custo_por_item:0.001,
     relata_apenas:["texto","extracao"]}
  ]
}, null, 2);
document.getElementById("avaliar").addEventListener("click", async () => {
  const erro = document.getElementById("erro");
  erro.textContent = "";
  try {
    const resp = await fetch("/api/avaliar", {method:"POST",
      headers:{"Content-Type":"application/json"},
      body: document.getElementById("entrada").value});
    const r = await resp.json();
    if (!resp.ok) { erro.textContent = r.erro || "erro desconhecido"; return; }
    cronometrar(); desenhar(r);
    window.scrollTo({top:0, behavior:"smooth"});
  } catch (e) { erro.textContent = String(e); }
});
largada();
</script>
</body>
</html>
`
