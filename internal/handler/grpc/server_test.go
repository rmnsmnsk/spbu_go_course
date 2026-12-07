package grpchandler

import (
	"context"
	"errors"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	moviev1 "movie-service/gen/movie/v1"
	"movie-service/internal/domain"
)

type fakeService struct {
	result  domain.LoadResult
	loadErr error
	last    domain.Movie
	lastErr error
}

func (s *fakeService) LoadMovies(context.Context, int64, int64) (domain.LoadResult, error) {
	return s.result, s.loadErr
}
func (s *fakeService) GetLastMovie(context.Context) (domain.Movie, error) {
	return s.last, s.lastErr
}
func (s *fakeService) SearchMovies(context.Context, string) ([]domain.Movie, error) {
	return nil, nil
}

func TestServerMethods(t *testing.T) {
	service := &fakeService{
		result: domain.LoadResult{
			Movies: []domain.Movie{{ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}},
			Errors: []domain.LoadError{{ID: 2, Message: "not found"}},
		},
		last: domain.Movie{ID: 3, Title: "Stalker"},
	}
	server := New(service)
	loaded, err := server.LoadMovies(context.Background(), &moviev1.LoadMoviesRequest{From: 1, To: 2})
	if err != nil || len(loaded.GetMovies()) != 1 || len(loaded.GetErrors()) != 1 {
		t.Fatalf("LoadMovies() = %#v, %v", loaded, err)
	}
	last, err := server.GetLastMovie(context.Background(), &moviev1.GetLastMovieRequest{})
	if err != nil || last.GetId() != 3 {
		t.Fatalf("GetLastMovie() = %#v, %v", last, err)
	}
}

func TestGRPCErrorMapping(t *testing.T) {
	tests := []struct {
		err  error
		code codes.Code
	}{
		{domain.ErrInvalidRange, codes.InvalidArgument},
		{domain.ErrNoMovies, codes.NotFound},
		{domain.ErrNotFound, codes.NotFound},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{domain.ErrUpstreamTimeout, codes.DeadlineExceeded},
		{context.Canceled, codes.Canceled},
		{errors.New("failed"), codes.Unavailable},
	}
	for _, tt := range tests {
		if got := status.Code(grpcError(tt.err)); got != tt.code {
			t.Fatalf("grpcError(%v) = %v, want %v", tt.err, got, tt.code)
		}
	}
}

func TestGeneratedGRPCClientAndRegistration(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	moviev1.RegisterMovieServiceServer(server, New(&fakeService{last: domain.Movie{ID: 7, Title: "Seven"}}))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	connection, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })

	client := moviev1.NewMovieServiceClient(connection)
	last, err := client.GetLastMovie(context.Background(), &moviev1.GetLastMovieRequest{})
	if err != nil || last.GetId() != 7 {
		t.Fatalf("client.GetLastMovie() = %#v, %v", last, err)
	}
	if _, err := client.LoadMovies(context.Background(), &moviev1.LoadMoviesRequest{From: 1, To: 1}); err != nil {
		t.Fatalf("client.LoadMovies() error = %v", err)
	}
}
