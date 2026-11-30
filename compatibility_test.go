package umanagedagents_test

import (
	"context"
	"encoding/json"
	agents "github.com/score2021/umanaged-agents-go"
	generated "github.com/score2021/umanaged-agents-go/generated"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

func TestLegacyImportClientAndGeneratedMethods(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.Header.Get("x-api-key") != "fixture-only" {
			t.Errorf("unexpected request: %s auth=%t", r.URL.Path, r.Header.Get("x-api-key") == "fixture-only")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[]}`))
	}))
	defer s.Close()
	c, e := agents.NewClient(s.URL, "fixture-only")
	if e != nil {
		t.Fatal(e)
	}
	_, _, e = c.API.ModelsAPI.ListModels(c.Context(context.Background())).Execute()
	if e != nil {
		t.Fatal(e)
	}
	var api *agents.APIClient = c.API
	var same *generated.APIClient = api
	if same != api {
		t.Fatal("API type identity changed")
	}
}

func TestLegacyContextKeyReassignmentStillAuthenticates(t *testing.T) {
	original := agents.ContextAPIKeys
	defer func() { agents.ContextAPIKeys = original }()
	agents.ContextAPIKeys = "custom-legacy-key"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "changed-key" {
			t.Error("legacy context key was not honored")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[]}`))
	}))
	defer s.Close()
	cfg := agents.NewConfiguration()
	cfg.Servers = agents.ServerConfigurations{{URL: s.URL}}
	api := agents.NewAPIClient(cfg)
	ctx := context.WithValue(context.Background(), agents.ContextAPIKeys, map[string]agents.APIKey{"ApiKey": {Key: "changed-key"}})
	if _, _, e := api.ModelsAPI.ListModels(ctx).Execute(); e != nil {
		t.Fatal(e)
	}
}

func TestLegacyModelConstructorsNullableAndSerialization(t *testing.T) {
	model := agents.NewResponseModelListWithDefaults()
	model.Data = []agents.ResponseModelListDataInner{}
	b, e := json.Marshal(model)
	if e != nil {
		t.Fatal(e)
	}
	var restored agents.ResponseModelList
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	var same *generated.ResponseModelList = model
	if same != model {
		t.Fatal("model type identity changed")
	}
	nullable := agents.NewNullableString(agents.PtrString("hello"))
	if nullable.Get() == nil || *nullable.Get() != "hello" {
		t.Fatal("nullable constructor changed")
	}
	var _ func(context.Context, string, string) (*agents.ResponseTurn, error) = (&agents.Client{}).WaitTurn
}

func TestLegacyJSONMatcherReassignment(t *testing.T) {
	original := agents.JsonCheck
	defer func() { agents.JsonCheck = original }()
	agents.JsonCheck = regexp.MustCompile("application/x-fixture")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-fixture")
		_, _ = w.Write([]byte(`{"object":"list","data":[]}`))
	}))
	defer s.Close()
	c, e := agents.NewClient(s.URL, "fixture")
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = c.API.ModelsAPI.ListModels(c.Context(context.Background())).Execute(); e != nil {
		t.Fatal(e)
	}
}
