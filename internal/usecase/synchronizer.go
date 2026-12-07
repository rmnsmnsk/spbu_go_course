package usecase

import (
	"context"
	"errors"
	"fmt"

	"movie-service/internal/domain"
)

type MovieStand interface {
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	GetMovies(ctx context.Context, ids []int64) (domain.LoadResult, error)
}

type MovieStorage interface {
	SaveMovie(ctx context.Context, movie domain.Movie) error
}

type Synchronizer struct {
	stand   MovieStand
	storage MovieStorage
}

func NewSynchronizer(stand MovieStand, storage MovieStorage) *Synchronizer {
	return &Synchronizer{stand: stand, storage: storage}
}

func (s *Synchronizer) Sync(ctx context.Context) error {
	last, err := s.stand.GetLastMovie(ctx)
	if errors.Is(err, domain.ErrNoMovies) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find last movie on stand: %w", err)
	}

	ids := movieIDsThrough(last.ID)

	result, err := s.stand.GetMovies(ctx, ids)
	if err != nil {
		return fmt.Errorf("load movies: %w", err)
	}

	syncErrors := make([]error, 0, len(result.Errors))
	for _, loadErr := range result.Errors {
		syncErrors = append(syncErrors, fmt.Errorf("load movie %d: %s", loadErr.ID, loadErr.Message))
	}
	for _, movie := range result.Movies {
		if err := s.storage.SaveMovie(ctx, movie); err != nil {
			syncErrors = append(syncErrors, err)
		}
	}

	return errors.Join(syncErrors...)
}

func movieIDsThrough(lastID int64) []int64 {
	ids := make([]int64, 0, lastID)
	for id := int64(1); ; id++ {
		ids = append(ids, id)
		if id == lastID {
			break
		}
	}
	return ids
}
