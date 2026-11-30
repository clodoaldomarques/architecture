package main

import (
	"context"
	"fmt"
	"time"
)

// runner é o formato comum das duas implementações:
// recebe um contexto e um cenário, e devolve um erro.
type runner func(context.Context, scenario) error

func main() {
	ctx := context.Background()

	for _, sc := range scenarios() {
		fmt.Printf("=== %s ===\n", sc.name)
		runExample(ctx, "errgroup", sc, runErrgroup)
		runExample(ctx, "channel", sc, runChannel)
	}
}

func runExample(ctx context.Context, name string, sc scenario, run runner) {
	fmt.Printf("--- %s ---\n", name)

	start := time.Now()
	err := run(ctx, sc)
	elapsed := time.Since(start).Round(time.Millisecond)

	fmt.Printf("elapsed: %s\n", elapsed)
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
	fmt.Println()
}

// reportResults mostra o valor de cada chamada, ou o erro quando ela falhou
// ou foi cancelada. É chamado depois de g.Wait()/da leitura do canal, quando
// todas as goroutines já terminaram.
func reportResults(prefix string, user User, order Order, rate ExchangeRate, errs [3]error) {
	fmt.Printf("%s -> user=%s | order=%s | rate=%s\n",
		prefix,
		cell(errs[0], fmt.Sprintf("%q", user.Name)),
		cell(errs[1], fmt.Sprintf("%.2f", order.Total)),
		cell(errs[2], fmt.Sprintf("%s/%s %.4f", rate.From, rate.To, rate.Value)))
}

func cell(err error, value string) string {
	if err != nil {
		return fmt.Sprintf("ERR(%v)", err)
	}
	return value
}
