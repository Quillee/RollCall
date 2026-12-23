package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"rollc/internal/domain"
)

func ptr[T any](v T) *T { return &v }

func fullMetadata(name string) domain.Game {
	return domain.Game{
		Name:                  name,
		YearPublished:         ptr(1995),
		ImageURL:              ptr("https://example.com/full.jpg"),
		ThumbnailURL:          ptr("https://example.com/thumb.jpg"),
		MinPlayers:            ptr(3),
		MaxPlayers:            ptr(4),
		MinPlayingTimeMinutes: ptr(60),
		MaxPlayingTimeMinutes: ptr(120),
		Weight:                ptr(2.29),
		Description:           ptr("Trade, build, settle."),
		BGGSyncedAt:           ptr(time.Date(2026, 12, 1, 18, 30, 0, 0, time.UTC)),
	}
}

func importedGame(bggID int64, name string) domain.Game {
	g := fullMetadata(name)
	g.BGGID = &bggID
	return g
}

// metadataJSON renders the caller-supplied fields, leaving out what the store generates.
func metadataJSON(t *testing.T, g domain.Game) string {
	t.Helper()
	g.PublicID, g.CreatedAt, g.UpdatedAt = "", time.Time{}, time.Time{}
	if g.BGGSyncedAt != nil {
		g.BGGSyncedAt = ptr(g.BGGSyncedAt.UTC())
	}
	out, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func wantSameMetadata(t *testing.T, got, want domain.Game) {
	t.Helper()
	if g, w := metadataJSON(t, got), metadataJSON(t, want); g != w {
		t.Errorf("metadata:\n got %s\nwant %s", g, w)
	}
}

func wantRecent(t *testing.T, field string, value time.Time) {
	t.Helper()
	if age := time.Since(value); age < -time.Minute || age > time.Minute {
		t.Errorf("%s = %v, want about now", field, value)
	}
}

func mustCreate(t *testing.T, s *Store, g domain.Game) domain.Game {
	t.Helper()
	stored, err := s.CreateGame(context.Background(), g)
	if err != nil {
		t.Fatalf("CreateGame(%q): %v", g.Name, err)
	}
	return stored
}

func mustUpsert(t *testing.T, s *Store, g domain.Game) domain.Game {
	t.Helper()
	stored, err := s.UpsertGameByBGGID(context.Background(), g)
	if err != nil {
		t.Fatalf("UpsertGameByBGGID(%q): %v", g.Name, err)
	}
	return stored
}

func wantGameCount(t *testing.T, s *Store, want int) {
	t.Helper()
	var got int
	if err := s.db.QueryRow("SELECT count(*) FROM games").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("stored games = %d, want %d", got, want)
	}
}

func TestGetGameReturnsTheStoredGame(t *testing.T) {
	s := openTestStore(t)
	want := fullMetadata("Catan")
	created := mustCreate(t, s, want)

	got, err := s.GetGame(context.Background(), created.PublicID)
	if err != nil {
		t.Fatalf("GetGame: %v", err)
	}

	wantSameMetadata(t, got, want)
	if got.ID != created.ID || got.PublicID != created.PublicID {
		t.Errorf("ids = %d, %q, want %d, %q", got.ID, got.PublicID, created.ID, created.PublicID)
	}
}

func TestGetGameLeavesUnknownFieldsNil(t *testing.T) {
	s := openTestStore(t)
	created := mustCreate(t, s, domain.Game{Name: "Homemade"})

	got, err := s.GetGame(context.Background(), created.PublicID)
	if err != nil {
		t.Fatalf("GetGame: %v", err)
	}

	wantSameMetadata(t, got, domain.Game{Name: "Homemade"})
}

func TestGetGameReportsAMissingGame(t *testing.T) {
	s := openTestStore(t)

	_, err := s.GetGame(context.Background(), "00000000-0000-4000-8000-000000000000")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("got error %v, want ErrNotFound", err)
	}
}

func TestCreateGameIgnoresCallerSuppliedIdentity(t *testing.T) {
	s := openTestStore(t)
	longAgo := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)

	got := mustCreate(t, s, domain.Game{
		ID: 999, PublicID: "mine", Name: "Azul", CreatedAt: longAgo, UpdatedAt: longAgo,
	})

	if got.ID == 0 || got.ID == 999 {
		t.Errorf("ID = %d, want one assigned by the database", got.ID)
	}
	if len(got.PublicID) != 36 {
		t.Errorf("PublicID = %q, want a generated UUID", got.PublicID)
	}
	wantRecent(t, "CreatedAt", got.CreatedAt)
	wantRecent(t, "UpdatedAt", got.UpdatedAt)
}

func TestCreateGameAllowsManyGamesWithoutABggID(t *testing.T) {
	s := openTestStore(t)

	first := mustCreate(t, s, domain.Game{Name: "Homemade"})
	second := mustCreate(t, s, domain.Game{Name: "Homemade"})

	if first.ID == second.ID || first.PublicID == second.PublicID {
		t.Errorf("two games share an identity: %+v and %+v", first, second)
	}
	wantGameCount(t, s, 2)
}

func TestWritesRejectABlankName(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	mustCreate(t, s, domain.Game{Name: "Azul"})
	mustUpsert(t, s, importedGame(13, "Catan"))

	if _, err := s.CreateGame(ctx, domain.Game{Name: "   "}); err == nil {
		t.Error("CreateGame accepted a blank name")
	}
	if _, err := s.UpsertGameByBGGID(ctx, importedGame(14, "")); err == nil {
		t.Error("UpsertGameByBGGID accepted an empty name")
	}
	wantGameCount(t, s, 2)
}

func TestUpsertInsertsANewGame(t *testing.T) {
	s := openTestStore(t)
	want := importedGame(13, "Catan")

	got := mustUpsert(t, s, want)

	wantSameMetadata(t, got, want)
	wantRecent(t, "CreatedAt", got.CreatedAt)
	wantGameCount(t, s, 1)
}

func TestUpsertUpdatesAnExistingGame(t *testing.T) {
	s := openTestStore(t)
	first := mustUpsert(t, s, importedGame(13, "Catan"))
	if _, err := s.db.Exec("UPDATE games SET created_at = '2020-01-01T00:00:00Z', updated_at = '2020-01-01T00:00:00Z'"); err != nil {
		t.Fatal(err)
	}

	changed := domain.Game{
		BGGID:                 ptr(int64(13)),
		Name:                  "CATAN",
		YearPublished:         ptr(1996),
		ImageURL:              ptr("https://example.com/new.jpg"),
		ThumbnailURL:          ptr("https://example.com/new-thumb.jpg"),
		MinPlayers:            ptr(2),
		MaxPlayers:            ptr(6),
		MinPlayingTimeMinutes: ptr(45),
		MaxPlayingTimeMinutes: ptr(90),
		Weight:                ptr(2.5),
		Description:           ptr("New edition."),
		BGGSyncedAt:           ptr(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)),
	}
	cleared := domain.Game{BGGID: ptr(int64(13)), Name: "Catan"}

	for _, want := range []domain.Game{changed, cleared} {
		got := mustUpsert(t, s, want)

		wantSameMetadata(t, got, want)
		if got.ID != first.ID || got.PublicID != first.PublicID {
			t.Errorf("identity changed: %d, %q, want %d, %q", got.ID, got.PublicID, first.ID, first.PublicID)
		}
		if got.CreatedAt.UTC().Year() != 2020 {
			t.Errorf("CreatedAt = %v, want the original 2020 value", got.CreatedAt)
		}
		wantRecent(t, "UpdatedAt", got.UpdatedAt)
	}
	wantGameCount(t, s, 1)
}

func TestUpsertRequiresABggID(t *testing.T) {
	s := openTestStore(t)
	mustUpsert(t, s, importedGame(13, "Catan"))

	if _, err := s.UpsertGameByBGGID(context.Background(), domain.Game{Name: "Homemade"}); err == nil {
		t.Error("UpsertGameByBGGID accepted a game without a BGG id")
	}
	wantGameCount(t, s, 1)
}

func TestListGamesOrdersByNameIgnoringCase(t *testing.T) {
	s := openTestStore(t)
	for _, name := range []string{"Catan", "agricola", "Brass"} {
		mustCreate(t, s, domain.Game{Name: name})
	}

	games, err := s.ListGames(context.Background())
	if err != nil {
		t.Fatalf("ListGames: %v", err)
	}

	var names []string
	for _, g := range games {
		names = append(names, g.Name)
	}
	if want := []string{"agricola", "Brass", "Catan"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

func TestListGamesReturnsAnEmptySliceWhenThereAreNone(t *testing.T) {
	s := openTestStore(t)

	games, err := s.ListGames(context.Background())
	if err != nil {
		t.Fatalf("ListGames: %v", err)
	}
	if games == nil || len(games) != 0 {
		t.Errorf("games = %#v, want an empty non-nil slice", games)
	}
}
