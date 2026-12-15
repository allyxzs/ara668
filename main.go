package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"

func imprimir(rel Relatorio) {
	fmt.Printf("Coletor de Avaliações — %d avaliações reunidas\n", rel.Total)
	fmt.Printf("Estrelas da fachada: %s  média ponderada %.2f (simples %.2f)\n",
		EstrelasTexto(rel.MediaPonderada), rel.MediaPonderada, rel.MediaSimples)
	fmt.Printf("Respondidas: %d/%d (%.0f%%)\n\n", rel.Respondidas, rel.Total, rel.PercentRespond)
	fmt.Println("Por fonte:")
	for _, f := range rel.PorFonte {
		fmt.Printf("  %-12s %2d avaliações · média %.2f · peso %.1f\n", f.Fonte, f.Total, f.Media, f.Peso)
	}
	fmt.Println("\nTemas mais citados:")
	for _, t := range rel.Temas {
		fmt.Printf("  %-12s %d menções · média %.2f\n", t.Tema, t.Mencoes, t.Media)
	}
	fmt.Printf("\nAlertas de nota baixa: %d\n", len(rel.Alertas))
	for _, a := range rel.Alertas {
		fmt.Printf("  ⚠ %s (%s) nota %.0f — %s\n", a.Autor, a.Fonte, a.Nota, a.Motivo)
	}
	fmt.Printf("\nFila de resposta (%d, pior nota primeiro):\n", len(rel.FilaResposta))
	for _, it := range rel.FilaResposta {
		fmt.Printf("  [%.0f★] %s (%s, %s) tema=%s\n      sugestão: %s\n",
			it.Nota, it.Autor, it.Fonte, it.Data, it.Tema, it.Sugestao)
	}
}

func lerEntrada(caminho string) (Entrada, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Entrada{}, err
	}
	var e Entrada
	if err := json.Unmarshal(dados, &e); err != nil {
		// aceita também uma lista pura de avaliações
		var lista []Avaliacao
		if err2 := json.Unmarshal(dados, &lista); err2 != nil {
			return Entrada{}, fmt.Errorf("JSON inválido: %w", err)
		}
		e.Avaliacoes = lista
	}
	return e, nil
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "versao", "-v":
		fmt.Println("ara668", versao)
	case "demo":
		rel, err := Analisar(EntradaDemo())
		if err != nil {
			falhar(err)
		}
		imprimir(rel)
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara668 analisar <avaliacoes.json>"))
		}
		e, err := lerEntrada(args[1])
		if err != nil {
			falhar(err)
		}
		rel, err := Analisar(e)
		if err != nil {
			falhar(err)
		}
		imprimir(rel)
	case "grafico":
		rel, err := Analisar(EntradaDemo())
		if err != nil {
			falhar(err)
		}
		svg := GraficoSVG(rel)
		if len(args) >= 2 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := Servir(); err != nil {
			falhar(err)
		}
	case "help", "--help", "-h":
		fmt.Println("ARA 668 · Coletor de Avaliações")
		fmt.Println("uso: ara668 [demo|analisar <json>|grafico [saida.svg]|serve|--version]")
		fmt.Println("serve: placa do restaurante em http://127.0.0.1:6680 (só local)")
	default:
		falhar(fmt.Errorf("comando desconhecido: %s (tente help)", cmd))
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
