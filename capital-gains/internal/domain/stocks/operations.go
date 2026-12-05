package stocks

import (
	"errors"
	"math"
)

type Operation string

const (
	BUY  Operation = "buy"
	SELL Operation = "sell"
)

type Memory struct {
	currentQuantity int64
	averagePrice    float64
	losses          float64
}

func (m *Memory) accumulateStocks(quantity int64) error {
	m.currentQuantity = m.currentQuantity + quantity
	return nil
}

func (m *Memory) decreaseStocksAccumulated(quantity int64) error {
	if (m.currentQuantity - quantity) < 0 {
		return errors.New("invalid operation")
	}
	m.currentQuantity = m.currentQuantity - quantity
	return nil
}

func (m *Memory) accumulateLosses(loss float64) error {
	m.losses = m.losses + loss
	return nil
}

func (m *Memory) amortizeLosses(amortization float64) (float64, error) {
	if m.losses <= amortization {
		diff := amortization - m.losses
		m.losses = 0
		return diff, nil
	}

	m.losses = m.losses - amortization
	return 0, nil
}

func (m *Memory) calculateCurrentCost() float64 {
	return m.averagePrice * float64(m.currentQuantity)
}

func (m *Memory) calculateAveragePrice(e Entry) error {
	price := (m.calculateCurrentCost() + e.calculateCost()) / (float64(m.currentQuantity) + float64(e.Quantity))
	m.averagePrice = math.Round(price*100) / 100
	return nil
}

func (m *Memory) hasLoss(e Entry) bool {
	return e.UnitCost < m.averagePrice
}

func (m *Memory) calculateLoss(e Entry) float64 {
	return (m.averagePrice - e.UnitCost) * float64(e.Quantity)
}

func (m *Memory) calculateProfit(e Entry) float64 {
	return (e.UnitCost - m.averagePrice) * float64(e.Quantity)
}

var Operations = map[Operation]func(entry Entry, mem *Memory) (float64, error){
	BUY:  CalculateBuy,
	SELL: CalculateSell,
}

var (
	floor      = float64(20000.00)
	percentage = float64(0.20)
)

func Calculate(entries []Entry) ([]Rate, error) {
	var (
		rates = make([]Rate, 0, len(entries))
		mem   = new(Memory)
	)

	for _, e := range entries {
		if err := e.Validate(); err != nil {
			return nil, err
		}

		tax, err := Operations[Operation(e.Operation)](e, mem)
		if err != nil {
			return rates, err
		}
		rates = append(rates, Rate{Tax: tax})
	}
	return rates, nil
}

func CalculateBuy(entry Entry, mem *Memory) (float64, error) {
	if err := mem.calculateAveragePrice(entry); err != nil {
		return 0, err
	}

	if err := mem.accumulateStocks(entry.Quantity); err != nil {
		return 0, err
	}

	return 0, nil
}

func CalculateSell(e Entry, m *Memory) (float64, error) {
	if err := m.decreaseStocksAccumulated(e.Quantity); err != nil {
		return 0, err
	}

	if m.hasLoss(e) {
		return calculatePrejudice(e, m)
	}

	return calculateProfits(e, m)
}

func calculatePrejudice(e Entry, m *Memory) (float64, error) {
	loss := m.calculateLoss(e)
	if err := m.accumulateLosses(loss); err != nil {
		return 0, err
	}
	return 0, nil
}

func calculateProfits(e Entry, m *Memory) (float64, error) {
	if e.calculateCost() <= floor {
		return 0, nil
	}

	profit := m.calculateProfit(e)
	profit, err := m.amortizeLosses(profit)
	if err != nil {
		return 0, err
	}

	return calculateTax(profit), nil
}

func calculateTax(profit float64) float64 {
	return profit * percentage
}
