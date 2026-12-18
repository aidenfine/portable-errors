package grpc

import (
	"context"
	"errors"

	"google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
)

type GRPCStatus interface {
	GRPCStatus() *status.Status
}

func FromError(err error) (*status.Status, bool) {
	if err == nil {
		return nil, true
	}
	var gs interface {
		GRPCStatus() *status.Status
	}

	if errors.As(err, &gs) {
		return gs.GRPCStatus(), true
	}
	return nil, false
}

func Server(ctx context.Context, request any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	return handler(ctx, request)
}
