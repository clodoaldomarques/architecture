package main

import "context"

type callResult struct {
	index int
	value any
	err   error
}

func runChannel(ctx context.Context, sc scenario) error {
	const calls = 3

	sem := make(chan struct{}, 2) // same concurrency cap as errgroup's SetLimit
	ch := make(chan callResult, calls)

	start := func(index int, fn func(context.Context) (any, error)) {
		// Pega a vaga aqui, como no g.Go: a ordem das chamadas fica definida.
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()

			value, err := fn(ctx)
			ch <- callResult{index: index, value: value, err: err}
		}()
	}

	start(0, func(ctx context.Context) (any, error) { return fetchUser(ctx, 42, sc.user) })
	start(1, func(ctx context.Context) (any, error) { return fetchOrder(ctx, 42, sc.order) })
	start(2, func(ctx context.Context) (any, error) { return fetchRate(ctx, "BRL", "USD", sc.rate) })

	// Read exactly once per call; the index restores the expected order.
	results := make([]callResult, calls)
	for i := 0; i < calls; i++ {
		r := <-ch
		results[r.index] = r
	}

	// Diferente do errgroup: não há contexto derivado, então todas as chamadas
	// terminam e os erros são verificados na ordem dos índices.
	errs := [3]error{results[0].err, results[1].err, results[2].err}
	reportResults("channel", results[0].value.(User), results[1].value.(Order), results[2].value.(ExchangeRate), errs)

	for _, err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}
