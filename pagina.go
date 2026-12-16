package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func pagina() string {
	dados, _ := json.Marshal(catalogo())
	var pilulas strings.Builder
	pilulas.WriteString(`<button class="pill ativa" data-cat="">Todas</button>`)
	for _, c := range categorias() {
		fmt.Fprintf(&pilulas, `<button class="pill" data-cat="%s">%s</button>`, c, c)
	}
	return fmt.Sprintf(`<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 299 · Central Suprema de Comunicação</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 480px at 90%% -10%%,rgba(168,85,247,.35),transparent),radial-gradient(800px 420px at 0%% 0%%,rgba(163,230,53,.18),transparent),#050505;color:#f4f4f5}
main{max-width:1180px;margin:auto;padding:36px 22px}h1{font-size:clamp(34px,6vw,64px);margin:8px 0;line-height:1.02}
h1 .lima{color:#a3e635}h1 .azul{color:#38bdf8}h1 .roxo{color:#c084fc}
.sub{color:#a1a1aa;max-width:760px}.nums,.grid{display:grid;gap:14px}.nums{grid-template-columns:repeat(auto-fit,minmax(170px,1fr));margin:24px 0}
.grid{grid-template-columns:repeat(auto-fit,minmax(250px,1fr))}
.num,.card{background:rgba(255,255,255,.05);border:1px solid rgba(255,255,255,.12);border-radius:24px;padding:18px;backdrop-filter:blur(12px)}
.num b{display:block;font-size:48px}.card h3{margin:8px 0 6px}.card p{color:#a1a1aa;font-size:14px}
.meta{display:flex;gap:8px;flex-wrap:wrap}.tag{padding:3px 10px;border-radius:999px;font-size:12px;border:1px solid rgba(255,255,255,.18);color:#d4d4d8}
.tag.lima{color:#a3e635;border-color:rgba(163,230,53,.5)}.tag.azul{color:#38bdf8;border-color:rgba(56,189,248,.5)}.tag.roxo{color:#c084fc;border-color:rgba(192,132,252,.5)}
.pills{display:flex;gap:8px;flex-wrap:wrap;margin:16px 0}.pill{background:rgba(255,255,255,.06);color:#e4e4e7;border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:8px 14px;cursor:pointer}
.pill.ativa{background:#a3e635;color:#050505;font-weight:800;border-color:#a3e635}
input{width:100%%;padding:16px 20px;border-radius:999px;background:rgba(255,255,255,.06);border:1px solid rgba(163,230,53,.45);color:#fff;font-size:17px}
.nota{border:1px dashed rgba(56,189,248,.55);border-radius:18px;padding:14px 18px;color:#bae6fd;background:rgba(56,189,248,.07)}
</style></head><body><main>
<span class="tag lima">ARA 299 · local e privado · 127.0.0.1:2990</span>
<h1>Central Suprema de <span class="lima">Comunicação</span>, <span class="azul">comunidades</span> e <span class="roxo">vínculos</span></h1>
<p class="sub">Catálogo e hub da família ARA 2xx: busque por nome, função, número, linguagem ou porta e filtre por categoria. Cada agente roda local na sua porta 2NN0.</p>
<section class="nums"><div class="num"><b style="color:#a3e635">97</b>agentes novos</div><div class="num"><b style="color:#38bdf8">10</b>categorias</div><div class="num"><b style="color:#c084fc">4</b>linguagens em rotação</div><div class="num"><b id="visiveis">97</b>visíveis agora</div></section>
<p class="nota">%s</p>
<input id="busca" type="search" placeholder="Buscar: comunidade, cartas, 296, Rust, 2990…" aria-label="Buscar no catálogo">
<div class="pills" id="pills">%s</div>
<section class="grid" id="grade"></section>
<script>
const AGENTES=%s;let categoria="";
const cores=["lima","azul","roxo"];
function norm(s){return s.toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g,"")}
function render(){
  const termo=norm(document.getElementById("busca").value.trim());
  const lista=AGENTES.filter(a=>(!categoria||a.categoria===categoria)&&(!termo||norm("ara"+a.numero+" "+a.numero+" "+a.nome+" "+a.funcao+" "+a.categoria+" "+a.linguagem+" "+a.porta).includes(termo)));
  document.getElementById("visiveis").textContent=lista.length;
  document.getElementById("grade").innerHTML=lista.map((a,i)=>'<article class="card"><div class="meta"><span class="tag '+cores[a.numero%%3]+'">ara'+a.numero+'</span><span class="tag">'+a.linguagem+'</span><span class="tag">porta '+a.porta+'</span></div><h3>'+a.nome+'</h3><p>'+a.funcao+'</p><p class="tag">'+a.categoria+' · '+a.faixa+'</p></article>').join("")||'<p>Nenhum agente encontrado.</p>';
}
document.getElementById("busca").addEventListener("input",render);
document.getElementById("pills").addEventListener("click",e=>{if(e.target.dataset.cat===undefined)return;categoria=e.target.dataset.cat;document.querySelectorAll(".pill").forEach(p=>p.classList.toggle("ativa",p===e.target));render()});
render();
</script></main></body></html>`, NotaHonesta, pilulas.String(), string(dados))
}
