package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	readers.Add(len(inputs))

	for _, input := range inputs {
		go func() {
			defer readers.Done()

			forwardInput(ctx, input, output)
		}()
	}

	readers.Wait()

	return nil
}

func forwardInput(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		value, ok := readValue(ctx, input)
		if !ok {
			return
		}

		if strings.Contains(value, "no multiplexer") {
			continue
		}

		if !writeValue(ctx, output, value) {
			return
		}
	}
}
