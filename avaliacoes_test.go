package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, err := Analisar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Analisar(EntradaDemo())
	if a.MediaPonderada != b.MediaPonderada || a.Total != 9 {
		t.Fatalf("demo instável: %+v", a)
	}
	if GraficoSVG(a) != GraficoSVG(b) {
		t.Fatal("grafico não determinístico")
	}
}

func TestMediaPonderada(t *testing.T) {
	rel, err := Analisar(Entrada{
		Pesos: map[string]float64{"A": 3, "B": 1},
		Avaliacoes: []Avaliacao{
			{ID: "1", Fonte: "A", Nota: 5, Texto: "ótimo"},
			{ID: "2", Fonte: "B", Nota: 1, Texto: "ruim"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rel.MediaSimples != 3 || rel.MediaPonderada != 4 {
		t.Fatalf("médias erradas: %+v", rel)
	}
	if rel.Estrelas != 4 {
		t.Fatalf("estrelas: %v", rel.Estrelas)
	}
}

func TestFilaEAlertas(t *testing.T) {
	rel, _ := Analisar(EntradaDemo())
	if len(rel.Alertas) != 2 {
		t.Fatalf("alertas=%d, quer 2", len(rel.Alertas))
	}
	if rel.Alertas[0].Nota != 1 {
		t.Fatalf("pior alerta primeiro: %+v", rel.Alertas[0])
	}
	if len(rel.FilaResposta) != 6 {
		t.Fatalf("fila=%d, quer 6", len(rel.FilaResposta))
	}
	if rel.FilaResposta[0].Nota != 1 || rel.FilaResposta[0].Sugestao == "" {
		t.Fatalf("fila deve começar pela pior nota com sugestão: %+v", rel.FilaResposta[0])
	}
	if !strings.Contains(rel.FilaResposta[0].Sugestao, "Sentimos muito") {
		t.Fatalf("sugestão de nota baixa: %s", rel.FilaResposta[0].Sugestao)
	}
}

func TestTemas(t *testing.T) {
	rel, _ := Analisar(EntradaDemo())
	achou := map[string]bool{}
	for _, tema := range rel.Temas {
		achou[tema.Tema] = true
	}
	for _, quer := range []string{"atendimento", "comida", "espera", "limpeza", "ambiente", "preço"} {
		if !achou[quer] {
			t.Fatalf("tema %q não detectado em %+v", quer, rel.Temas)
		}
	}
}

func TestValidacao(t *testing.T) {
	casos := []Entrada{
		{},
		{Avaliacoes: []Avaliacao{{Fonte: "A", Nota: 6}}},
		{Avaliacoes: []Avaliacao{{Fonte: "", Nota: 3}}},
		{Avaliacoes: []Avaliacao{{ID: "x", Fonte: "A", Nota: 3}, {ID: "x", Fonte: "A", Nota: 4}}},
		{Pesos: map[string]float64{"A": 0}, Avaliacoes: []Avaliacao{{Fonte: "A", Nota: 3}}},
	}
	for i, c := range casos {
		if _, err := Analisar(c); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestEstrelasTexto(t *testing.T) {
	if got := EstrelasTexto(5); got != "★★★★★" {
		t.Fatal(got)
	}
	if got := EstrelasTexto(1); got != "★☆☆☆☆" {
		t.Fatal(got)
	}
	if !strings.Contains(EstrelasTexto(3.5), "⯪") {
		t.Fatal(EstrelasTexto(3.5))
	}
}

func TestDistribuicao(t *testing.T) {
	rel, _ := Analisar(EntradaDemo())
	soma := 0
	for _, n := range rel.Distribuicao {
		soma += n
	}
	if soma != rel.Total || rel.Distribuicao[5] != 4 {
		t.Fatalf("distribuição: %+v", rel.Distribuicao)
	}
}
