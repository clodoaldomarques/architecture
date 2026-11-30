package main

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func runErrgroup(ctx context.Context, sc scenario) error {
	// WithContext devolve um ctx cancelado quando a primeira goroutine
	// retorna erro (ou quando Wait termina).
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(2) // semaphore-like cap on concurrent calls

	// Cada goroutine escreve uma variável e um índice distintos: sem data race.
	var (
		user  User
		order Order
		rate  ExchangeRate
		errs  [3]error
	)

	g.Go(func() error {
		v, err := fetchUser(ctx, 42, sc.user)
		user, errs[0] = v, err
		return err
	})
	g.Go(func() error {
		v, err := fetchOrder(ctx, 42, sc.order)
		order, errs[1] = v, err
		return err
	})
	g.Go(func() error {
		v, err := fetchRate(ctx, "BRL", "USD", sc.rate)
		rate, errs[2] = v, err
		return err
	})

	// Wait espera todas as goroutines e devolve só o primeiro erro: os
	// "context canceled" dos irmãos não sobrescrevem essa causa.
	err := g.Wait()
	reportResults("errgroup", user, order, rate, errs)
	return err
}
