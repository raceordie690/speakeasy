package store

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// testStore connects to TEST_DATABASE_URL with a fresh schema, or skips.
func testStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	pool.Close()

	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestMigrateUpDownUp(t *testing.T) {
	s := testStore(t) // Open already migrated up
	ctx := context.Background()

	db := stdlib.OpenDBFromPool(s.Pool)
	defer db.Close()
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, sub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up after down: %v", err)
	}
}

func TestDesignVariationRoundTrip(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	user, err := s.CreateUser(ctx, CreateUserParams{
		Email: "test@example.com", PasswordHash: "x", DisplayName: "Test",
	})
	if err != nil {
		t.Fatal(err)
	}

	drv, err := s.CreateDriver(ctx, CreateDriverParams{
		OwnerID: uuid.NullUUID{UUID: user.ID, Valid: true},
		Name:    "Test Driver", Manufacturer: "TestCo",
		FsHz: 30, Qes: 0.4, Qms: 3, VasL: 100, ReOhm: 6, LeMh: 0.5,
		SdCm2: 200, XmaxMm: 5, Extra: []byte(`{}`),
	})
	if err != nil {
		t.Fatal(err)
	}

	proj, err := s.CreateProject(ctx, CreateProjectParams{
		OwnerID: user.ID, Name: "Test Project",
	})
	if err != nil {
		t.Fatal(err)
	}

	box := json.RawMessage(`{"type":"sealed","schema_version":1,"vb_l":40}`)
	design, err := s.CreateDesign(ctx, CreateDesignParams{
		ID: proj.ID, OwnerID: user.ID, Name: "Sealed 40L", DriverID: drv.ID, Box: box,
	})
	if err != nil {
		t.Fatal(err)
	}

	driverSnap, _ := json.Marshal(map[string]any{"fs_hz": 30.0, "qes": 0.4})
	variation, err := s.CreateVariation(ctx, CreateVariationParams{
		ID: design.ID, OwnerID: user.ID, Label: "v1",
		DriverSnapshot: driverSnap, BoxSnapshot: box,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Mutating the working design must not touch the saved variation.
	newBox := json.RawMessage(`{"type":"sealed","schema_version":1,"vb_l":25}`)
	if _, err := s.UpdateDesign(ctx, UpdateDesignParams{
		ID: design.ID, OwnerID: user.ID, Name: design.Name, DriverID: drv.ID, Box: newBox,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetVariation(ctx, GetVariationParams{ID: variation.ID, OwnerID: user.ID})
	if err != nil {
		t.Fatal(err)
	}
	var snap struct {
		VbL float64 `json:"vb_l"`
	}
	if err := json.Unmarshal(got.BoxSnapshot, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.VbL != 40 {
		t.Errorf("variation snapshot Vb = %g, want 40 (snapshots must be immutable)", snap.VbL)
	}

	// Ownership isolation: another user must not see the variation.
	other, err := s.CreateUser(ctx, CreateUserParams{
		Email: "other@example.com", PasswordHash: "x", DisplayName: "Other",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetVariation(ctx, GetVariationParams{ID: variation.ID, OwnerID: other.ID}); err == nil {
		t.Error("expected no rows for another user's variation")
	}
}
