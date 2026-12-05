package stocks

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateTax(t *testing.T) {
	tests := []struct {
		name string
		args func() []Entry
		want func(t *testing.T, rates []Rate, err error)
	}{
		{
			name: "Case 01",
			args: func() []Entry {
				return []Entry{
					{
						Operation: "buy",
						UnitCost:  10,
						Quantity:  100,
					},
					{
						Operation: "sell",
						UnitCost:  15,
						Quantity:  50,
					},
					{
						Operation: "sell",
						UnitCost:  15,
						Quantity:  50,
					},
				}
			},
			want: func(t *testing.T, rates []Rate, err error) {
				assert.Nil(t, err)
				assert.Equal(t, int(3), len(rates))
				assert.Equal(t, float64(0), rates[0].Tax)
				assert.Equal(t, float64(0), rates[1].Tax)
				assert.Equal(t, float64(0), rates[2].Tax)
			},
		},
		{
			name: "Case 02",
			args: func() []Entry {
				return []Entry{
					{
						Operation: "buy",
						UnitCost:  10,
						Quantity:  10000,
					},
					{
						Operation: "sell",
						UnitCost:  20,
						Quantity:  5000,
					},
					{
						Operation: "sell",
						UnitCost:  5,
						Quantity:  5000,
					},
				}
			},
			want: func(t *testing.T, rates []Rate, err error) {
				assert.Nil(t, err)
				assert.Equal(t, int(3), len(rates))
				assert.Equal(t, float64(0), rates[0].Tax)
				assert.Equal(t, float64(10000), rates[1].Tax)
				assert.Equal(t, float64(0), rates[2].Tax)
			},
		},
		{
			name: "Case 03",
			args: func() []Entry {
				return []Entry{
					{
						Operation: "buy",
						UnitCost:  10,
						Quantity:  10000,
					},
					{
						Operation: "sell",
						UnitCost:  5,
						Quantity:  5000,
					},
					{
						Operation: "sell",
						UnitCost:  20,
						Quantity:  3000,
					},
				}
			},
			want: func(t *testing.T, rates []Rate, err error) {
				assert.Nil(t, err)
				assert.Equal(t, int(3), len(rates))
				assert.Equal(t, float64(0), rates[0].Tax)
				assert.Equal(t, float64(0), rates[1].Tax)
				assert.Equal(t, float64(1000), rates[2].Tax)
			},
		},
		{
			name: "Case 04",
			args: func() []Entry {
				return []Entry{
					{
						Operation: "buy",
						UnitCost:  10,
						Quantity:  10000,
					},
					{
						Operation: "buy",
						UnitCost:  25,
						Quantity:  5000,
					},
					{
						Operation: "sell",
						UnitCost:  15,
						Quantity:  10000,
					},
				}
			},
			want: func(t *testing.T, rates []Rate, err error) {
				assert.Nil(t, err)
				assert.Equal(t, int(3), len(rates))
				assert.Equal(t, float64(0), rates[0].Tax)
				assert.Equal(t, float64(0), rates[1].Tax)
				assert.Equal(t, float64(0), rates[2].Tax)
			},
		},
		{
			name: "Case 05",
			args: func() []Entry {
				return []Entry{
					{
						Operation: "buy",
						UnitCost:  10,
						Quantity:  10000,
					},
					{
						Operation: "buy",
						UnitCost:  25,
						Quantity:  5000,
					},
					{
						Operation: "sell",
						UnitCost:  15,
						Quantity:  10000,
					},
					{
						Operation: "sell",
						UnitCost:  25,
						Quantity:  5000,
					},
				}
			},
			want: func(t *testing.T, rates []Rate, err error) {
				assert.Nil(t, err)
				assert.Equal(t, int(4), len(rates))
				assert.Equal(t, float64(0), rates[0].Tax)
				assert.Equal(t, float64(0), rates[1].Tax)
				assert.Equal(t, float64(0), rates[2].Tax)
				assert.Equal(t, float64(10000), rates[3].Tax)
			},
		},
		{
			name: "Case 06",
			args: func() []Entry {
				return []Entry{
					{
						Operation: "buy",
						UnitCost:  10,
						Quantity:  10000,
					},
					{
						Operation: "sell",
						UnitCost:  2,
						Quantity:  5000,
					},
					{
						Operation: "sell",
						UnitCost:  20,
						Quantity:  2000,
					},
					{
						Operation: "sell",
						UnitCost:  20,
						Quantity:  2000,
					},
					{
						Operation: "sell",
						UnitCost:  25,
						Quantity:  1000,
					},
				}
			},
			want: func(t *testing.T, rates []Rate, err error) {
				assert.Nil(t, err)
				assert.Equal(t, int(5), len(rates))
				assert.Equal(t, float64(0), rates[0].Tax)
				assert.Equal(t, float64(0), rates[1].Tax)
				assert.Equal(t, float64(0), rates[2].Tax)
				assert.Equal(t, float64(0), rates[3].Tax)
				assert.Equal(t, float64(3000), rates[4].Tax)
			},
		},
		{
			name: "Case 07",
			args: func() []Entry {
				return []Entry{
					{
						Operation: "buy",
						UnitCost:  10,
						Quantity:  10000,
					},
					{
						Operation: "sell",
						UnitCost:  2,
						Quantity:  5000,
					},
					{
						Operation: "sell",
						UnitCost:  20,
						Quantity:  2000,
					},
					{
						Operation: "sell",
						UnitCost:  20,
						Quantity:  2000,
					},
					{
						Operation: "sell",
						UnitCost:  25,
						Quantity:  1000,
					},
					{
						Operation: "buy",
						UnitCost:  20,
						Quantity:  10000,
					},
					{
						Operation: "sell",
						UnitCost:  15,
						Quantity:  5000,
					},
					{
						Operation: "sell",
						UnitCost:  30,
						Quantity:  4350,
					},
					{
						Operation: "sell",
						UnitCost:  30,
						Quantity:  650,
					},
				}
			},
			want: func(t *testing.T, rates []Rate, err error) {
				assert.Nil(t, err)
				assert.Equal(t, int(9), len(rates))
				assert.Equal(t, float64(0), rates[0].Tax)
				assert.Equal(t, float64(0), rates[1].Tax)
				assert.Equal(t, float64(0), rates[2].Tax)
				assert.Equal(t, float64(0), rates[3].Tax)
				assert.Equal(t, float64(3000), rates[4].Tax)
				assert.Equal(t, float64(0), rates[5].Tax)
				assert.Equal(t, float64(0), rates[6].Tax)
				assert.Equal(t, float64(3700), rates[7].Tax)
				assert.Equal(t, float64(0), rates[8].Tax)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Calculate(tt.args())
			tt.want(t, r, err)
		})
	}
}
