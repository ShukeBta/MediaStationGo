package service

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/ShukeBta/MediaStationGo/internal/config"
	"github.com/ShukeBta/MediaStationGo/internal/model"
	"github.com/ShukeBta/MediaStationGo/internal/repository"
)

func TestAIModelPolicyAfterOverrides(t *testing.T) {
	for _, tc := range []struct {
		name, provider, fileBase, fileModel, dbBase, dbModel, wantModel string
	}{
		{"official default", "openai", "", "", "", "", "gpt-6-luna"},
		{"official full URL", "openai", "https://API.OPENAI.COM:443/v1/chat/completions", "", "", "", "gpt-6-luna"},
		{"official regional URL", "openai", "https://us.api.openai.com/v1", "", "", "", "gpt-6-luna"},
		{"official regional from database", "openai", "", "", "https://eu.api.openai.com/v1", "", "gpt-6-luna"},
		{"regional lookalike", "openai", "https://eu.api.openai.com.example.org/v1", "", "", "", "gpt-4o-mini"},
		{"explicit file model", "openai", "", "gpt-4o-mini", "", "", "gpt-4o-mini"},
		{"explicit database model", "openai", "", "file-model", "", "gpt-4o-mini-2024-07-18", "gpt-4o-mini-2024-07-18"},
		{"file gateway default", "openai", "https://gateway.example/v1", "", "", "", "gpt-4o-mini"},
		{"database gateway default", "openai", "", "", "https://gateway.example/v1", "", "gpt-4o-mini"},
		{"database official replaces gateway", "openai", "https://gateway.example/v1", "", "https://api.openai.com/v1", "", "gpt-6-luna"},
		{"provider default", "deepseek", "", "", "", "", "deepseek-chat"},
		{"explicit compatible provider model", "custom", "https://gateway.example/v1", "gpt-4o-mini", "", "", "gpt-4o-mini"},
		{"other native provider", "ollama", "", "", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{AI: config.AIConfig{Provider: tc.provider, APIBase: tc.fileBase, Model: tc.fileModel}}
			var api *APIConfigService
			if tc.dbBase != "" || tc.dbModel != "" {
				api = NewAPIConfigService(zap.NewNop(), &repository.Container{DB: newServiceTestDB(t, &model.APIConfig{})}, NewCryptoService("test-secret", zap.NewNop()))
				if _, err := api.Update(t.Context(), tc.provider, APIConfigPatch{BaseURL: &tc.dbBase, Model: &tc.dbModel}); err != nil {
					t.Fatal(err)
				}
			}
			if got := NewAIService(cfg, zap.NewNop(), api).Status(t.Context()).Model; got != tc.wantModel {
				t.Errorf("status model = %q; want %q", got, tc.wantModel)
			}
		})
	}
}

func TestAIChatRequestModelPolicy(t *testing.T) {
	for _, tc := range []struct {
		name, base, protocol, model string
		temperature                 bool
	}{
		{"official Luna", "https://api.openai.com/v1", "openai", "gpt-6-luna", false},
		{"official regional Luna", "https://JP.API.OPENAI.COM:443/v1", "openai", "gpt-6-luna", false},
		{"nonstandard port", "https://eu.api.openai.com:9443/v1", "openai", "gpt-6-luna", true},
		{"regional lookalike", "https://eu.api.openai.com.example/v1", "openai", "gpt-6-luna", true},
		{"another official model", "https://api.openai.com/v1", "openai", "gpt-4o-mini", true},
		{"compatible gateway", "https://gateway.example/v1", "openai", "gpt-6-luna", true},
		{"Responses", "https://api.openai.com/v1", "responses", "gpt-6-luna", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ai := NewAIService(&config.Config{AI: config.AIConfig{Enabled: true, Provider: "openai", Protocol: tc.protocol, APIBase: tc.base, APIKey: "test-key", Model: tc.model}}, zap.NewNop(), nil)
			ai.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()
				var payload map[string]any
				if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
					return nil, err
				}
				temp, present := payload["temperature"]
				if payload["model"] != tc.model || present != tc.temperature || (present && temp != 0.4) {
					t.Errorf("unexpected model or sampling options: %#v", payload)
				}
				if tc.protocol == "responses" && (req.URL.Path != "/v1/responses" || payload["store"] != false) {
					t.Errorf("Responses route or storage changed: %s, %#v", req.URL.Path, payload)
				}
				body, err := json.Marshal(aiProtocolTestResponse(tc.protocol, "ok"))
				if err != nil {
					return nil, err
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
			})
			got, err := ai.Chat(t.Context(), []ChatTurn{{Role: "user", Content: "first"}, {Role: "assistant", Content: "previous"}, {Role: "user", Content: "next"}})
			if err != nil || got != "ok" {
				t.Fatalf("chat = %q, %v", got, err)
			}
		})
	}
}

func TestAIFileDefaultsAndEnvOverride(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("MEDIASTATION_AI_MODEL", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ai := NewAIService(cfg, zap.NewNop(), nil)
	if got := ai.Status(t.Context()); got.Enabled || got.Model != "gpt-6-luna" {
		t.Fatalf("fresh status = %#v", got)
	}
	if err := os.WriteFile("config.yaml", []byte("ai:\n  model: gpt-4o-mini\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := NewAIService(cfg, zap.NewNop(), nil).Status(t.Context()).Model; got != "gpt-4o-mini" {
		t.Errorf("explicit YAML model = %q", got)
	}
	// Confirm the empty Viper default still registers the environment override.
	t.Setenv("MEDIASTATION_AI_MODEL", "my-model")
	cfg, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := NewAIService(cfg, zap.NewNop(), nil).Status(t.Context()).Model; got != "my-model" {
		t.Errorf("environment model = %q", got)
	}
}

func TestAISearchAndRecommendWithOfficialDefault(t *testing.T) {
	ai := NewAIService(&config.Config{AI: config.AIConfig{Enabled: true, APIKey: "test-key"}}, zap.NewNop(), nil)
	calls := 0
	ai.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		defer req.Body.Close()
		calls++
		var payload map[string]any
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			return nil, err
		}
		if req.URL.String() != "https://api.openai.com/v1/chat/completions" || payload["model"] != "gpt-6-luna" {
			t.Errorf("wrong default request: url=%s model=%v", req.URL, payload["model"])
		}
		if _, present := payload["temperature"]; present {
			t.Error("unexpected temperature")
		}
		answer := "Arrival, Contact"
		if calls == 1 {
			answer = `{"query":"Arrival","year":2016}`
		}
		body, err := json.Marshal(aiProtocolTestResponse("openai", answer))
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
	})
	intent, err := ai.SmartSearch(t.Context(), "space film")
	if err != nil || intent.Query != "Arrival" || intent.Year != 2016 {
		t.Fatalf("search = %#v, %v", intent, err)
	}
	titles, err := ai.Recommend(t.Context(), []string{"Interstellar"}, 2)
	if err != nil || !reflect.DeepEqual(titles, []string{"Arrival", "Contact"}) || calls != 2 {
		t.Fatalf("recommend = %#v, %v; calls=%d", titles, err, calls)
	}
}
