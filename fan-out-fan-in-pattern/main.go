package main

import (
	"context"
	"fmt"
	"time"
)

// runner é o formato comum das duas implementações:
// recebe um contexto e devolve um erro.
type runner func(context.Context) error

func main() {
	ctx := context.Background()

	// Passamos a função sem parênteses. Se escrevêssemos runErrgroup(ctx),
	// ela seria executada aqui; assim apenas entregamos a função para runExample.
	runExample(ctx, "errgroup", runErrgroup)
	runExample(ctx, "channel", runChannel)
}

func runExample(ctx context.Context, name string, run runner) {
	fmt.Printf("--- %s ---\n", name)

	start := time.Now()

	err := run(ctx)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	elapsed := time.Since(start)
	elapsed = elapsed.Round(time.Millisecond)

	fmt.Printf("elapsed: %s\n\n", elapsed)
}
