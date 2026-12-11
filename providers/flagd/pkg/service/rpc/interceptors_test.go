package rpc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	schemaConnectV2 "buf.build/gen/go/open-feature/flagd/connectrpc/go/v2/flagd/evaluation/v2/evaluationv2connect"
	schemaV2 "buf.build/gen/go/open-feature/flagd/protocolbuffers/go/flagd/evaluation/v2"
	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/voiapp/go-sdk-contrib/providers/flagd/internal/flagdmeta"
)

// TestSelectorInterceptor_Unit verifies the flagd-selector header is added to
// the outgoing call info when a selector is configured, and omitted when it
// is not.
func TestSelectorInterceptor_Unit(t *testing.T) {
	tests := []struct {
		name          string
		selector      string
		expectedValue string
	}{
		{"sends header when configured", "source=db,app=myapp", "source=db,app=myapp"},
		{"omits header when empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interceptor := newSelectorInterceptor(tt.selector)

			ctx, _ := connect.NewClientContext(context.Background())
			next := func(ctx context.Context, _ connect.Spec) (connect.ClientStream, error) {
				callInfo, _ := connect.CallInfoForClientContext(ctx)
				got := callInfo.RequestHeader().Get(flagdmeta.Selector)
				if got != tt.expectedValue {
					t.Errorf("expected header %q, got %q", tt.expectedValue, got)
				}
				return nil, nil
			}

			if _, err := interceptor(next)(ctx, connect.Spec{}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestSelectorInterceptor_E2E spins up a real connect server and verifies the
// flagd-selector header arrives on the server side via a unary call.
func TestSelectorInterceptor_E2E(t *testing.T) {
	tests := []struct {
		name         string
		selector     string
		expectHeader bool
	}{
		{"with selector", "source=db", true},
		{"without selector", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			received := make(chan string, 1)
			server := connect.NewServer()
			schemaConnectV2.RegisterServiceHandler(server, &headerCapturingHandler{received: received})
			mux := http.NewServeMux()
			connecthttp.Mount(mux, server)

			srv := httptest.NewUnstartedServer(mux)
			srv.EnableHTTP2 = true
			srv.StartTLS()
			defer srv.Close()

			httpClient := srv.Client()
			var interceptors []connect.ClientInterceptor
			if tt.selector != "" {
				interceptors = append(interceptors, newSelectorInterceptor(tt.selector))
			}
			client := schemaConnectV2.NewServiceClient(
				connect.NewClient(connecthttp.NewTransport(httpClient, srv.URL), interceptors...),
			)

			_, err := client.ResolveBoolean(context.Background(), &schemaV2.ResolveBooleanRequest{FlagKey: "k"})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			got := <-received
			if tt.expectHeader && got != tt.selector {
				t.Errorf("expected header %q, got %q", tt.selector, got)
			}
			if !tt.expectHeader && got != "" {
				t.Errorf("expected no header, got %q", got)
			}
		})
	}
}

type headerCapturingHandler struct {
	schemaConnectV2.UnimplementedServiceHandler
	received chan string
}

func (h *headerCapturingHandler) ResolveBoolean(ctx context.Context, _ *schemaV2.ResolveBooleanRequest) (*schemaV2.ResolveBooleanResponse, error) {
	callInfo, _ := connect.CallInfoForServerContext(ctx)
	h.received <- callInfo.RequestHeader().Get(flagdmeta.Selector)
	return &schemaV2.ResolveBooleanResponse{}, nil
}
