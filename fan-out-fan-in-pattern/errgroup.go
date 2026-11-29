package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func runErrgroup(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(2) // semaphore-like cap on concurrent calls

	// Each goroutine writes a distinct variable, so there is no data race.
	var (
		user  User
		order Order
		rate  ExchangeRate
	)

	g.Go(func() error {
		v, err := fetchUser(ctx, 42)
		user = v
		return err
	})
	g.Go(func() error {
		v, err := fetchOrder(ctx, 42)
		order = v
		return err
	})
	g.Go(func() error {
		v, err := fetchRate(ctx, "BRL", "USD")
		rate = v
		return err
	})

	if err := g.Wait(); err != nil {
		return err
	}

	fmt.Printf("errgroup -> user=%q order=%.2f rate=%s/%s %.4f\n",
		user.Name, order.Total, rate.From, rate.To, rate.Value)
	return nil
}
