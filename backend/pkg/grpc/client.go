package grpc

import (
	"context"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// ClientOptions gRPC 客户端选项
type ClientOptions struct {
	Address         string
	Timeout         time.Duration
	Tracer          trace.Tracer
	WithTracing     bool
	WithRetry       bool
	MaxRetries      int
}

// NewClient 创建 gRPC 客户端连接
func NewClient(opts ClientOptions) (*grpc.ClientConn, error) {
	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// 添加 OpenTelemetry 拦截器
	if opts.WithTracing && opts.Tracer != nil {
		dialOpts = append(dialOpts,
			grpc.WithUnaryInterceptor(otelgrpc.UnaryClientInterceptor()),
			grpc.WithStreamInterceptor(otelgrpc.StreamClientInterceptor()),
		)
	}

	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, opts.Address, dialOpts...)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

// WithUserContext 在 context 中添加用户信息
func WithUserContext(ctx context.Context, userID, userRole string) context.Context {
	md := metadata.New(map[string]string{
		"user_id":   userID,
		"user_role": userRole,
	})
	return metadata.NewOutgoingContext(ctx, md)
}

// ExtractUserFromContext 从 context 中提取用户信息
func ExtractUserFromContext(ctx context.Context) (userID, userRole string) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", ""
	}

	userIDs := md.Get("user_id")
	userRoles := md.Get("user_role")

	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	if len(userRoles) > 0 {
		userRole = userRoles[0]
	}

	return userID, userRole
}

