package main

import (
	"fmt"
	"strings"
)

// Página do ARA 894: a praia vista de cima — mar na borda, areia com a
// espiral de pedras e a folha de planejamento como toalha listrada.
func Pagina() string {
	var opcoes strings.Builder
	for _, m := range Materiais {
		sel := ""
		if m.Nome == "pedra da praia" {
			sel = " selected"
		}
		fmt.Fprintf(&opcoes, `<option value="%s"%s>%s — %s</option>`, m.Nome, sel, m.Nome, m.Nota)
	}
	var itens strings.Builder
	for _, item := range ChecklistImpacto {
		chk := ""
		if item.Chave != "registro_sem_perturbacao" {
			chk = " checked"
		}
		fmt.Fprintf(&itens,
			`<label class="item"><input type="checkbox" name="perm" value="%s"%s> %s</label>`,
			item.Chave, chk, item.Rotulo)
	}
	desenho, _ := DesenhoSVG(Demo())
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 894 · Land Art</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Verdana,Geneva,sans-serif;background:#e8d9b0;color:#33302a}
.mar{background:linear-gradient(#35919b,#2e7f86);color:#f4f1e8;padding:30px 4vw 54px;position:relative}
.mar:after{content:"";position:absolute;left:0;right:0;bottom:-2px;height:26px;background:
 radial-gradient(circle at 30px -6px,transparent 22px,#e8d9b0 23px);background-size:64px 26px}
.mar h1{margin:0;font-family:Georgia,serif;font-size:clamp(40px,7.5vw,84px);letter-spacing:1px}
.mar h1 b{color:#f2c14e}
.slogan{font-family:'Courier New',monospace;font-weight:bold;margin:10px 0 0}
.areia{padding:8px 4vw 44px;background:
 radial-gradient(#00000010 1.2px,transparent 1.3px);background-size:26px 26px}
.desenho{max-width:1060px;margin:6px auto 22px}
.desenho svg{width:100%%;height:auto;border:3px solid #4c463c;box-shadow:6px 6px 0 #0003}
.toalha{max-width:1060px;margin:auto;padding:24px 28px;box-shadow:6px 6px 0 #0003;transform:rotate(-.4deg);
 background:repeating-linear-gradient(90deg,#f7f3e7 0 46px,#f3e3c2 46px 58px,#f7f3e7 58px 104px);
 border-top:14px solid #d94f30;border-bottom:14px solid #2e7f86}
.toalha h2{font-family:'Courier New',monospace;margin:2px 0 14px}
.grade{display:grid;grid-template-columns:repeat(auto-fit,minmax(250px,1fr));gap:18px}
label.campo{display:block;font-size:13px;font-weight:bold;margin-bottom:12px}
input,select{width:100%%;padding:9px;margin-top:5px;border:2px solid #4c463c;background:#fff;font:inherit}
.item{display:block;font-size:13px;margin:7px 0;cursor:pointer}
button{background:#2e7f86;color:#fff;border:3px solid #33302a;box-shadow:4px 4px 0 #33302a;
 font:inherit;font-weight:bold;padding:12px 22px;cursor:pointer;margin-top:14px}
button:active{transform:translate(3px,3px);box-shadow:1px 1px 0 #33302a}
#saida{white-space:pre-wrap;font-family:'Courier New',monospace;background:#33302a;color:#ffe9a8;
 padding:16px;margin-top:18px;display:none}
.rodape{text-align:center;font-family:'Courier New',monospace;padding:14px;font-size:13px;color:#6b6455}
</style></head><body>
<header class="mar"><h1>LAND <b>ART</b></h1>
<p class="slogan">ARA 894 · arte com e para a paisagem — impacto mínimo, registro aéreo</p></header>
<main class="areia">
<div class="desenho" id="desenho">%s</div>
<section class="toalha"><h2>folha de campo (sobre a toalha)</h2>
<div class="grade">
<div>
<label class="campo">Título <input type="text" id="titulo" value="Espiral da maré baixa"></label>
<label class="campo">Forma <select id="forma">
<option value="espiral" selected>espiral de Arquimedes</option>
<option value="circulos">círculos concêntricos</option></select></label>
<label class="campo">Raio (m) <input type="number" id="raio" value="18" step="0.5" min="1"></label>
<label class="campo">Voltas / anéis <input type="number" id="voltas" value="4" step="0.5" min="1" max="20"></label>
</div>
<div>
<label class="campo">Material natural <select id="material">%s</select></label>
<label class="campo">Espaçamento entre unidades (m)
<input type="number" id="espacamento" value="0.45" step="0.05" min="0.05"></label>
<label class="campo">Local <input type="text" id="local" value="faixa de areia firme, fora da restinga"></label>
</div>
<div><strong style="font-size:13px">Impacto mínimo e permissões</strong>
<div style="margin-top:6px">%s</div></div>
</div>
<button id="planejar">Desenhar na paisagem</button>
<div id="saida"></div>
</section></main>
<footer class="rodape">local e privado · 127.0.0.1:8940 · nenhum dado sai desta máquina</footer>
<script>
const $=id=>document.getElementById(id);
async function planejar(){
 const perm={};document.querySelectorAll('input[name=perm]').forEach(e=>perm[e.value]=e.checked);
 const r=await fetch('/api/plano',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({titulo:$('titulo').value,forma:$('forma').value,
   raio_m:+$('raio').value,voltas:+$('voltas').value,material:$('material').value,
   espacamento_m:+$('espacamento').value,local:$('local').value,permissoes:perm})});
 const p=await r.json(),s=$('saida');s.style.display='block';
 if(!r.ok){s.textContent='erro: '+(p.erro||r.status);return}
 s.textContent=p.texto;$('desenho').innerHTML=p.desenho_svg;
 window.scrollTo({top:0,behavior:'smooth'});
}
$('planejar').addEventListener('click',planejar);planejar();
</script></body></html>`, desenho, opcoes.String(), itens.String())
}
