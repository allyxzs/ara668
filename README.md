<p align="center"><img src="assets/demo.gif" alt="Placa do restaurante acendendo as estrelas douradas conforme a média ponderada" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 668" width="120"></p>

# ARA 668 · Coletor de Avaliações

> **Avaliações reunidas e respondidas num só lugar.**

Parte da família **ARA 6xx — Automação & Integrações**. O Coletor junta, num
arquivo só e **100% na sua máquina**, as avaliações que você exporta de cada
fonte (Google, TripAdvisor, iFood, balcão, o que for) e devolve a placa da
fachada acesa: média ponderada por fonte, temas mais citados, fila de
resposta ordenada da pior nota para a melhor — com rascunho de resposta para
cada uma — e campainha de alertas para nota baixa.

**Privacidade primeiro:** o agente **não consulta nenhuma fonte pela rede**,
não pede credencial e não manda nada para nuvem. Quem traz os dados é você,
num JSON exportado ou colado. As sugestões são rascunhos para você revisar —
nada é respondido automaticamente em lugar nenhum.

## O que ele faz

- **Média ponderada por fonte** — dê peso maior à fonte que importa mais
  (ex.: Google ×2, balcão ×0,5); as estrelas da placa seguem essa média.
- **Temas recorrentes** por léxico em português: atendimento, comida,
  preço, espera, limpeza e ambiente — com menções e média de cada tema,
  para saber *do que* estão reclamando ou elogiando.
- **Fila de resposta** — só as não respondidas, pior nota primeiro (empate
  pela mais antiga), cada uma com sugestão de texto no tom certo: pedido de
  desculpas para nota baixa, agradecimento para nota alta.
- **Alertas de nota baixa** (≤ 2) destacados para responder primeiro.
- **Distribuição 1–5**, resumo por fonte e percentual de respondidas.
- Validação honesta: nota fora de 1–5, fonte vazia, id duplicado ou peso
  não positivo viram erro claro, sem chute.

## Demo conferida (offline, determinística)

```console
$ ./bin/ara668 demo
Coletor de Avaliações — 9 avaliações reunidas
Estrelas da fachada: ★★★⯪☆  média ponderada 3.71 (simples 3.78)
Respondidas: 3/9 (33%)

Por fonte:
  Google        3 avaliações · média 3.67 · peso 2.0
  TripAdvisor   2 avaliações · média 4.00 · peso 1.5
  balcão        2 avaliações · média 4.50 · peso 0.5
  iFood         2 avaliações · média 3.00 · peso 1.0

Temas mais citados:
  comida       7 menções · média 3.57
  atendimento  4 menções · média 4.50
  ...

Alertas de nota baixa: 2
  ⚠ Diego (iFood) nota 1 — nota baixa (≤ 2) — responder primeiro
  ⚠ Roberto (Google) nota 2 — nota baixa (≤ 2) — responder primeiro

Fila de resposta (6, pior nota primeiro):
  [1★] Diego (iFood, 2026-12-13) tema=comida
      sugestão: Olá, Diego. Sentimos muito pela experiência sobre comida. ...
```

<p align="center"><img src="assets/print.png" alt="Fachada do restaurante: toldo listrado, placa verde com estrelas douradas, quadro de giz da fila e cardápio por fonte" width="760"></p>

<p align="center"><img src="assets/grafico.svg" alt="Gráfico da fachada gerado pelo próprio código: estrelas da média ponderada e barras por fonte" width="640"></p>

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```console
./bin/ara668 demo                                  # restaurante fictício, offline
./bin/ara668 analisar exemplo/avaliacoes-exemplo.json
./bin/ara668 grafico assets/grafico.svg            # SVG determinístico
./bin/ara668 serve                                 # placa em http://127.0.0.1:6680
./bin/ara668 --version
make check                                         # vet + testes + diff do gráfico
```

### Formato de entrada

```json
{"pesos": {"Google": 2, "iFood": 1},
 "avaliacoes": [
   {"id": "g1", "fonte": "Google", "autor": "Marina", "nota": 5,
    "data": "2026-12-10", "texto": "Comida deliciosa!", "respondida": true}]}
```

Também aceita uma lista pura de avaliações (sem pesos; peso 1 para todas).

## API local (só `127.0.0.1:6680`)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara668","porta":6680}` |
| `GET /api/demo` | relatório da demo em JSON |
| `POST /api/analisar` | relatório do JSON enviado (mesmo formato da CLI) |
| `GET /` | a fachada: placa com estrelas, cardápio por fonte, quadro de giz da fila, campainha de alertas e balcão de importação |

## Testes

```console
make test    # go vet + go test ./... (núcleo, temas, fila, alertas, servidor)
make check   # + gráfico byte a byte, demo e exemplo
```

## Privacidade

Servidor apenas em `127.0.0.1`, sem rede externa, sem CDN, sem telemetria.
Os dados das suas avaliações nunca saem da máquina; nenhum login de
plataforma é pedido ou usado.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
