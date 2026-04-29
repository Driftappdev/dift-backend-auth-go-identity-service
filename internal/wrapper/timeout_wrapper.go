package wrapper

import (
	"context"
	gotimeout "github.com/diftappdev/libpackage/timeout"
	"time"
)

func DoWithTimeout(ctx context.Context, timeout time.Duration, fn func(context.Context) error) error {
	return gotimeout.Do(ctx, timeout, fn)
}
