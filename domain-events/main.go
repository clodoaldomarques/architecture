package main

import (
	"log"

	"domain-events/adapter/db"
	"domain-events/adapter/pubsub"
	"domain-events/adapter/sns"
	"domain-events/domain/entity"
	"domain-events/service"

	"github.com/google/uuid"
)

func main() {
	// Composition root: adapters are created here and injected into the service.
	publisher := pubsub.NewInMemoryEventPublisher()
	repository := db.NewOrderRepository()
	snsAdapter := &sns.SNS{}

	publisher.Subscribe(repository,
		entity.OrderCreated{},
		entity.OrderDispatched{},
		entity.OrderDelivered{},
		entity.OrderDeliveryFailed{},
	)
	publisher.Subscribe(snsAdapter,
		entity.OrderCreated{},
		entity.DeliveryAddressChanged{},
	)

	orderService := service.NewOrderService(repository, publisher)

	ord := entity.Order{
		OrderID: uuid.New(),
		DeliveryAddress: entity.Address{
			Street: "Rua dos bobos",
			Number: "0",
		},
	}

	if _, err := orderService.Create(ord); err != nil {
		log.Println(err)
	}

	orderService.ChangeAddress(ord, entity.Address{
		Street: "Rua dos caramelos",
		Number: "123",
	})

	// OrderCreated is asynchronous, so drain it before the process exits.
	publisher.Wait()
}
