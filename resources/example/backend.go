// Package example is the template resource implementation. Replace it with your
// service: keep the arp.Service wiring in service.go and swap the Backend.
package example

import (
	"fmt"
	"sort"
	"sync"
)

// Backend is the external system this resource wraps. Real implementations call
// the real API; Fake is used for dev/tests.
type Backend interface {
	GetItem(id string) (Item, error)
	PutItem(id, text string) (Item, error)
	ListItems() ([]Item, error)
}

type Item struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Rev  string `json:"rev"`
}

type Fake struct {
	mu    sync.Mutex
	items map[string]Item
	rev   int
}

func NewFake() *Fake { return &Fake{items: map[string]Item{}} }

func (f *Fake) GetItem(id string) (Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, ok := f.items[id]
	if !ok {
		return Item{}, fmt.Errorf("item %s not found", id)
	}
	return it, nil
}

func (f *Fake) PutItem(id, text string) (Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rev++
	it := Item{ID: id, Text: text, Rev: fmt.Sprintf("r%d", f.rev)}
	f.items[id] = it
	return it, nil
}

func (f *Fake) ListItems() ([]Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Item, 0, len(f.items))
	for _, it := range f.items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
