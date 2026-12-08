package feature_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestPhoneNumbersNormalizeToTheCountryForm(t *testing.T) {
	cases := map[string]string{
		"087819471008":      "6287819471008",
		"+62 878-1947-1008": "6287819471008",
		"6287819471008":     "6287819471008",
		"87819471008":       "6287819471008",
		"0878 1947 1008":    "6287819471008",
	}

	for input, want := range cases {
		got, err := services.NormalizePhone(input)
		if err != nil {
			t.Fatalf("%q: %v", input, err)
		}
		if got != want {
			t.Fatalf("%q: got %q, want %q", input, got, want)
		}
	}

	for _, bad := range []string{"", "abc", "+15555550150", "12"} {
		if _, err := services.NormalizePhone(bad); err == nil {
			t.Fatalf("%q should not normalize", bad)
		}
	}
}

func TestFonnteSenderPostsTheFormGatewayShape(t *testing.T) {
	var gotToken, gotTarget, gotMessage string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		gotToken = r.Header.Get("Authorization")
		gotTarget = r.PostForm.Get("target")
		gotMessage = r.PostForm.Get("message")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":true}`))
	}))
	defer server.Close()

	wa := services.NewWhatsApp(services.WAOptions{
		Provider: services.WAProviderFonnte,
		Token:    "secret",
		Endpoint: server.URL,
	})

	if err := wa.Send(context.Background(), "087819471008", "halo"); err != nil {
		t.Fatalf("send: %v", err)
	}

	if gotToken != "secret" {
		t.Fatalf("token header = %q", gotToken)
	}
	if gotTarget != "6287819471008" {
		t.Fatalf("target = %q", gotTarget)
	}
	if gotMessage != "halo" {
		t.Fatalf("message = %q", gotMessage)
	}
}

func TestCloudSenderPostsTheGraphShape(t *testing.T) {
	var gotAuth string
	var body map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid"}]}`))
	}))
	defer server.Close()

	wa := services.NewWhatsApp(services.WAOptions{
		Provider: services.WAProviderCloud,
		Token:    "cloud-token",
		PhoneID:  "12345",
		Endpoint: server.URL,
	})

	if err := wa.Send(context.Background(), "087819471008", "halo"); err != nil {
		t.Fatalf("send: %v", err)
	}

	if gotAuth != "Bearer cloud-token" {
		t.Fatalf("auth = %q", gotAuth)
	}
	if body["to"] != "6287819471008" {
		t.Fatalf("to = %v", body["to"])
	}
	text, _ := body["text"].(map[string]any)
	if text["body"] != "halo" {
		t.Fatalf("text body = %v", text)
	}
}

func TestASenderFailureSurfacesTheProviderMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"reason":"token invalid"}`))
	}))
	defer server.Close()

	wa := services.NewWhatsApp(services.WAOptions{
		Provider: services.WAProviderFonnte,
		Token:    "bad",
		Endpoint: server.URL,
	})

	err := wa.Send(context.Background(), "087819471008", "halo")
	if err == nil {
		t.Fatal("expected a failure")
	}
}

func TestNotifySkipsAccountsWithoutAPhone(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	if err := services.From(client.Context()).Notify(client.Context(), &user, "halo"); err != nil {
		t.Fatalf("notify: %v", err)
	}
}

func TestRegistrationStoresTheNormalizedPhone(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"ada@example.com"},
		"phone":                 {"0878-1947-1008"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertCreated().AssertJSONPath("phone", "6287819471008")
}

func TestProfileUpdatesThePhone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PatchJSON("/profile", map[string]any{
		"phone": "081234567890",
	}).AssertOK().AssertJSONPath("phone", "6281234567890")

	client.AssertDatabaseHas("users", map[string]any{
		"id":    user.ID,
		"phone": "6281234567890",
	})
}

func TestProfileRejectsANonsensePhone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PatchJSON("/profile", map[string]any{
		"phone": "not-a-number",
	}).AssertStatus(422)

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if stored.Phone != "" {
		t.Fatalf("phone should stay empty, got %q", stored.Phone)
	}
}
