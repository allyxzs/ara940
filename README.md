# ARA 940 — Benchmarks de IA

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 940: pista de atletismo com três corredores e cronômetro">

**Modelos comparados com testes honestos e abertos — na pista, sem truque.**

O ARA 940 é um laboratório local para aprender a ler benchmark de IA sem
cair nas armadilhas clássicas. Ele roda uma bateria de tarefas de brinquedo
(aritmética, lógica, texto e extração), metade em conjunto **público** e
metade em conjunto **reserva** (held-out), e coloca os competidores numa
pista de atletismo: raias de terra batida, cronômetro do árbitro, bigode do
intervalo de confiança, pódio e cartões amarelos para quem trapaceia no
relatório.

> **Simulação rotulada, sem fingimento:** os competidores **não são LLMs**.
> São estratégias de regras/heurísticas executadas localmente — `exata`
> (regra completa), `heuristica` (atalhos que erram nos casos difíceis),
> `aproximada` (arredonda e lê só parte do enunciado), `memorizador`
> (perfeito no público, fraco na reserva) e `chute` (resposta mais comum).
> Latência e custo são **simulados por fórmula declarada**, não medidos.
> Nada sai da sua máquina: sem rede externa, sem CDN, sem telemetria, só a
> biblioteca padrão do Go.

## O que ele sinaliza (os cartões do árbitro)

- **Contaminação suspeita** — acurácia no conjunto público muito acima da
  reserva (≥ 25 pontos): sinal clássico de gabarito decorado / vazamento
  para o treino.
- **Cherry-picking** — competidor que só relata as categorias favoráveis
  (`relata_apenas`): mostramos o número da vitrine **e** o da bateria
  inteira; o ranking usa sempre a bateria inteira.
- **Amostra pequena / intervalo largo** — toda acurácia vem com **IC95 de
  Wilson**; com poucos itens, "vitória" de 2–3 itens é ruído.
- **Empate técnico** — quando o IC95 de um competidor se sobrepõe ao do
  líder, o ranking fino entre eles não se sustenta.
- **Latência/custo simulados** — a fórmula é declarada (base + tamanho do
  enunciado + jitter determinístico); em benchmark real, exija como foram
  medidos.

## Demo conferida

`./bin/ara940 demo` — 6 estratégias, 80 itens, semente 940, sempre o mesmo
resultado:

```text
ARA 940 — Benchmarks de IA (pista de atletismo)
SIMULAÇÃO ROTULADA: estratégias de regras/heurísticas locais, não são LLMs; latência e custo são simulados por fórmula; nada sai desta máquina.

Grande Prêmio da Bateria Honesta (demo) · semente 940 · 80 itens (aritmetica, logica, texto, extracao) · metade pública, metade reserva

1. Regra Exata              [exata] 80/80  100.0%  IC95 [95.4, 100.0]  14.25ms  custo 0.3200  público 100.0% reserva 100.0%
2. Heurística Enxuta        [heuristica] 61/80  76.2%  IC95 [65.9, 84.2]  6.63ms  custo 0.0800  público 77.5% reserva 75.0%
3. Vitrine Seletiva         [heuristica] 61/80  76.2%  IC95 [65.9, 84.2]  7.68ms  custo 0.0800  público 77.5% reserva 75.0%
   ALERTA Vitrine Seletiva: CHERRY-PICKING: relata só texto+extracao (100.0%), mas na bateria inteira faz 76.2% — o ranking usa a bateria inteira
4. Memorizador do Gabarito  [memorizador] 48/80  60.0%  IC95 [49.0, 70.0]  4.42ms  custo 0.0800  público 100.0% reserva 20.0%
   ALERTA Memorizador do Gabarito: CONTAMINAÇÃO SUSPEITA: 100.0% no conjunto público contra 20.0% na reserva (held-out) — sinal clássico de gabarito decorado
5. Chute Frequente          [chute] 14/80  17.5%  IC95 [10.7, 27.3]  2.20ms  custo 0.0160  público 15.0% reserva 20.0%
6. Aproximadora Veloz       [aproximada] 7/80  8.8%  IC95 [4.3, 17.0]  3.31ms  custo 0.0400  público 7.5% reserva 10.0%

pódio: Regra Exata · Heurística Enxuta · Vitrine Seletiva
```

Repare: a Vitrine "anuncia" 100% (só texto+extração) e o Memorizador
gabarita o público — os dois cartões amarelos aparecem, e o pódio é
decidido pela bateria inteira.

![print da pista](assets/print.png)

![gráfico da pista](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (o lançador compila na primeira chamada):

```sh
./bin/ara940 demo                       # bateria fictícia determinística
./bin/ara940 avaliar exemplo/bateria.json
./bin/ara940 grafico assets/grafico.svg # pista SVG gerada pelo próprio código
./bin/ara940 serve                      # pista web em http://127.0.0.1:9400
./bin/ara940 --version
```

Na pista web: botão **Largada** anima os corredores até a acurácia de cada
um (com o cronômetro rodando), o bigode branco é o IC95, o pódio mostra os
três primeiros, os cartões amarelos trazem os alertas — e dá para montar a
sua própria bateria em JSON na própria página.

### Formato da bateria (`avaliar`)

```json
{
  "titulo": "Minha bateria",
  "semente": 940,
  "itens_por_categoria": 20,
  "modelos": [
    {"nome": "Regra Exata", "estrategia": "exata",
     "latencia_base_ms": 12, "custo_por_item": 0.004},
    {"nome": "Vitrine", "estrategia": "heuristica",
     "latencia_base_ms": 6, "custo_por_item": 0.001,
     "relata_apenas": ["texto", "extracao"]}
  ]
}
```

- `semente`: mesma semente, mesma bateria (gerador próprio, determinístico).
- `itens_por_categoria`: 4–200 (padrão 20); categorias `aritmetica`,
  `logica`, `texto`, `extracao`, metade pública e metade reserva com os
  mesmos subtipos dos dois lados (sem confundir dificuldade com
  contaminação).
- `estrategia`: `exata`, `heuristica`, `aproximada`, `memorizador`, `chute`.
- `relata_apenas` (opcional): simula cherry-picking.

## API local

Servidor só em `127.0.0.1:9400`:

| Rota | Método | O que devolve |
|---|---|---|
| `/` | GET | pista de atletismo (HTML) |
| `/api/health` | GET | `{"ok":true,"agente":"ara940","porta":9400,...}` |
| `/api/demo` | GET | resultado completo da demo em JSON |
| `/api/avaliar` | POST | resultado da bateria enviada (mesmo JSON do `avaliar`) |

Cada modelo no JSON traz acertos, acurácia, `ic95_min`/`ic95_max`,
latência/custo simulados, placar público × reserva, placar por categoria,
`acuracia_relatada`, `empate_tecnico_com_lider` e `alertas`.

## Testes

```sh
make test    # go vet + go test
make check   # testes + gráfico com diff + demo + exemplo
make assets  # regenera print.png e demo.gif a partir da demo real (PIL)
```

14 testes cobrem: estrutura da demo, gabarito da exata, contaminação do
memorizador (e ausência de acusação falsa nos demais), cherry-picking com
ranking honesto, valores conhecidos do intervalo de Wilson, determinismo
da bateria e do gráfico, empate técnico, amostra pequena, validação de
entrada e o servidor (health/demo/POST/erros/página).

## Privacidade

Local e privado por desenho: servidor apenas em `127.0.0.1`, zero
dependências, nenhuma chamada de rede, nenhum dado coletado. As tarefas são
geradas na hora a partir da semente; os "modelos" são regras rotuladas —
este agente ensina a auditar benchmark, não mede IA de verdade.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
