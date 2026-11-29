package pubsub

import (
	"sync"

	"domain-events/domain/entity"
	"domain-events/domain/port"
)

type InMemoryEventPublisher struct {
	mu       sync.Mutex
	handlers map[string][]port.EventHandler
	wg       sync.WaitGroup
}

var _ port.EventPublisher = (*InMemoryEventPublisher)(nil)

func NewInMemoryEventPublisher() *InMemoryEventPublisher {
	return &InMemoryEventPublisher{handlers: make(map[string][]port.EventHandler)}
}

func (p *InMemoryEventPublisher) Subscribe(handler port.EventHandler, events ...entity.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, event := range events {
		p.handlers[event.Name()] = append(p.handlers[event.Name()], handler)
	}
}

func (p *InMemoryEventPublisher) Notify(event entity.Event) {
	if event.IsAsynchronous() {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			p.notify(event)
		}()
		return
	}

	p.notify(event)
}

// Wait blocks until every asynchronous notification has finished.
func (p *InMemoryEventPublisher) Wait() {
	p.wg.Wait()
}

func (p *InMemoryEventPublisher) notify(event entity.Event) {
	p.mu.Lock()
	handlers := append([]port.EventHandler(nil), p.handlers[event.Name()]...)
	p.mu.Unlock()

	for _, handler := range handlers {
		handler.Notify(event)
	}
}
