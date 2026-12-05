package stocks

import (
	"errors"
	"fmt"
	"math"
)

type Entry struct {
	Operation string  `json:"operation"`
	UnitCost  float64 `json:"unit-cost"`
	Quantity  int64   `json:"quantity"`
}

func (e Entry) calculateCost() float64 {
	return e.UnitCost * float64(e.Quantity)
}

func (e Entry) Validate() error {
	if e.Operation != string(BUY) && e.Operation != string(SELL) {
		return errors.New("invalid operation")
	}
	if e.Quantity == 0 {
		return errors.New("invalid quantity")
	}
	if e.UnitCost <= float64(0) {
		return errors.New("invalid unit-cost")
	}
	return nil
}

type Rate struct {
	Tax float64 `json:"tax"`
}

func (r *Rate) MarshalJSON() ([]byte, error) {
	s := fmt.Sprintf(`{"tax":%.*f}`, 2, math.Round(r.Tax*100)/100)
	return []byte(s), nil
}
