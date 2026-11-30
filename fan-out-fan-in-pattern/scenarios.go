package main

import (
	"errors"
	"time"
)

var (
	errUserDown = errors.New("user: serviço indisponível")
	errRateDown = errors.New("rate: serviço indisponível")
)

// scenario descreve uma execução com latências e falhas determinísticas.
type scenario struct {
	name  string
	user  callPlan
	order callPlan
	rate  callPlan
}

func scenarios() []scenario {
	// Linha de base: latências originais e nenhuma falha.
	success := scenario{
		name:  "sucesso",
		user:  callPlan{latency: 120 * time.Millisecond},
		order: callPlan{latency: 200 * time.Millisecond},
		rate:  callPlan{latency: 80 * time.Millisecond},
	}

	// Falha rápida: no errgroup, o contexto derivado cancela os irmãos.
	userFails := success
	userFails.name = "falha rápida no user"
	userFails.user = callPlan{latency: 40 * time.Millisecond, err: errUserDown}

	// Falha na terceira chamada: com SetLimit(2), rate só começa quando user
	// termina (120ms) e então cancela order, que ainda estava em voo.
	rateFails := success
	rateFails.name = "falha no rate após liberar uma vaga"
	rateFails.rate = callPlan{latency: 20 * time.Millisecond, err: errRateDown}

	return []scenario{success, userFails, rateFails}
}
