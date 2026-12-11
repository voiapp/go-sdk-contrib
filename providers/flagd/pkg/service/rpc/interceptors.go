package rpc

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/voiapp/go-sdk-contrib/providers/flagd/internal/flagdmeta"
)

// newSelectorInterceptor returns a connect.ClientInterceptor that adds the
// flagd-selector header to outgoing requests.
func newSelectorInterceptor(selector string) connect.ClientInterceptor {
	return func(next connect.ClientFunc) connect.ClientFunc {
		return func(ctx context.Context, spec connect.Spec) (connect.ClientStream, error) {
			if selector != "" {
				callInfo, _ := connect.CallInfoForClientContext(ctx)
				callInfo.RequestHeader().Set(flagdmeta.Selector, selector)
			}
			return next(ctx, spec)
		}
	}
}
