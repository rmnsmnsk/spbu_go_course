package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"movie-service/internal/domain"
)

type fakeDependencies struct {
	movies        []domain.Movie
	result        domain.LoadResult
	last          domain.Movie
	ids           []int64
	cached        []domain.Movie
	cacheFound    bool
	repositoryErr error
	indexErr      error
	cacheGetErr   error
	cacheSetErr   error
	replaced      map[string][]int64
	setQuery      string
	setMovies     []domain.Movie
}

func (f *fakeDependencies) GetMoviesRange(context.Context, int64, int64) (domain.LoadResult, error) {
	return f.result, f.repositoryErr
}
func (f *fakeDependencies) GetMoviesByIDs(context.Context, []int64) ([]domain.Movie, error) {
	return f.movies, f.repositoryErr
}
func (f *fakeDependencies) GetLastMovie(context.Context) (domain.Movie, error) {
	return f.last, f.repositoryErr
}
func (f *fakeDependencies) GetAllMovies(context.Context) ([]domain.Movie, error) {
	return f.movies, f.repositoryErr
}
func (f *fakeDependencies) FindAny(context.Context, []string) ([]int64, error) {
	return f.ids, f.indexErr
}
func (f *fakeDependencies) Get(context.Context, string) ([]domain.Movie, bool, error) {
	return f.cached, f.cacheFound, f.cacheGetErr
}
func (f *fakeDependencies) Set(_ context.Context, query string, movies []domain.Movie) error {
	f.setQuery, f.setMovies = query, movies
	return f.cacheSetErr
}
func (f *fakeDependencies) Replace(_ context.Context, entries map[string][]int64) error {
	f.replaced = entries
	return f.indexErr
}

func TestServiceLoadAndLast(t *testing.T) {
	deps := &fakeDependencies{result: domain.LoadResult{Movies: []domain.Movie{{ID: 1}}}, last: domain.Movie{ID: 3}}
	service := New(deps, deps, deps)

	for _, bounds := range [][2]int64{{0, 1}, {2, 1}, {1, 0}} {
		if _, err := service.LoadMovies(context.Background(), bounds[0], bounds[1]); !errors.Is(err, domain.ErrInvalidRange) {
			t.Fatalf("LoadMovies(%v) error = %v", bounds, err)
		}
	}
	result, err := service.LoadMovies(context.Background(), 1, 1)
	if err != nil || len(result.Movies) != 1 {
		t.Fatalf("LoadMovies() = %#v, %v", result, err)
	}
	last, err := service.GetLastMovie(context.Background())
	if err != nil || last.ID != 3 {
		t.Fatalf("GetLastMovie() = %#v, %v", last, err)
	}
}

func TestSearchMovies(t *testing.T) {
	movie := domain.Movie{ID: 1, Title: "Solaris"}
	tests := []struct {
		name      string
		query     string
		configure func(*fakeDependencies)
		want      []domain.Movie
		wantErr   bool
	}{
		{name: "empty query", query: "  ", wantErr: true},
		{name: "cache hit", query: " SOLARIS ", configure: func(f *fakeDependencies) { f.cached = []domain.Movie{movie}; f.cacheFound = true }, want: []domain.Movie{movie}},
		{name: "cache error", query: "x", configure: func(f *fakeDependencies) { f.cacheGetErr = errors.New("cache") }, wantErr: true},
		{name: "index error", query: "x", configure: func(f *fakeDependencies) { f.indexErr = errors.New("index") }, wantErr: true},
		{name: "empty result", query: "x", want: []domain.Movie{}},
		{name: "database result", query: "x", configure: func(f *fakeDependencies) { f.ids = []int64{1}; f.movies = []domain.Movie{movie} }, want: []domain.Movie{movie}},
		{name: "database error", query: "x", configure: func(f *fakeDependencies) { f.ids = []int64{1}; f.repositoryErr = errors.New("db") }, wantErr: true},
		{name: "cache set error", query: "x", configure: func(f *fakeDependencies) { f.cacheSetErr = errors.New("set") }, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := &fakeDependencies{}
			if tt.configure != nil {
				tt.configure(deps)
			}
			got, err := New(deps, deps, deps).SearchMovies(context.Background(), tt.query)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v", err)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("movies = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestIndexer(t *testing.T) {
	deps := &fakeDependencies{movies: []domain.Movie{
		{ID: 1, Title: "Solaris Solaris", Director: "Andrei Tarkovsky"},
		{ID: 2, Title: "Stalker", Director: "Andrei Tarkovsky"},
	}}
	if err := NewIndexer(deps, deps).Rebuild(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(deps.replaced["solaris"], []int64{1}) || len(deps.replaced["andrei"]) != 2 {
		t.Fatalf("index = %#v", deps.replaced)
	}

	deps.repositoryErr = errors.New("db")
	if err := NewIndexer(deps, deps).Rebuild(context.Background()); err == nil {
		t.Fatal("expected catalog error")
	}
	deps.repositoryErr = nil
	deps.indexErr = errors.New("redis")
	if err := NewIndexer(deps, deps).Rebuild(context.Background()); err == nil {
		t.Fatal("expected index error")
	}

	if got := splitWords("  WALL-E, 2001! "); !reflect.DeepEqual(got, []string{"wall", "e", "2001"}) {
		t.Fatalf("splitWords() = %v", got)
	}
}
