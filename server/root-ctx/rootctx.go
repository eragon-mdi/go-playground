package rootctx

import (
	"context"
	"os/signal"
	"syscall"
)

func NotifyBackgroundCtxToShutdownSignal() (context.Context, context.CancelFunc) {
	return NotifyCtxToShutdownSignal(context.Background())
}

func NotifyCtxToShutdownSignal(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
}
