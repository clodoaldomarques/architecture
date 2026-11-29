package db

import (
	"fmt"

	"domain-events/domain/entity"
	"domain-events/domain/port"

	"github.com/google/uuid"
)

type OrderRepository struct{}

var _ port.OrderRepository = (*OrderRepository)(nil)
var _ port.EventHandler = (*OrderRepository)(nil)

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

func (o OrderRepository) Create(order entity.Order) (*entity.Order, error) {
	fmt.Println("Insert in database")
	return &order, nil
}

func (o OrderRepository) Update(orderID uuid.UUID, order entity.Order) error {
	return nil
}

func (o OrderRepository) Delete(orderID uuid.UUID) error {
	return nil
}

func (o OrderRepository) Notify(event entity.Event) {
	switch event.Name() {
	case entity.OrderCreated{}.Name():
		evt := event.(entity.OrderCreated)
		fmt.Printf("Repository Event, OrderID: %v \n", evt.OrderID.String())
	default:
		fmt.Println(event.Name())
	}
}
