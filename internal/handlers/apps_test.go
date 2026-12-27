package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/toboshii/hajimari/internal/config"
	"github.com/toboshii/hajimari/internal/models"
)

type fakeAppService struct {
	apps []models.AppGroup
}

func (f fakeAppService) GetCachedKubeApps() []models.AppGroup { return f.apps }

func appRouter(apps []models.AppGroup) chi.Router {
	config.SetDefaults()
	router := chi.NewRouter()
	router.Mount("/apps", NewAppResource(fakeAppService{apps: apps}).AppRoutes())
	return router
}

func sampleApps() []models.AppGroup {
	return []models.AppGroup{
		{
			Group: "Admin",
			Apps: []models.App{
				{Name: "ArgoCD", Audience: []string{"argocd_admins"}},
				{Name: "Longhorn", Audience: []string{"longhorn-admins"}},
				{Name: "Grafana", Audience: []string{"argocd_admins", "longhorn-admins"}},
			},
		},
		{
			Group: "Media",
			Apps: []models.App{
				{Name: "Jellyfin"},
			},
		},
		{
			Group: "Hidden",
			Apps: []models.App{
				{Name: "Vault", Audience: []string{"vault-admins"}},
			},
		},
	}
}

func requestApps(t *testing.T, router chi.Router, r *http.Request) map[string][]string {
	t.Helper()
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /apps: status %d, body %s", w.Code, w.Body)
	}
	var groups []models.AppGroup
	if err := json.Unmarshal(w.Body.Bytes(), &groups); err != nil {
		t.Fatalf("invalid JSON: %v (body %s)", err, w.Body)
	}
	byGroup := map[string][]string{}
	for _, g := range groups {
		for _, app := range g.Apps {
			byGroup[g.Group] = append(byGroup[g.Group], app.Name)
		}
	}
	return byGroup
}

func has(groupApps map[string][]string, group, app string) bool {
	for _, name := range groupApps[group] {
		if name == app {
			return true
		}
	}
	return false
}

func TestAnonymousSeesOnlyPublicApps(t *testing.T) {
	apps := requestApps(t, appRouter(sampleApps()), httptest.NewRequest(http.MethodGet, "/apps/", nil))
	if !has(apps, "Media", "Jellyfin") {
		t.Errorf("expected public app visible, got %v", apps)
	}
	if len(apps) != 1 || len(apps["Media"]) != 1 {
		t.Errorf("expected only the public group, got %v", apps)
	}
}

func TestGroupMemberSeesOwnAndPublicApps(t *testing.T) {
	router := appRouter(sampleApps())
	r := httptest.NewRequest(http.MethodGet, "/apps/", nil)
	r.Header.Set("Remote-User", "boris")
	r.Header.Set("Remote-Groups", "argocd_admins, longhorn-admins")

	apps := requestApps(t, router, r)
	for _, app := range []string{"ArgoCD", "Longhorn", "Grafana"} {
		if !has(apps, "Admin", app) {
			t.Errorf("expected %s visible, got %v", app, apps)
		}
	}
	if !has(apps, "Media", "Jellyfin") {
		t.Errorf("expected public app visible, got %v", apps)
	}
	if _, ok := apps["Hidden"]; ok {
		t.Errorf("expected group without visible apps to be dropped, got %v", apps)
	}
}

func TestAppWithMultipleGroupsVisibleViaEither(t *testing.T) {
	router := appRouter(sampleApps())
	r := httptest.NewRequest(http.MethodGet, "/apps/", nil)
	r.Header.Set("Remote-User", "alice")
	r.Header.Set("Remote-Groups", "longhorn-admins")

	apps := requestApps(t, router, r)
	if !has(apps, "Admin", "Grafana") {
		t.Errorf("expected Grafana visible via longhorn-admins, got %v", apps)
	}
	if !has(apps, "Admin", "Longhorn") {
		t.Errorf("expected Longhorn visible, got %v", apps)
	}
	if has(apps, "Admin", "ArgoCD") {
		t.Errorf("expected ArgoCD hidden, got %v", apps)
	}
}

func TestGroupMatchingIsExact(t *testing.T) {
	router := appRouter(sampleApps())
	r := httptest.NewRequest(http.MethodGet, "/apps/", nil)
	r.Header.Set("Remote-User", "boris")
	r.Header.Set("Remote-Groups", "ArgoCD_Admins,argocd-admins")

	apps := requestApps(t, router, r)
	if has(apps, "Admin", "ArgoCD") {
		t.Errorf("group matching should be exact and case-sensitive, got %v", apps)
	}
	if _, ok := apps["Admin"]; ok {
		t.Errorf("expected no Admin group visible, got %v", apps)
	}
}
