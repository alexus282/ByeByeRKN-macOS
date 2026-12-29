package main

import (
	"context"
	"errors"
	"time"
)

var errHelperUnavailable = errors.New("Постоянный помощник недоступен. Проверьте «Приложение» в настройках")

// A freshly bootstrapped launchd socket can take a moment to appear.
// Retry only the authenticated service, never an administrator prompt.
func connectHelper(ctx context.Context, use func(context.Context) bool, retry time.Duration) error {
	for i := 0; i < 3; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if use(ctx) {
			return nil
		}
		if i < 2 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retry):
			}
		}
	}
	return errHelperUnavailable
}
