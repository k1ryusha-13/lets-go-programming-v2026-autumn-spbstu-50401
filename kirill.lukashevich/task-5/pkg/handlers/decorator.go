// Package handlers provides the string handlers for the conveyer.
package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoratedPrefix = "decorated: "

var errCannotDecorate = errors.New("can't be decorated")

// PrefixDecoratorFunc adds a prefix to each eligible string.
func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		value, ok := readValue(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(value, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(value, decoratedPrefix) {
			value = decoratedPrefix + value
		}

		if !writeValue(ctx, output, value) {
			return nil
		}
	}
}

func readValue(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case value, ok := <-input:
		return value, ok
	}
}

func writeValue(ctx context.Context, output chan<- string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}
