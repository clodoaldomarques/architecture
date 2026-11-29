package service

import (
	"domain-events/domain/entity"
	"domain-events/domain/port"
)

type OrderService struct {
	repository port.OrderRepository
	publisher  port.EventPublisher
}

func NewOrderService(repository port.OrderRepository, publisher port.EventPublisher) *OrderService {
	return &OrderService{repository: repository, publisher: publisher}
}

func (s *OrderService) Create(order entity.Order) (*entity.Order, error) {
	result, err := s.repository.Create(order)
	if err != nil {
		return nil, err
	}

	s.publisher.Notify(entity.OrderCreated{OrderID: result.ID()})
	return result, nil
}

func (s *OrderService) ChangeAddress(order entity.Order, address entity.Address) {
	// The entity decides which event happened; the service only publishes it.
	s.publisher.Notify(order.ChangeAddress(address))
}
