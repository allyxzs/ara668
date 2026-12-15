package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG desenha a fachada em miniatura: estrelas douradas da média
// ponderada e barras por fonte. Determinístico byte a byte.
func GraficoSVG(rel Relatorio) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="720" height="420" viewBox="0 0 720 420">` + "\n")
	b.WriteString(`<rect width="720" height="420" fill="#f3e2c7"/>` + "\n")
	// tijolos da fachada
	for y := 0; y < 420; y += 28 {
		off := 0
		if (y/28)%2 == 1 {
			off = 30
		}
		for x := -30 + off; x < 720; x += 60 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="56" height="24" fill="#b5654a" opacity="0.35"/>`+"\n", x, y)
		}
	}
	// placa
	b.WriteString(`<rect x="90" y="36" width="540" height="118" rx="10" fill="#2e4634" stroke="#c9a227" stroke-width="5"/>` + "\n")
	b.WriteString(`<text x="360" y="82" text-anchor="middle" font-family="Georgia,serif" font-size="30" fill="#f7ead2">Coletor de Avaliações</text>` + "\n")
	// estrelas douradas (preenchimento proporcional à média)
	for i := 0; i < 5; i++ {
		cx := 268 + i*46
		cheia := rel.MediaPonderada >= float64(i)+0.75
		metade := !cheia && rel.MediaPonderada >= float64(i)+0.25
		cor := "#5b6b5e"
		if cheia {
			cor = "#e8b921"
		} else if metade {
			cor = "#a98a3a"
		}
		fmt.Fprintf(&b, `<text x="%d" y="132" text-anchor="middle" font-size="40" fill="%s">★</text>`+"\n", cx, cor)
	}
	fmt.Fprintf(&b, `<text x="360" y="188" text-anchor="middle" font-family="Georgia,serif" font-size="19" fill="#4a3220">média ponderada %.2f · %d avaliações · %d alertas</text>`+"\n",
		rel.MediaPonderada, rel.Total, len(rel.Alertas))
	// barras por fonte (ordenadas por nome, como no relatório)
	fontes := append([]ResumoFonte(nil), rel.PorFonte...)
	sort.Slice(fontes, func(i, j int) bool { return fontes[i].Fonte < fontes[j].Fonte })
	y := 222
	for _, f := range fontes {
		larg := int(f.Media / 5 * 340)
		fmt.Fprintf(&b, `<text x="90" y="%d" font-family="Georgia,serif" font-size="16" fill="#4a3220">%s (%d)</text>`+"\n", y+16, escXML(f.Fonte), f.Total)
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="340" height="18" fill="#e5d3ae"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="%d" height="18" fill="#c9a227"/>`+"\n", y, larg)
		fmt.Fprintf(&b, `<text x="600" y="%d" font-family="Georgia,serif" font-size="16" fill="#4a3220">%.2f</text>`+"\n", y+16, f.Media)
		y += 34
	}
	b.WriteString(`<text x="360" y="408" text-anchor="middle" font-family="Georgia,serif" font-size="13" fill="#7a5c3e">ARA 668 · dados locais, nenhuma fonte consultada pela rede</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func escXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
