// Package conveyer connects string handlers through named channels.
package conveyer

import "context"

// Conveyer links registered handlers by channel name.
type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
}

// New creates a conveyer whose channels each have the given buffer size.
func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) channel(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}
