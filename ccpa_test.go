package ccpa_test

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-ccpa"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func newApp(t *testing.T, env map[string]string) context.Context {
	t.Helper()
	env["APP_KEY"] = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	env["DATABASE_URL"] = "sqlite::memory:"
	ctx := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{ccpa.New(func(cfg *privacy.Config) {
			cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
				ccpa.Describe(privacy.Field{Column: "email", Anonymize: privacy.Hash}, ccpa.Details{PICategory: ccpa.Identifiers, Purpose: "marketing", Sold: true, Shared: true}),
				ccpa.Describe(privacy.Field{Column: "location"}, ccpa.Details{Category: ccpa.Sensitive, PICategory: ccpa.Geolocation}),
			}}}
		})},
	}, laraveltest.Env(env), laraveltest.RefreshDatabase).Context()
	if err := schema.Create(ctx, "customers", func(t *schema.Blueprint) {
		t.ID()
		t.String("email").Nullable()
		t.String("location").Nullable()
	}); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestInventoryHasCcpaDetails(t *testing.T) {
	rows := privacy.From(newApp(t, map[string]string{})).Inventory()
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0]["pi_category"] != "identifiers" || rows[0]["purpose"] != "marketing" || rows[0]["sold"] != "true" ||
		rows[0]["shared"] != "true" || rows[0]["category"] != "" {
		t.Errorf("email = %v", rows[0])
	}
	if rows[1]["category"] != "sensitive" || rows[1]["pi_category"] != "geolocation" || rows[1]["sold"] != "" {
		t.Errorf("location = %v", rows[1])
	}
}

func anonymized(t *testing.T, env map[string]string) any {
	t.Helper()
	ctx := newApp(t, env)
	id, err := db.Table("customers").InsertGetID(ctx, db.Values{"email": "ana@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := privacy.From(ctx).Anonymize(ctx, "Customer", id); err != nil {
		t.Fatal(err)
	}
	row, err := db.Table("customers").Where("id", "=", id).Pluck[string](ctx, "email")
	if err != nil || len(row) != 1 {
		t.Fatal(row, err)
	}
	return row[0]
}

func TestCcpaHashKey(t *testing.T) {
	if got := anonymized(t, map[string]string{"CCPA_HASH_KEY": "ccpa-key", "PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("ana@example.com", "ccpa-key") {
		t.Errorf("email = %v, want the CCPA_HASH_KEY hash", got)
	}
	if got := anonymized(t, map[string]string{"PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("ana@example.com", "other") {
		t.Errorf("email = %v, want the PRIVACY_HASH_KEY fallback", got)
	}
}

func TestPICategories(t *testing.T) {
	if len(ccpa.PICategories) != 11 {
		t.Errorf("categories = %d", len(ccpa.PICategories))
	}
	if c, ok := ccpa.ParsePICategory("internet_activity"); !ok || c != ccpa.InternetActivity {
		t.Error("parse")
	}
	if _, ok := ccpa.ParsePICategory("nope"); ok {
		t.Error("parse unknown")
	}
}
