package entity

import "github.com/google/uuid"

// Event interface for describing Domain Event
type Event interface {
	Name() string
	IsAsynchronous() bool
}

// GeneralError actual event
type GeneralError string

func NewGeneralError(err error) Event {
	return GeneralError(err.Error())
}

func (e GeneralError) Name() string {
	return "event.general.error"
}

func (e GeneralError) IsAsynchronous() bool {
	return false
}

// OrderEvent interface for describing Order relevant Domain Event
type OrderEvent interface {
	Event
	GetOrderID() uuid.UUID
}

// OrderDispatched actual event
type OrderDispatched struct {
	OrderID uuid.UUID
}

func (e OrderDispatched) Name() string {
	return "event.order.dispatched"
}

func (e OrderDispatched) IsAsynchronous() bool {
	return false
}

func (e OrderDispatched) GetOrderID() uuid.UUID {
	return e.OrderID
}

// OrderDelivered actual event
type OrderDelivered struct {
	OrderID uuid.UUID
}

func (e OrderDelivered) Name() string {
	return "event.order.delivery.success"
}

func (e OrderDelivered) IsAsynchronous() bool {
	return false
}

func (e OrderDelivered) GetOrderID() uuid.UUID {
	return e.OrderID
}

// OrderDeliveryFailed actual event
type OrderDeliveryFailed struct {
	OrderID uuid.UUID
}

func (e OrderDeliveryFailed) Name() string {
	return "event.order.delivery.failed"
}

func (e OrderDeliveryFailed) IsAsynchronous() bool {
	return false
}

func (e OrderDeliveryFailed) GetOrderID() uuid.UUID {
	return e.OrderID
}

type DeliveryAddressChanged struct {
	OrderID uuid.UUID
	Address string
}

func (e DeliveryAddressChanged) Name() string {
	return "event.order.delivery.address.changed"
}

func (e DeliveryAddressChanged) IsAsynchronous() bool {
	return false
}

func (e DeliveryAddressChanged) GetOrderID() uuid.UUID {
	return e.OrderID
}

type DeliveryAddressChangeFailed struct {
	OrderID uuid.UUID
}

func (e DeliveryAddressChangeFailed) Name() string {
	return "event.order.delivery.address.failed"
}

func (e DeliveryAddressChangeFailed) IsAsynchronous() bool {
	return false
}

func (e DeliveryAddressChangeFailed) GetOrderID() uuid.UUID {
	return e.OrderID
}

type OrderCreated struct {
	OrderID uuid.UUID
}

func (e OrderCreated) Name() string {
	return "event.order.created"
}

func (e OrderCreated) IsAsynchronous() bool {
	return true
}

func (e OrderCreated) GetOrderID() uuid.UUID {
	return e.OrderID
}
