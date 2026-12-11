package rpc

import (
	schemaConnectV2 "buf.build/gen/go/open-feature/flagd/connectrpc/go/v2/flagd/evaluation/v2/evaluationv2connect"
	v2 "buf.build/gen/go/open-feature/flagd/protocolbuffers/go/flagd/evaluation/v2"
	"context"
)

// MockClient is a test mock for service client
type MockClient struct {
	booleanResponse v2.ResolveBooleanResponse
	stringResponse  v2.ResolveStringResponse
	floatResponse   v2.ResolveFloatResponse
	intResponse     v2.ResolveIntResponse
	objResponse     v2.ResolveObjectResponse

	error error
}

func (m *MockClient) ResolveBoolean(context.Context, *v2.ResolveBooleanRequest) (*v2.ResolveBooleanResponse, error) {
	return &m.booleanResponse, m.error
}

func (m *MockClient) ResolveString(context.Context, *v2.ResolveStringRequest) (*v2.ResolveStringResponse, error) {
	return &m.stringResponse, m.error
}

func (m *MockClient) ResolveFloat(context.Context, *v2.ResolveFloatRequest) (*v2.ResolveFloatResponse, error) {
	return &m.floatResponse, m.error
}

func (m *MockClient) ResolveInt(context.Context, *v2.ResolveIntRequest) (*v2.ResolveIntResponse, error) {
	return &m.intResponse, m.error
}

func (m *MockClient) ResolveObject(context.Context, *v2.ResolveObjectRequest) (*v2.ResolveObjectResponse, error) {
	return &m.objResponse, m.error
}

func (m *MockClient) EventStream(context.Context, *v2.EventStreamRequest) (schemaConnectV2.ServiceEventStreamClientStream, error) {
	return schemaConnectV2.ServiceEventStreamClientStream{}, m.error
}
