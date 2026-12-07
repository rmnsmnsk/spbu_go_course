package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"movie-service/internal/domain"
)

var movieColumns = []string{
	"id", "title", "year", "director", "genre", "duration_minutes",
	"wikidata_id", "poster_image_url", "ratings",
}

func newMockRepository(t *testing.T) (*Repository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewRepository(db), mock
}

func movieRow(id int64, title string) *sqlmock.Rows {
	return sqlmock.NewRows(movieColumns).AddRow(
		id, title, int32(1972), "Andrei Tarkovsky", "Drama", int32(167),
		"Q1", "https://example.com/poster.jpg", 8.1,
	)
}

func TestRepositorySaveAndRead(t *testing.T) {
	repository, mock := newMockRepository(t)
	ctx := context.Background()
	genre, wikidata, poster := "Drama", "Q1", "https://example.com/poster.jpg"
	duration := int32(167)
	rating := 8.1
	movie := domain.Movie{
		ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
		Genre: &genre, DurationMinutes: &duration, WikidataID: &wikidata, PosterImageURL: &poster, Ratings: &rating,
	}
	mock.ExpectExec("INSERT INTO movies").WithArgs(
		movie.ID, movie.Title, movie.Year, movie.Director, movie.Genre,
		movie.DurationMinutes, movie.WikidataID, movie.PosterImageURL, movie.Ratings,
	).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.SaveMovie(ctx, movie); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery("SELECT id, title").WithArgs(int64(1)).WillReturnRows(movieRow(1, "Solaris"))
	got, err := repository.GetMovie(ctx, 1)
	if err != nil || got.Genre == nil || *got.Genre != genre || got.Ratings == nil {
		t.Fatalf("GetMovie() = %#v, %v", got, err)
	}

	mock.ExpectQuery("SELECT id, title").WillReturnRows(
		sqlmock.NewRows(movieColumns).
			AddRow(1, "Solaris", int32(1972), "Tarkovsky", nil, nil, nil, nil, nil).
			AddRow(2, "Stalker", int32(1979), "Tarkovsky", nil, nil, nil, nil, nil),
	)
	all, err := repository.GetAllMovies(ctx)
	if err != nil || len(all) != 2 || all[0].Genre != nil {
		t.Fatalf("GetAllMovies() = %#v, %v", all, err)
	}

	if empty, err := repository.GetMoviesByIDs(ctx, nil); err != nil || len(empty) != 0 {
		t.Fatalf("empty GetMoviesByIDs() = %#v, %v", empty, err)
	}
	mock.ExpectQuery("WHERE id IN").WithArgs(int64(1), int64(2)).WillReturnRows(movieRow(1, "Solaris"))
	byIDs, err := repository.GetMoviesByIDs(ctx, []int64{1, 2})
	if err != nil || len(byIDs) != 1 {
		t.Fatalf("GetMoviesByIDs() = %#v, %v", byIDs, err)
	}

	mock.ExpectQuery("WHERE id BETWEEN").WithArgs(int64(1), int64(3)).WillReturnRows(
		sqlmock.NewRows(movieColumns).
			AddRow(1, "Solaris", int32(1972), "Tarkovsky", nil, nil, nil, nil, nil).
			AddRow(3, "Mirror", int32(1975), "Tarkovsky", nil, nil, nil, nil, nil),
	)
	rangeResult, err := repository.GetMoviesRange(ctx, 1, 3)
	if err != nil || len(rangeResult.Movies) != 2 || len(rangeResult.Errors) != 1 || rangeResult.Errors[0].ID != 2 {
		t.Fatalf("GetMoviesRange() = %#v, %v", rangeResult, err)
	}

	mock.ExpectQuery("ORDER BY id DESC").WillReturnRows(movieRow(3, "Mirror"))
	last, err := repository.GetLastMovie(ctx)
	if err != nil || last.ID != 3 {
		t.Fatalf("GetLastMovie() = %#v, %v", last, err)
	}

	mock.ExpectQuery("SELECT id").WithArgs(int64(3)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(3))
	ids, err := repository.GetMovieIDs(ctx, 3)
	if err != nil || len(ids) != 2 {
		t.Fatalf("GetMovieIDs() = %v, %v", ids, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRepositoryValidationAndErrors(t *testing.T) {
	repository, mock := newMockRepository(t)
	ctx := context.Background()
	boom := errors.New("database failure")

	if _, err := repository.GetMoviesRange(ctx, 2, 1); !errors.Is(err, domain.ErrInvalidRange) {
		t.Fatalf("range error = %v", err)
	}
	if _, err := repository.GetMovieIDs(ctx, 0); !errors.Is(err, domain.ErrInvalidRange) {
		t.Fatalf("IDs error = %v", err)
	}

	mock.ExpectExec("INSERT INTO movies").WillReturnError(boom)
	if err := repository.SaveMovie(ctx, domain.Movie{ID: 1}); err == nil {
		t.Fatal("expected save error")
	}
	mock.ExpectQuery("SELECT id, title").WithArgs(int64(1)).WillReturnError(sql.ErrNoRows)
	if _, err := repository.GetMovie(ctx, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetMovie() error = %v", err)
	}
	mock.ExpectQuery("SELECT id, title").WithArgs(int64(2)).WillReturnError(boom)
	if _, err := repository.GetMovie(ctx, 2); err == nil {
		t.Fatal("expected get error")
	}
	mock.ExpectQuery("SELECT id, title").WillReturnError(boom)
	if _, err := repository.GetAllMovies(ctx); err == nil {
		t.Fatal("expected get all error")
	}
	mock.ExpectQuery("WHERE id IN").WithArgs(int64(1)).WillReturnError(boom)
	if _, err := repository.GetMoviesByIDs(ctx, []int64{1}); err == nil {
		t.Fatal("expected get by IDs error")
	}
	mock.ExpectQuery("WHERE id BETWEEN").WithArgs(int64(1), int64(2)).WillReturnError(boom)
	if _, err := repository.GetMoviesRange(ctx, 1, 2); err == nil {
		t.Fatal("expected range query error")
	}
	mock.ExpectQuery("ORDER BY id DESC").WillReturnError(sql.ErrNoRows)
	if _, err := repository.GetLastMovie(ctx); !errors.Is(err, domain.ErrNoMovies) {
		t.Fatalf("last error = %v", err)
	}
	mock.ExpectQuery("ORDER BY id DESC").WillReturnError(boom)
	if _, err := repository.GetLastMovie(ctx); err == nil {
		t.Fatal("expected last database error")
	}
	mock.ExpectQuery("SELECT id").WithArgs(int64(2)).WillReturnError(boom)
	if _, err := repository.GetMovieIDs(ctx, 2); err == nil {
		t.Fatal("expected IDs query error")
	}
}

func TestRepositoryRowErrors(t *testing.T) {
	repository, mock := newMockRepository(t)
	ctx := context.Background()
	badRows := sqlmock.NewRows(movieColumns).AddRow("bad-id", "x", 2000, "x", nil, nil, nil, nil, nil)
	mock.ExpectQuery("SELECT id, title").WillReturnRows(badRows)
	if _, err := repository.GetAllMovies(ctx); err == nil {
		t.Fatal("expected scan error")
	}

	rowErr := errors.New("row failure")
	mock.ExpectQuery("SELECT id, title").WillReturnRows(sqlmock.NewRows(movieColumns).
		AddRow(1, "x", 2000, "x", nil, nil, nil, nil, nil).RowError(0, rowErr))
	if _, err := repository.GetAllMovies(ctx); err == nil {
		t.Fatal("expected rows error")
	}
}
