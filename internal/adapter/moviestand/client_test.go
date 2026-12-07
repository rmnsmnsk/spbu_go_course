package moviestand

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"movie-service/internal/domain"
)

func newTestStand(t *testing.T, lastID int64) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 2 || parts[1] != "info.0.json" {
			http.NotFound(w, r)
			return
		}
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || id < 1 || id > lastID {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(movieResponse{
			ID:       id,
			Title:    "movie " + parts[0],
			Year:     2000 + int32(id),
			Director: "director",
		})
	}))
}

func TestGetLastMovie(t *testing.T) {
	server := newTestStand(t, 3)
	defer server.Close()
	client := New(server.URL, time.Second, 2)

	movie, err := client.GetLastMovie(context.Background())
	if err != nil {
		t.Fatalf("GetLastMovie() error = %v", err)
	}
	if movie.ID != 3 {
		t.Fatalf("GetLastMovie().ID = %d, want 3", movie.ID)
	}
}

func TestGetMoviesReturnsIndividualErrors(t *testing.T) {
	server := newTestStand(t, 3)
	defer server.Close()
	client := New(server.URL, time.Second, 2)

	result, err := client.GetMovies(context.Background(), []int64{1, 4})
	if err != nil {
		t.Fatalf("GetMovies() error = %v", err)
	}
	if len(result.Movies) != 1 || result.Movies[0].ID != 1 {
		t.Fatalf("GetMovies().Movies = %v, want movie 1", result.Movies)
	}
	if len(result.Errors) != 1 || result.Errors[0].ID != 4 {
		t.Fatalf("GetMovies().Errors = %v, want error for movie 4", result.Errors)
	}
}

func TestGetMovieOptionalFields(t *testing.T) {
	genre, wikidata, poster := "Drama", "Q29658", "https://example.com/poster.jpg"
	duration := int32(167)
	rating := 8.1
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(movieResponse{
			ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
			Genre: &genre, DurationMinutes: &duration, WikidataID: &wikidata,
			PosterImageURL: &poster, Ratings: &rating,
		})
	}))
	defer server.Close()

	movie, err := New(server.URL, time.Second, 1).GetMovie(context.Background(), 1)
	if err != nil || movie.Genre == nil || *movie.Genre != genre || movie.Ratings == nil {
		t.Fatalf("GetMovie() = %#v, %v", movie, err)
	}
}

func TestGetMoviesRangeAndValidation(t *testing.T) {
	server := newTestStand(t, 2)
	defer server.Close()
	client := New(server.URL+"/", time.Second, 10)

	result, err := client.GetMoviesRange(context.Background(), 1, 2)
	if err != nil || len(result.Movies) != 2 {
		t.Fatalf("GetMoviesRange() = %#v, %v", result, err)
	}
	for _, bounds := range [][2]int64{{0, 1}, {1, 0}, {2, 1}} {
		if _, err := client.GetMoviesRange(context.Background(), bounds[0], bounds[1]); !errors.Is(err, domain.ErrInvalidRange) {
			t.Fatalf("GetMoviesRange(%v) error = %v", bounds, err)
		}
	}
	if result, err := client.GetMovies(context.Background(), nil); err != nil || len(result.Movies) != 0 {
		t.Fatalf("empty GetMovies() = %#v, %v", result, err)
	}
}

func TestGetMovieFailures(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		timeout time.Duration
		want    error
	}{
		{name: "not found", handler: func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) }, timeout: time.Second, want: domain.ErrNotFound},
		{name: "server error", handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }, timeout: time.Second},
		{name: "broken JSON", handler: func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{")) }, timeout: time.Second},
		{name: "timeout", handler: func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(30 * time.Millisecond)
			_, _ = w.Write([]byte("{}"))
		}, timeout: time.Millisecond, want: domain.ErrUpstreamTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()
			_, err := New(server.URL, tt.timeout, 1).GetMovie(context.Background(), 1)
			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Fatalf("GetMovie() error = %v, want %v", err, tt.want)
			}
		})
	}

	if _, err := New("://bad URL", time.Second, 1).GetMovie(context.Background(), 1); err == nil {
		t.Fatal("expected request creation error")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New("http://example.invalid", time.Second, 1).GetMovie(canceled, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled GetMovie() error = %v", err)
	}
}

func TestGetLastMovieEmptyAndCanceledBatch(t *testing.T) {
	empty := newTestStand(t, 0)
	defer empty.Close()
	if _, err := New(empty.URL, time.Second, 1).GetLastMovie(context.Background()); !errors.Is(err, domain.ErrNoMovies) {
		t.Fatalf("empty GetLastMovie() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New(empty.URL, time.Second, 2).GetMovies(ctx, []int64{1, 2}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled GetMovies() error = %v", err)
	}
}
