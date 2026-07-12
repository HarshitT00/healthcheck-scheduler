package healthcheck

import (
	"context"
)

// Checker is our Core Strategy Interface.
type Checker interface {
	Check(ctx context.Context) Result
}
