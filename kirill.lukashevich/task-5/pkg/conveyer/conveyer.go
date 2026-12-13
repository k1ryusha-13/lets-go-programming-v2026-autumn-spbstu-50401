package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

const undefined = "undefined"

var (
	errChannelNotFound = errors.New("chan not found")
	errAlreadyStarted  = errors.New("conveyer already started")
	errConveyerStopped = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error

	started atomic.Bool
	done    chan struct{}
	sendMu  sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		started:  atomic.Bool{},
		done:     make(chan struct{}),
		sendMu:   sync.RWMutex{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	in, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	in, out := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) Send(input, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return errChannelNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.done:
		return errConveyerStopped
	default:
	}

	select {
	case <-c.done:
		return errConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, ok := c.channels[output]
	if !ok {
		return "", errChannelNotFound
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}

	return value, nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	if c.started.Swap(true) {
		return errAlreadyStarted
	}

	group, runCtx := errgroup.WithContext(ctx)
	for _, handler := range c.handlers {
		group.Go(func() error {
			return handler(runCtx)
		})
	}

	<-runCtx.Done()
	close(c.done)

	defer c.closeChannels()

	if err := group.Wait(); err != nil {
		return fmt.Errorf("handler failed: %w", err)
	}

	return nil
}

func (c *Conveyer) closeChannels() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}
