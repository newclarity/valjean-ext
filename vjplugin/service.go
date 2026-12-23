//stability:spec v0.1

package vjplugin

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// Envelope is the one gRPC message: JSON in a bytes field. BytesValue is the
// same on the wire as the Envelope in valjean_plugin.proto, which spares this
// package generated code.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Envelope = wrapperspb.BytesValue

// Full names of the service's methods, as valjean_plugin.proto defines them.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// Contract: inherit
	CallMethod = "/valjean.plugin.Extension/Call"
	// Contract: inherit
	RunMethod = "/valjean.plugin.Extension/Run"
)

// RunStream describes the Run method, for a client.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
var RunStream = grpc.StreamDesc{
	StreamName:    "Run",
	Handler:       handleRun,
	ServerStreams: true,
	ClientStreams: true,
}

type service interface {
	call(context.Context, *Envelope) (*Envelope, error)
	run(grpc.ServerStream) error
}

var serviceDesc = grpc.ServiceDesc{
	ServiceName: "valjean.plugin.Extension",
	HandlerType: (*service)(nil),
	Methods:     []grpc.MethodDesc{{MethodName: "Call", Handler: handleCall}},
	Streams:     []grpc.StreamDesc{RunStream},
	Metadata:    "valjean_plugin.proto",
}

func handleCall(srv any, ctx context.Context, decode func(any) error, interceptor grpc.UnaryServerInterceptor) (resp any, err error) {
	var in *Envelope
	var call grpc.UnaryHandler

	in = &Envelope{}
	err = decode(in)
	if err != nil {
		goto end
	}
	call = func(ctx context.Context, req any) (any, error) {
		return srv.(service).call(ctx, req.(*Envelope))
	}
	if interceptor == nil {
		resp, err = call(ctx, in)
		goto end
	}
	resp, err = interceptor(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: CallMethod}, call)
end:
	return resp, err
}

func handleRun(srv any, stream grpc.ServerStream) error {
	return srv.(service).run(stream)
}
