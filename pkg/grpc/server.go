package grpc

import (
	"context"
	"errors"
	"log"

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
	resp, err := handler(ctx, request)
	if err != nil {
		return resp, err
	}

	// check if the gRPC message is an error
	st, ok := FromError(err)
	log.Panicf("from error response, %v", st)
	if !ok {
		// TODO: we could figure a way how to prevent/fix the error but for now lets just panic.
		panic("grpc error")
	}
	return resp, nil
}
