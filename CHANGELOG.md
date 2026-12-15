# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 668 — Coletor de Avaliações (Go, só biblioteca padrão),
  família 6xx de Automação & Integrações.
- Avaliações locais importadas de várias fontes em JSON: média simples e
  ponderada por fonte (pesos do usuário), estrelas da fachada, distribuição
  1–5 e resumo por fonte.
- Temas recorrentes por léxico em português (atendimento, comida, preço,
  espera, limpeza, ambiente) com menções e média por tema.
- Fila de resposta das não respondidas, pior nota primeiro, com rascunho de
  resposta no tom da nota; alertas destacados para nota ≤ 2.
- Nenhuma fonte é consultada pela rede e nenhuma credencial é pedida: quem
  traz os dados é o usuário. Sugestões são rascunhos, nada é respondido
  automaticamente.
- UI-fachada de restaurante em `127.0.0.1:6680`: tijolos, toldo listrado,
  placa verde com estrelas douradas, cardápio por fonte, quadro de giz da
  fila, campainha de alertas e balcão de importação.
- CLI `demo`, `analisar`, `grafico`, `serve`, `--version` e `help`; gráfico
  SVG da fachada gerado pelo próprio código, determinístico byte a byte.
