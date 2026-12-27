package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/toboshii/hajimari/internal/config"
	"github.com/toboshii/hajimari/internal/log"
	"github.com/toboshii/hajimari/internal/services"
	"github.com/toboshii/hajimari/internal/stores"
)

func testRouter() chi.Router {
	config.SetDefaults()
	service := services.NewStartpageService(stores.NewMemoryStore(), log.New())
	router := chi.NewRouter()
	router.Mount("/startpage", NewStartpageResource(service).StartpageRoutes())
	return router
}

func authedRequest(method, target string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	r.Header.Set("Remote-User", "boris")
	r.Header.Set("Remote-Name", "Boris Pruessmann")
	r.Header.Set("Remote-Email", "boris@example.com")
	r.Header.Set("Remote-Groups", "admins, family")
	return r
}

func get(t *testing.T, router chi.Router, r *http.Request) map[string]interface{} {
	t.Helper()
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, body %s", r.URL, w.Code, w.Body)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("GET %s: invalid JSON: %v", r.URL, err)
	}
	return body
}

func TestAnonymousRequestHasNoUser(t *testing.T) {
	body := get(t, testRouter(), httptest.NewRequest("GET", "/startpage/", nil))
	if _, ok := body["user"]; ok {
		t.Errorf("expected no user in response, got %v", body["user"])
	}
}

func TestAuthenticatedRequestYieldsUser(t *testing.T) {
	body := get(t, testRouter(), authedRequest("GET", "/startpage/"))
	user, ok := body["user"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected user in response, got %v", body["user"])
	}
	if user["username"] != "boris" {
		t.Errorf("username: got %v", user["username"])
	}
	if user["displayName"] != "Boris Pruessmann" {
		t.Errorf("displayName: got %v", user["displayName"])
	}
	if user["email"] != "boris@example.com" {
		t.Errorf("email: got %v", user["email"])
	}
	groups, ok := user["groups"].([]interface{})
	if !ok || len(groups) != 2 || groups[0] != "admins" || groups[1] != "family" {
		t.Errorf("groups: got %v", user["groups"])
	}
}

func TestEmptyGroupsHeaderYieldsEmptyList(t *testing.T) {
	r := authedRequest("GET", "/startpage/")
	r.Header.Del("Remote-Groups")
	body := get(t, testRouter(), r)
	user := body["user"].(map[string]interface{})
	groups, ok := user["groups"].([]interface{})
	if !ok || len(groups) != 0 {
		t.Errorf("expected empty groups list, got %v", user["groups"])
	}
}

func TestFirstSavedStartpageBecomesUserDefault(t *testing.T) {
	router := testRouter()

	r := authedRequest("POST", "/startpage/")
	r.Body = io.NopCloser(strings.NewReader(`{"name": "Boris' Page"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST: status %d, body %s", w.Code, w.Body)
	}
	var created map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("POST: invalid JSON: %v", err)
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("POST: no id in response %v", created)
	}

	body := get(t, router, authedRequest("GET", "/startpage/"))
	if body["id"] != id {
		t.Errorf("expected mapped startpage %s at root, got %v", id, body["id"])
	}
	if body["name"] != "Boris' Page" {
		t.Errorf("expected saved startpage name, got %v", body["name"])
	}
}

func TestAnonymousRootStillServesDefaultStartpage(t *testing.T) {
	body := get(t, testRouter(), httptest.NewRequest("GET", "/startpage/", nil))
	if id, ok := body["id"]; ok && id != "" {
		t.Errorf("expected default startpage without id, got %v", id)
	}
}
