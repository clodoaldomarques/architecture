package entity

import (
	"fmt"

	"github.com/google/uuid"
)

type Order struct {
	OrderID         uuid.UUID
	IsDispatched    bool
	DeliveryAddress Address
}

func (o Order) ID() uuid.UUID {
	return o.OrderID
}

func (o *Order) ChangeAddress(address Address) Event {
	if o.IsDispatched {
		return DeliveryAddressChangeFailed{
			o.ID(),
		}
	}
	return DeliveryAddressChanged{
		o.ID(),
		fmt.Sprintf("%s, %s", address.Street, address.Number),
	}
}
