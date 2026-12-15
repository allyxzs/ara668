// ARA 668 · Coletor de Avaliações — núcleo local e determinístico.
//
// Reúne avaliações importadas de várias fontes (arquivo JSON do usuário),
// calcula média ponderada por fonte, temas recorrentes, fila de resposta
// com sugestões e alertas de nota baixa. Nada sai da máquina: nenhuma
// fonte é consultada pela rede; quem traz os dados é o usuário.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

type Avaliacao struct {
	ID         string  `json:"id"`
	Fonte      string  `json:"fonte"`
	Autor      string  `json:"autor"`
	Nota       float64 `json:"nota"`
	Data       string  `json:"data"`
	Texto      string  `json:"texto"`
	Respondida bool    `json:"respondida"`
}

type Entrada struct {
	Avaliacoes []Avaliacao        `json:"avaliacoes"`
	Pesos      map[string]float64 `json:"pesos,omitempty"`
}

type ResumoFonte struct {
	Fonte string  `json:"fonte"`
	Total int     `json:"total"`
	Media float64 `json:"media"`
	Peso  float64 `json:"peso"`
}

type Tema struct {
	Tema     string   `json:"tema"`
	Mencoes  int      `json:"mencoes"`
	Media    float64  `json:"media"`
	Exemplos []string `json:"exemplos,omitempty"`
}

type ItemFila struct {
	ID       string  `json:"id"`
	Fonte    string  `json:"fonte"`
	Autor    string  `json:"autor"`
	Nota     float64 `json:"nota"`
	Data     string  `json:"data"`
	Tema     string  `json:"tema"`
	Sugestao string  `json:"sugestao"`
}

type Alerta struct {
	ID     string  `json:"id"`
	Fonte  string  `json:"fonte"`
	Autor  string  `json:"autor"`
	Nota   float64 `json:"nota"`
	Motivo string  `json:"motivo"`
}

type Relatorio struct {
	Total          int           `json:"total"`
	MediaSimples   float64       `json:"media_simples"`
	MediaPonderada float64       `json:"media_ponderada"`
	Estrelas       float64       `json:"estrelas"`
	Distribuicao   map[int]int   `json:"distribuicao"`
	PorFonte       []ResumoFonte `json:"por_fonte"`
	Temas          []Tema        `json:"temas"`
	FilaResposta   []ItemFila    `json:"fila_resposta"`
	Alertas        []Alerta      `json:"alertas"`
	Respondidas    int           `json:"respondidas"`
	PercentRespond float64       `json:"percentual_respondidas"`
}

// Léxico de temas: palavras-chave (sem acento) por assunto da casa.
var lexicoTemas = []struct {
	Tema     string
	Palavras []string
}{
	{"atendimento", []string{"atendimento", "garcom", "atendente", "equipe", "recepcao", "simpatia", "grosseiro"}},
	{"comida", []string{"comida", "prato", "sabor", "tempero", "pizza", "massa", "sobremesa", "delicioso", "frio", "cru"}},
	{"preço", []string{"preco", "caro", "barato", "conta", "valor", "custo"}},
	{"espera", []string{"espera", "demora", "demorou", "fila", "atraso", "rapido", "lento"}},
	{"limpeza", []string{"limpeza", "limpo", "sujo", "banheiro", "higiene"}},
	{"ambiente", []string{"ambiente", "musica", "barulho", "aconchegante", "decoracao", "confortavel"}},
}

func semAcento(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ':
			r = 'o'
		case 'ú', 'ù', 'û':
			r = 'u'
		case 'ç':
			r = 'c'
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return b.String()
}

func temasDoTexto(texto string) []string {
	t := " " + semAcento(texto) + " "
	var achados []string
	for _, lt := range lexicoTemas {
		for _, p := range lt.Palavras {
			if strings.Contains(t, p) {
				achados = append(achados, lt.Tema)
				break
			}
		}
	}
	return achados
}

func arredonda(x float64) float64 { return math.Round(x*100) / 100 }

// Sugestao monta um rascunho de resposta (o usuário revisa antes de usar).
func Sugestao(a Avaliacao, tema string) string {
	nome := a.Autor
	if nome == "" {
		nome = "cliente"
	}
	assunto := ""
	if tema != "" {
		assunto = " sobre " + tema
	}
	switch {
	case a.Nota <= 2:
		return fmt.Sprintf("Olá, %s. Sentimos muito pela experiência%s. Queremos entender o que aconteceu e corrigir — pode nos contar mais detalhes? Obrigado pelo retorno.", nome, assunto)
	case a.Nota < 4:
		return fmt.Sprintf("Olá, %s. Obrigado pela avaliação%s. Anotamos seu ponto e já estamos trabalhando para melhorar. Esperamos recebê-lo melhor na próxima visita.", nome, assunto)
	default:
		return fmt.Sprintf("Olá, %s. Que alegria ler isso%s! Obrigado pela visita e pela avaliação — a equipe agradece e espera vê-lo em breve.", nome, assunto)
	}
}

func Analisar(e Entrada) (Relatorio, error) {
	if len(e.Avaliacoes) == 0 {
		return Relatorio{}, fmt.Errorf("nenhuma avaliação na entrada")
	}
	vistos := map[string]bool{}
	var soma, somaPond, somaPesos float64
	dist := map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	type acc struct {
		n    int
		soma float64
	}
	fontes := map[string]*acc{}
	temasAcc := map[string]*acc{}
	temasEx := map[string][]string{}
	rel := Relatorio{Distribuicao: dist}

	for i, a := range e.Avaliacoes {
		if a.Nota < 1 || a.Nota > 5 {
			return Relatorio{}, fmt.Errorf("avaliação %d (%s): nota %.2f fora de 1..5", i+1, a.ID, a.Nota)
		}
		if a.Fonte == "" {
			return Relatorio{}, fmt.Errorf("avaliação %d (%s): fonte vazia", i+1, a.ID)
		}
		if a.ID != "" {
			if vistos[a.ID] {
				return Relatorio{}, fmt.Errorf("id duplicado: %s", a.ID)
			}
			vistos[a.ID] = true
		}
		peso := 1.0
		if p, ok := e.Pesos[a.Fonte]; ok {
			if p <= 0 {
				return Relatorio{}, fmt.Errorf("peso da fonte %s deve ser positivo", a.Fonte)
			}
			peso = p
		}
		soma += a.Nota
		somaPond += a.Nota * peso
		somaPesos += peso
		dist[int(math.Round(a.Nota))]++
		f := fontes[a.Fonte]
		if f == nil {
			f = &acc{}
			fontes[a.Fonte] = f
		}
		f.n++
		f.soma += a.Nota
		ts := temasDoTexto(a.Texto)
		for _, t := range ts {
			ta := temasAcc[t]
			if ta == nil {
				ta = &acc{}
				temasAcc[t] = ta
			}
			ta.n++
			ta.soma += a.Nota
			if len(temasEx[t]) < 2 && a.ID != "" {
				temasEx[t] = append(temasEx[t], a.ID)
			}
		}
		if a.Respondida {
			rel.Respondidas++
		} else {
			tema := ""
			if len(ts) > 0 {
				tema = ts[0]
			}
			rel.FilaResposta = append(rel.FilaResposta, ItemFila{
				ID: a.ID, Fonte: a.Fonte, Autor: a.Autor, Nota: a.Nota,
				Data: a.Data, Tema: tema, Sugestao: Sugestao(a, tema),
			})
		}
		if a.Nota <= 2 {
			rel.Alertas = append(rel.Alertas, Alerta{
				ID: a.ID, Fonte: a.Fonte, Autor: a.Autor, Nota: a.Nota,
				Motivo: "nota baixa (≤ 2) — responder primeiro",
			})
		}
	}
	rel.Total = len(e.Avaliacoes)
	rel.MediaSimples = arredonda(soma / float64(rel.Total))
	rel.MediaPonderada = arredonda(somaPond / somaPesos)
	rel.Estrelas = math.Round(rel.MediaPonderada*2) / 2
	rel.PercentRespond = arredonda(100 * float64(rel.Respondidas) / float64(rel.Total))

	nomes := make([]string, 0, len(fontes))
	for n := range fontes {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	for _, n := range nomes {
		peso := 1.0
		if p, ok := e.Pesos[n]; ok {
			peso = p
		}
		rel.PorFonte = append(rel.PorFonte, ResumoFonte{
			Fonte: n, Total: fontes[n].n,
			Media: arredonda(fontes[n].soma / float64(fontes[n].n)), Peso: peso,
		})
	}
	for t, ta := range temasAcc {
		rel.Temas = append(rel.Temas, Tema{
			Tema: t, Mencoes: ta.n, Media: arredonda(ta.soma / float64(ta.n)),
			Exemplos: temasEx[t],
		})
	}
	sort.Slice(rel.Temas, func(i, j int) bool {
		if rel.Temas[i].Mencoes != rel.Temas[j].Mencoes {
			return rel.Temas[i].Mencoes > rel.Temas[j].Mencoes
		}
		return rel.Temas[i].Tema < rel.Temas[j].Tema
	})
	// Fila: nota mais baixa primeiro; empate pela data mais antiga.
	sort.SliceStable(rel.FilaResposta, func(i, j int) bool {
		if rel.FilaResposta[i].Nota != rel.FilaResposta[j].Nota {
			return rel.FilaResposta[i].Nota < rel.FilaResposta[j].Nota
		}
		return rel.FilaResposta[i].Data < rel.FilaResposta[j].Data
	})
	sort.SliceStable(rel.Alertas, func(i, j int) bool {
		return rel.Alertas[i].Nota < rel.Alertas[j].Nota
	})
	if rel.FilaResposta == nil {
		rel.FilaResposta = []ItemFila{}
	}
	if rel.Alertas == nil {
		rel.Alertas = []Alerta{}
	}
	if rel.Temas == nil {
		rel.Temas = []Tema{}
	}
	return rel, nil
}

// EstrelasTexto desenha ★/☆ para uma média (meia estrela vira ⯪).
func EstrelasTexto(media float64) string {
	var b strings.Builder
	for i := 1; i <= 5; i++ {
		switch {
		case media >= float64(i)-0.25:
			b.WriteString("★")
		case media >= float64(i)-0.75:
			b.WriteString("⯪")
		default:
			b.WriteString("☆")
		}
	}
	return b.String()
}
