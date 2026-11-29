package sns

import (
	"fmt"

	"domain-events/domain/entity"
	"domain-events/domain/port"
)

type SNS struct{}

var _ port.EventHandler = (*SNS)(nil)

func (o SNS) Notify(event entity.Event) {
	switch event.Name() {
	case entity.OrderCreated{}.Name():
		evt := event.(entity.OrderCreated)
		fmt.Printf("SNS Event, OrderID: %v \n", evt.OrderID.String())
	case entity.DeliveryAddressChanged{}.Name():
		evt := event.(entity.DeliveryAddressChanged)
		fmt.Printf("SNS Event, OrderID: %v, New Address: %v \n", evt.OrderID.String(), evt.Address)
	default:
		fmt.Println(event.Name())
	}
}
