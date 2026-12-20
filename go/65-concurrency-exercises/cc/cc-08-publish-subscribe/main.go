package main

import "sync"

type topicItem struct {
	mu       sync.RWMutex
	channels map[<-chan string]chan string
}

type PubSub struct {
	mu       sync.RWMutex
	capacity int
	topics   map[string]*topicItem
}

func NewPubSub(capacity int) *PubSub {
	return &PubSub{
		capacity: capacity,
		topics:   make(map[string]*topicItem),
	}
}

func (p *PubSub) Subscribe(topic string) <-chan string {
	p.mu.Lock()
	defer p.mu.Unlock()

	ch := make(chan string, p.capacity)

	item, ok := p.topics[topic]
	if !ok {
		item = &topicItem{channels: make(map[<-chan string]chan string)}
		p.topics[topic] = item
	}

	item.mu.Lock()
	defer item.mu.Unlock()

	item.channels[ch] = ch

	return ch
}

func (p *PubSub) Publish(topic, message string) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	item, ok := p.topics[topic]

	if !ok {
		return
	}

	item.mu.RLock()
	defer item.mu.RUnlock()

	for _, ch := range item.channels {
		select {
		case ch <- message:
		default:
		}
	}
}

func (p *PubSub) Unsubscribe(topic string, ch <-chan string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	item, ok := p.topics[topic]
	if !ok {
		return
	}

	item.mu.Lock()
	defer item.mu.Unlock()

	ctrlCh, ok := item.channels[ch]
	if !ok {
		return
	}

	close(ctrlCh)
	delete(item.channels, ch)
	if len(item.channels) == 0 {
		delete(p.topics, topic)
	}
}
