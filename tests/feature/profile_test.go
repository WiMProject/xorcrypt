package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProfileStoresEncoderDefaults(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PatchJSON("/profile", map[string]any{
		"name":              "Ada",
		"headline":          "ships Lua for a living",
		"default_profile":   "max",
		"default_layers":    9,
		"default_watermark": "order-991",
		"default_bind":      "tostring(game.PlaceId)",
		"reduce_motion":     true,
	}).AssertOK()

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}

	if stored.Headline != "ships Lua for a living" {
		t.Fatalf("headline not stored, got %q", stored.Headline)
	}
	if stored.DefaultProfile != "max" {
		t.Fatalf("profile not stored, got %q", stored.DefaultProfile)
	}
	if stored.DefaultLayers != 9 {
		t.Fatalf("layers not stored, got %d", stored.DefaultLayers)
	}
	if stored.DefaultWatermark != "order-991" || stored.DefaultBind != "tostring(game.PlaceId)" {
		t.Fatalf("defaults not stored: %+v", stored)
	}
	if !stored.ReduceMotion {
		t.Fatal("reduce_motion not stored")
	}
}

func TestProfileClampsTheLayerDefault(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PatchJSON("/profile", map[string]any{
		"default_layers": 99,
	}).AssertOK()

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if stored.DefaultLayers != 12 {
		t.Fatalf("expected the dial to cap at 12, got %d", stored.DefaultLayers)
	}
}

func TestEncodeHonoursTheLayerDial(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	shallow := client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":    "shallow",
		"source":  sampleScript,
		"profile": "standard",
		"layers":  2,
	}).AssertCreated()
	shallow.AssertJSONPath("stats.layers", 2)

	deep := client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":    "deep",
		"source":  sampleScript,
		"profile": "standard",
		"layers":  12,
	}).AssertCreated()
	deep.AssertJSONPath("stats.layers", 8)
}

func TestPasswordRotationChecksTheCurrentSecret(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"ada@example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertCreated()

	client.PatchJSON("/profile/password", map[string]any{
		"current_password": "wrong-horse",
		"password":         "another-secret",
	}).AssertStatus(422)

	client.PatchJSON("/profile/password", map[string]any{
		"current_password": "correct-horse",
		"password":         "short",
	}).AssertStatus(422)

	client.PatchJSON("/profile/password", map[string]any{
		"current_password": "correct-horse",
		"password":         "another-secret",
	}).AssertOK()

	client.Post("/logout", nil).AssertStatus(204)
	client.Post("/login", url.Values{
		"email":    {"ada@example.com"},
		"password": {"another-secret"},
	}).AssertOK()
}
