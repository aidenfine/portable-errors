package errors

import (
	"context"

	pb "github.com/aidenfine/portable-errors/proto"
)

// finish
func EncodeError(ctx context.Context, err error) *pb.EncodedError {
	return &pb.EncodedError{}
}
