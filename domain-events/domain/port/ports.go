package port

import (
	"domain-events/domain/entity"

	"github.com/google/uuid"
)

// OrderRepository is the outgoing port for persistence.
type OrderRepository interface {
	Create(order entity.Order) (*entity.Order, error)
	Update(orderID uuid.UUID, order entity.Order) error
	Delete(orderID uuid.UUID) error
}

// EventHandler is implemented by adapters that react to domain events.
type EventHandler interface {
	Notify(event entity.Event)
}

// EventPublisher is the outgoing port used by the application service.
type EventPublisher interface {
	Subscribe(handler EventHandler, events ...entity.Event)
	Notify(event entity.Event)
}
