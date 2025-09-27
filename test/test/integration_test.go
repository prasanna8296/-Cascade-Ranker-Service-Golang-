package test

import (
	"context"
	"net"
	"testing"
	"time"

	"cascadeService/cascadeService/gen/rankerpb"
	"cascadeService/config"
	"cascadeService/internal/service"
	"cascadeService/pkg/logger"
	"cascadeService/pkg/metrics"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// startTestServer starts a gRPC server on a free port and returns the server and its address.
func startTestServer() (*grpc.Server, string) {
	// Initialize logger and metrics
	logger.InitLogger()
	metrics.InitMetrics()

	// Load config
	cfg := config.LoadConfig()

	// Listen on any free port
	lis, err := net.Listen("tcp", ":0")
	if err != nil {
		panic(err)
	}

	grpcServer := grpc.NewServer()
	rankerpb.RegisterRankerServer(grpcServer, service.NewRankerService(cfg))

	// Start server in a goroutine
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			panic(err)
		}
	}()

	return grpcServer, lis.Addr().String()
}

func TestSearchIntegration(t *testing.T) {
	grpcServer, addr := startTestServer()
	defer grpcServer.Stop()

	// Wait a moment to ensure server is ready
	time.Sleep(100 * time.Millisecond)

	// Connect to the test gRPC server
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	assert.NoError(t, err)
	defer conn.Close()

	client := rankerpb.NewRankerClient(conn)

	// Prepare request
	req := &rankerpb.RequestSearch{
		Params: &rankerpb.CascadeParams{
			Alpha: 1.0,
			Beta:  0.0,
			Coeffs: map[string]float64{
				"feature1": 1.0,
				"feature2": 0.5,
			},
		},
		Candidates: []*rankerpb.Candidate{
			{Id: "c1", Features: map[string]float64{"feature1": 2.0, "feature2": 1.0}},
			{Id: "c2", Features: map[string]float64{"feature1": 1.0, "feature2": 2.0}},
		},
		TopK: 1,
	}

	// Call Search RPC
	resp, err := client.Search(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 1, len(resp.Candidates))

	t.Logf("Top candidate: %s with score %.4f", resp.Candidates[0].Id, resp.Candidates[0].Score)
}
