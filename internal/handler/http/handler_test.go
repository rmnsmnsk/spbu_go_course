package httphandler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"movie-service/internal/domain"
)

type fakeService struct {
	loadResult domain.LoadResult
	loadErr    error
	last       domain.Movie
	lastErr    error
	search     []domain.Movie
	searchErr  error
	query      string
}

func (s *fakeService) LoadMovies(context.Context, int64, int64) (domain.LoadResult, error) {
	return s.loadResult, s.loadErr
}
func (s *fakeService) GetLastMovie(context.Context) (domain.Movie, error) {
	return s.last, s.lastErr
}
func (s *fakeService) SearchMovies(_ context.Context, query string) ([]domain.Movie, error) {
	s.query = query
	return s.search, s.searchErr
}

func request(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestHTMLSearch(t *testing.T) {
	genre, poster := "Drama", "https://example.com/poster.jpg"
	duration := int32(167)
	rating := 8.1
	service := &fakeService{search: []domain.Movie{{
		ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
		Genre: &genre, DurationMinutes: &duration, PosterImageURL: &poster, Ratings: &rating,
	}}}
	handler := New(service)

	form := request(t, handler, "/")
	if form.Code != http.StatusOK || !strings.Contains(form.Body.String(), `name="q"`) || !strings.Contains(form.Body.String(), `action="/results"`) {
		t.Fatalf("form response = %d %s", form.Code, form.Body.String())
	}

	results := request(t, handler, "/results?q=Tarkovsky")
	if results.Code != http.StatusOK || !strings.HasPrefix(results.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("results headers = %d %q", results.Code, results.Header().Get("Content-Type"))
	}
	for _, value := range []string{"Solaris", "Andrei Tarkovsky", "Drama", "167", poster} {
		if !strings.Contains(results.Body.String(), value) {
			t.Fatalf("results do not contain %q: %s", value, results.Body.String())
		}
	}
	if service.query != "Tarkovsky" {
		t.Fatalf("SearchMovies query = %q", service.query)
	}

	service.search = []domain.Movie{}
	empty := request(t, handler, "/results?q=unknown")
	if !strings.Contains(empty.Body.String(), "ничего не найдено") {
		t.Fatalf("empty results = %s", empty.Body.String())
	}

	service.searchErr = domain.ErrInvalidQuery
	invalid := request(t, handler, "/results?q=")
	if invalid.Code != http.StatusBadRequest || !strings.Contains(invalid.Body.String(), domain.ErrInvalidQuery.Error()) {
		t.Fatalf("invalid results = %d %s", invalid.Code, invalid.Body.String())
	}
}

func TestJSONRoutes(t *testing.T) {
	genre := "Science fiction"
	service := &fakeService{
		loadResult: domain.LoadResult{Movies: []domain.Movie{{ID: 1, Title: "Solaris", Genre: &genre}}},
		last:       domain.Movie{ID: 1, Title: "Solaris", Genre: &genre},
		search:     []domain.Movie{{ID: 1, Title: "Solaris", Genre: &genre}},
	}
	handler := New(service)

	for _, target := range []string{"/load-movies?from=1&to=1", "/last-movie", "/search?q=solaris"} {
		response := request(t, handler, target)
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"genre":"Science fiction"`) {
			t.Fatalf("%s = %d %s", target, response.Code, response.Body.String())
		}
	}

	service.loadResult.Errors = []domain.LoadError{{ID: 2, Message: "movie not found"}}
	partial := request(t, handler, "/load-movies?from=1&to=2")
	if partial.Code != http.StatusMultiStatus || !strings.Contains(partial.Body.String(), `"errors"`) {
		t.Fatalf("partial = %d %s", partial.Code, partial.Body.String())
	}

	for _, target := range []string{"/load-movies", "/load-movies?from=x&to=2", "/load-movies?from=1&to=0"} {
		if response := request(t, handler, target); response.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d", target, response.Code)
		}
	}

	healthResponse := request(t, handler, "/health")
	if healthResponse.Code != http.StatusOK || !strings.Contains(healthResponse.Body.String(), `"ok"`) {
		t.Fatalf("health = %d %s", healthResponse.Code, healthResponse.Body.String())
	}
	spec := request(t, handler, "/swagger/openapi.yaml")
	if spec.Code != http.StatusOK || !strings.Contains(spec.Body.String(), "openapi:") {
		t.Fatalf("openapi = %d %s", spec.Code, spec.Body.String())
	}
}

func TestServiceErrorMapping(t *testing.T) {
	tests := []struct {
		err  error
		code int
	}{
		{domain.ErrInvalidRange, http.StatusBadRequest},
		{domain.ErrInvalidQuery, http.StatusBadRequest},
		{domain.ErrNoMovies, http.StatusNotFound},
		{domain.ErrNotFound, http.StatusNotFound},
		{context.DeadlineExceeded, http.StatusGatewayTimeout},
		{domain.ErrUpstreamTimeout, http.StatusGatewayTimeout},
		{context.Canceled, http.StatusRequestTimeout},
		{errors.New("dependency failed"), http.StatusBadGateway},
	}
	for _, tt := range tests {
		service := &fakeService{lastErr: tt.err}
		response := request(t, New(service), "/last-movie")
		if response.Code != tt.code {
			t.Fatalf("error %v status = %d, want %d", tt.err, response.Code, tt.code)
		}
	}
}
