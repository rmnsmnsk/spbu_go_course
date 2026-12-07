package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"movie-service/internal/domain"
)

type fakeMovieStand struct {
	last      domain.Movie
	lastErr   error
	result    domain.LoadResult
	getErr    error
	requested []int64
}

func (s *fakeMovieStand) GetLastMovie(context.Context) (domain.Movie, error) {
	return s.last, s.lastErr
}

func (s *fakeMovieStand) GetMovies(_ context.Context, ids []int64) (domain.LoadResult, error) {
	s.requested = slices.Clone(ids)
	return s.result, s.getErr
}

type fakeMovieStorage struct {
	saved   []domain.Movie
	saveErr error
}

func (s *fakeMovieStorage) SaveMovie(_ context.Context, movie domain.Movie) error {
	s.saved = append(s.saved, movie)
	return s.saveErr
}

func TestMovieIDsThrough(t *testing.T) {
	if got := movieIDsThrough(3); !slices.Equal(got, []int64{1, 2, 3}) {
		t.Fatalf("movieIDsThrough() = %v", got)
	}
}

func TestSynchronizerRefreshesAllMovies(t *testing.T) {
	genre := "Drama"
	stand := &fakeMovieStand{
		last: domain.Movie{ID: 2},
		result: domain.LoadResult{Movies: []domain.Movie{
			{ID: 1, Title: "one", Genre: &genre},
			{ID: 2, Title: "two"},
		}},
	}
	storage := &fakeMovieStorage{}

	if err := NewSynchronizer(stand, storage).Sync(context.Background()); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if !slices.Equal(stand.requested, []int64{1, 2}) {
		t.Fatalf("requested = %v", stand.requested)
	}
	if len(storage.saved) != 2 || storage.saved[0].Genre == nil {
		t.Fatalf("saved = %#v", storage.saved)
	}
}

func TestSynchronizerErrors(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		stand   *fakeMovieStand
		storage *fakeMovieStorage
		wantErr bool
	}{
		{name: "empty stand", stand: &fakeMovieStand{lastErr: domain.ErrNoMovies}, storage: &fakeMovieStorage{}},
		{name: "last movie failure", stand: &fakeMovieStand{lastErr: boom}, storage: &fakeMovieStorage{}, wantErr: true},
		{name: "load failure", stand: &fakeMovieStand{last: domain.Movie{ID: 1}, getErr: boom}, storage: &fakeMovieStorage{}, wantErr: true},
		{name: "individual and save errors", stand: &fakeMovieStand{
			last: domain.Movie{ID: 2},
			result: domain.LoadResult{
				Movies: []domain.Movie{{ID: 1}},
				Errors: []domain.LoadError{{ID: 2, Message: "not found"}},
			},
		}, storage: &fakeMovieStorage{saveErr: boom}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewSynchronizer(tt.stand, tt.storage).Sync(context.Background())
			if (err != nil) != tt.wantErr {
				t.Fatalf("Sync() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
