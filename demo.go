package main

// Demo determinística e offline: restaurante fictício, data fixa.
func EntradaDemo() Entrada {
	return Entrada{
		Pesos: map[string]float64{"Google": 2, "TripAdvisor": 1.5, "iFood": 1, "balcão": 0.5},
		Avaliacoes: []Avaliacao{
			{ID: "g1", Fonte: "Google", Autor: "Marina", Nota: 5, Data: "2026-12-10", Texto: "Comida deliciosa, tempero perfeito e atendimento simpático.", Respondida: true},
			{ID: "g2", Fonte: "Google", Autor: "Roberto", Nota: 2, Data: "2026-12-11", Texto: "Demora enorme, espera de uma hora e o prato veio frio."},
			{ID: "g3", Fonte: "Google", Autor: "Lúcia", Nota: 4, Data: "2026-12-12", Texto: "Ambiente aconchegante, música boa. Preço um pouco caro.", Respondida: true},
			{ID: "t1", Fonte: "TripAdvisor", Autor: "Kenji", Nota: 5, Data: "2026-12-09", Texto: "Melhor massa da cidade, garçom atencioso."},
			{ID: "t2", Fonte: "TripAdvisor", Autor: "Paula", Nota: 3, Data: "2026-12-12", Texto: "Comida boa, mas banheiro sujo e fila na recepção."},
			{ID: "i1", Fonte: "iFood", Autor: "Diego", Nota: 1, Data: "2026-12-13", Texto: "Pedido atrasado, pizza crua. Nunca mais."},
			{ID: "i2", Fonte: "iFood", Autor: "Ana", Nota: 5, Data: "2026-12-13", Texto: "Entrega rápida, sobremesa deliciosa, custo justo.", Respondida: true},
			{ID: "b1", Fonte: "balcão", Autor: "Seu Jorge", Nota: 5, Data: "2026-12-14", Texto: "Atendimento de família, ambiente confortável."},
			{ID: "b2", Fonte: "balcão", Autor: "Clara", Nota: 4, Data: "2026-12-14", Texto: "Prato saboroso e limpeza impecável."},
		},
	}
}
