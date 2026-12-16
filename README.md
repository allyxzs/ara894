<p align="center">
  <img src="assets/logo.svg" width="180" alt="Praia vista de cima com espiral de pedras sobre a areia">
</p>

<h1 align="center">ARA 894 — Land Art</h1>

<p align="center"><em>Arte feita com a paisagem, para a paisagem.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Espiral de pedras desenhada na areia, vista aérea">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Interface do ARA 894: praia vista de cima, mar com espuma, espiral de pedras em escala e folha sobre toalha listrada">
</p>

O **Land Art** desenha obras em escala na paisagem **100% na sua máquina**:
gera o desenho em vista aérea SVG (espiral de Arquimedes ou círculos, com
barra de escala), calcula comprimento do traço, unidades e massa movida,
tempo de montagem, registro aéreo (altitude para lente de 60°, mosaico
acima de 120 m) e impacto mínimo — material trazido de fora zera itens da
checagem. Tudo em Go só com a biblioteca padrão, sem dependências, sem
nuvem, sem conta, sem telemetria.

É o agente **894** da família ARA, na leva **8xx Criação & Mídia**, rodando
local em `127.0.0.1:8940`.

## A demonstração

`./bin/ara894 demo` roda a obra de exemplo, determinística e offline:
espiral de raio 18 m, 228 m de traço, 507 pedras, 913 kg movidos, foto
aérea a cerca de 31 m e nota de impacto mínimo 93/100.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico gerado pelo próprio código do ARA 894">
</p>

## Como rodar

```sh
./bin/ara894 demo       # demonstração determinística offline
./bin/ara894 --version
make test               # testes
make check              # testes + demo + gráfico com diff + exemplo
make serve              # interface web em http://127.0.0.1:8940
```

O comando principal aceita um JSON de paisagem (veja
`exemplo/paisagem.json`) e devolve desenho, medidas, registro e impacto.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara894","porta":8940}`
- `GET /api/demo` → resultado da demonstração
- `POST /api/...` → planejamento da obra enviada em JSON

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, nenhum dado sai da
sua máquina e não há dependências externas. Land art de verdade pede
respeito ao lugar: use o que a paisagem já oferece e deixe como encontrou.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
