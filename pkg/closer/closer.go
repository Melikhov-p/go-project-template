// Package closer закрывает ресурсы приложения в порядке, обратном их регистрации.
package closer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// CloseFunc освобождает один ресурс и должна уважать отмену ctx.
type CloseFunc func(ctx context.Context) error

type entry struct {
	name string
	fn   CloseFunc
}

// Closer хранит функции закрытия и вызывает их в порядке LIFO.
type Closer struct {
	mu      sync.Mutex
	entries []entry
}

// New создаёт пустой Closer.
func New() *Closer {
	return &Closer{}
}

// Add регистрирует ресурс; name используется в тексте ошибки.
func (c *Closer) Add(name string, fn CloseFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = append(c.entries, entry{name: name, fn: fn})
}

// Close закрывает все ресурсы в порядке LIFO и возвращает объединённую ошибку.
// Ошибка одного ресурса не прерывает закрытие остальных. Повторный вызов ничего не делает.
func (c *Closer) Close(ctx context.Context) error {
	c.mu.Lock()
	entries := c.entries
	c.entries = nil
	c.mu.Unlock()

	var errs []error

	for i := len(entries) - 1; i >= 0; i-- {
		if err := entries[i].fn(ctx); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", entries[i].name, err))
		}
	}

	return errors.Join(errs...)
}
