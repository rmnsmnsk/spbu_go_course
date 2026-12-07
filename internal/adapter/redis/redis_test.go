package redis

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"

	"movie-service/internal/domain"
)

func testClient(t *testing.T) (*miniredis.Miniredis, *goredis.Client) {
	t.Helper()
	server := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return server, client
}

func TestOpen(t *testing.T) {
	server := miniredis.RunT(t)
	client, err := Open(context.Background(), server.Addr())
	if err != nil {
		t.Fatal(err)
	}
	address := server.Addr()
	_ = client.Close()
	server.Close()
	if _, err := Open(context.Background(), address); err == nil {
		t.Fatal("expected connection error")
	}
}

func TestSearchCache(t *testing.T) {
	server, client := testClient(t)
	cache := NewSearchCache(client)
	ctx := context.Background()

	if movies, found, err := cache.Get(ctx, "missing"); err != nil || found || movies != nil {
		t.Fatalf("cache miss = %#v, %v, %v", movies, found, err)
	}
	genre := "Drama"
	want := []domain.Movie{{ID: 1, Title: "Solaris", Genre: &genre}}
	if err := cache.Set(ctx, "solaris", want); err != nil {
		t.Fatal(err)
	}
	got, found, err := cache.Get(ctx, "solaris")
	if err != nil || !found || len(got) != 1 || got[0].Genre == nil || *got[0].Genre != genre {
		t.Fatalf("cache hit = %#v, %v, %v", got, found, err)
	}

	server.Set(searchCacheKeyPrefix+"empty", "null")
	got, found, err = cache.Get(ctx, "empty")
	if err != nil || !found || got == nil || len(got) != 0 {
		t.Fatalf("nil cache = %#v, %v, %v", got, found, err)
	}
	server.Set(searchCacheKeyPrefix+"broken", "{")
	if _, _, err := cache.Get(ctx, "broken"); err == nil {
		t.Fatal("expected JSON error")
	}

	if err := clearSearchCache(ctx, client); err != nil {
		t.Fatal(err)
	}
	if server.Exists(searchCacheKeyPrefix + "solaris") {
		t.Fatal("cache key was not removed")
	}
}

func TestIndex(t *testing.T) {
	server, client := testClient(t)
	ctx := context.Background()
	index := NewIndex(client)
	cache := NewSearchCache(client)

	if err := cache.Set(ctx, "old", []domain.Movie{{ID: 9}}); err != nil {
		t.Fatal(err)
	}
	if err := index.Replace(ctx, map[string][]int64{"solaris": {1}, "tarkovsky": {1, 2}}); err != nil {
		t.Fatal(err)
	}
	if server.Exists(searchCacheKeyPrefix + "old") {
		t.Fatal("index rebuild did not clear search cache")
	}
	ids, err := index.FindAny(ctx, []string{"solaris", "tarkovsky"})
	if err != nil || len(ids) != 2 {
		t.Fatalf("FindAny() = %v, %v", ids, err)
	}
	if ids, err := index.FindAny(ctx, nil); err != nil || len(ids) != 0 {
		t.Fatalf("empty FindAny() = %v, %v", ids, err)
	}
	if err := index.Replace(ctx, map[string][]int64{}); err != nil {
		t.Fatal(err)
	}

	server.SAdd(indexKeyPrefix+"broken", "not-an-id")
	if _, err := index.FindAny(ctx, []string{"broken"}); err == nil {
		t.Fatal("expected invalid ID error")
	}
}

func TestRedisErrors(t *testing.T) {
	_, client := testClient(t)
	cache := NewSearchCache(client)
	index := NewIndex(client)
	_ = client.Close()

	if _, _, err := cache.Get(context.Background(), "x"); err == nil {
		t.Fatal("expected cache read error")
	}
	if err := cache.Set(context.Background(), "x", nil); err == nil {
		t.Fatal("expected cache write error")
	}
	if err := index.Replace(context.Background(), map[string][]int64{"x": {1}}); err == nil {
		t.Fatal("expected index replace error")
	}
	if _, err := index.FindAny(context.Background(), []string{"x"}); err == nil {
		t.Fatal("expected index read error")
	}
}
