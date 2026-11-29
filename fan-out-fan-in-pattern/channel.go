package main

import (
	"context"
	"fmt"
)

type callResult struct {
	index int
	value any
	err   error
}

func runChannel(ctx context.Context) error {
	const calls = 3

	sem := make(chan struct{}, 2) // same concurrency cap as errgroup's SetLimit
	ch := make(chan callResult, calls)

	start := func(index int, fn func(context.Context) (any, error)) {
		go func() {
			sem <- struct{}{}
			defer func() { <-sem }()

			value, err := fn(ctx)
			ch <- callResult{index: index, value: value, err: err}
		}()
	}

	start(0, func(ctx context.Context) (any, error) { return fetchUser(ctx, 42) })
	start(1, func(ctx context.Context) (any, error) { return fetchOrder(ctx, 42) })
	start(2, func(ctx context.Context) (any, error) { return fetchRate(ctx, "BRL", "USD") })

	// Read exactly once per call; the index restores the expected order.
	results := make([]callResult, calls)
	for i := 0; i < calls; i++ {
		r := <-ch
		results[r.index] = r
	}

	for _, r := range results {
		if r.err != nil {
			return r.err
		}
	}

	user := results[0].value.(User)
	order := results[1].value.(Order)
	rate := results[2].value.(ExchangeRate)

	fmt.Printf("channel  -> user=%q order=%.2f rate=%s/%s %.4f\n",
		user.Name, order.Total, rate.From, rate.To, rate.Value)
	return nil
}
