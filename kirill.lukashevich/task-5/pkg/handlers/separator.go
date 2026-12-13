package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("separator requires at least one output")

// SeparatorFunc sends consecutive strings to the outputs in turn.
func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		value, ok := readValue(ctx, input)
		if !ok || !writeValue(ctx, outputs[next], value) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}
