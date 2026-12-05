package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRapidMLXPreset(t *testing.T) {
	pr := Preset("rapid-mlx")
	if pr == nil {
		t.Fatal("no rapid-mlx preset")
	}
	if pr.Kind != KindLocal || !pr.NoKey || pr.KeysURL != "" {
		t.Fatalf("kind/noKey/keysURL: %q %v %q", pr.Kind, pr.NoKey, pr.KeysURL)
	}
	if pr.Chat != "http://localhost:8000/v1" || pr.Anthropic != "http://localhost:8000" || pr.Responses != "" || pr.Decide != "" {
		t.Fatalf("endpoints: chat %q anthropic %q responses %q decide %q", pr.Chat, pr.Anthropic, pr.Responses, pr.Decide)
	}
	p, err := FromPreset("rapid-mlx")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "rapid-mlx" || p.Preset != "rapid-mlx" || p.Icon != "rapid-mlx" || p.Name != "Rapid-MLX" {
		t.Fatalf("from preset: %+v", p)
	}
}

func TestRapidMLXModels(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"object":"list","data":[` +
			`{"id":"mlx-community/Qwen3.5-4B-MLX-4bit","object":"model","owned_by":"rapid-mlx","context_window":262144,"max_model_len":262144}` +
			`]}`))
	}))
	defer srv.Close()
	p, err := FromPreset("rapid-mlx")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.AtAddress(srv.URL); err != nil {
		t.Fatal(err)
	}
	models, err := p.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != "mlx-community/Qwen3.5-4B-MLX-4bit" {
		t.Fatalf("models: %+v", models)
	}
}
