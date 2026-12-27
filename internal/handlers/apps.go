package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/toboshii/hajimari/internal/config"
	"github.com/toboshii/hajimari/internal/hajimari/customapps"
	"github.com/toboshii/hajimari/internal/models"
	"github.com/toboshii/hajimari/internal/services"
)

type appResource struct {
	service services.AppService
}

func NewAppResource(service services.AppService) *appResource {
	return &appResource{service: service}
}

func (rs *appResource) AppRoutes() chi.Router {
	router := chi.NewRouter()
	router.Get("/", rs.ListApps)

	return router
}

func (rs *appResource) ListApps(w http.ResponseWriter, r *http.Request) {
	appConfig, err := config.GetConfig()
	if err != nil {
		logger.Error("Failed to read configuration for hajimari: ", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Collect Kubernetes apps. Deep-copy: the AppGroup structs share their
	// inner Apps backing arrays with the cache, and the merge below appends
	// to them, which would otherwise write into the cache's arrays.

	cachedKubeApps := rs.service.GetCachedKubeApps()

	kubeApps := make([]models.AppGroup, len(cachedKubeApps))
	for i, group := range cachedKubeApps {
		apps := make([]models.App, len(group.Apps))
		copy(apps, group.Apps)
		group.Apps = apps
		kubeApps[i] = group
	}

	// Collect Custom apps

	customAppsList := customapps.NewList(*appConfig)

	customApps, err := customAppsList.Populate().Get()
	if err != nil {
		logger.Error("An error occured while populating custom hajimari apps: ", err)
		render.Render(w, r, ErrServerError(err))
	}

	// Merge apps together

	var apps []models.AppGroup

	for i, kubeAppGroup := range kubeApps {
		for x, customAppGroup := range customApps {
			if customAppGroup.Group == kubeAppGroup.Group {
				kubeApps[i].Apps = append(kubeApps[i].Apps, customAppGroup.Apps...)
				customApps = append(customApps[:x], customApps[x+1:]...)
			}
		}
	}

	apps = append(kubeApps, customApps...)

	user := userFromRequest(r)
	total := 0
	for _, group := range apps {
		total += len(group.Apps)
	}
	apps = filterAppsByAudience(apps, user)
	visible := 0
	for _, group := range apps {
		visible += len(group.Apps)
	}
	if user != nil {
		logger.Debugf("apps: user %q groups=%q served %d/%d apps", user.Username, user.Groups, visible, total)
	} else {
		logger.Debugf("apps: anonymous request served %d/%d apps", visible, total)
	}

	if err := render.RenderList(w, r, NewAppListResponse(apps)); err != nil {
		render.Render(w, r, ErrServerError(err))
		return
	}

}

// filterAppsByAudience keeps only the apps the caller may see: an app with
// no Audience is public, otherwise the caller must belong to at least one of
// the app's audience groups. Empty display groups are dropped. Runs per
// request because the kube app cache is shared across users.
func filterAppsByAudience(appGroups []models.AppGroup, user *models.User) []models.AppGroup {
	callerGroups := map[string]bool{}
	if user != nil {
		for _, group := range user.Groups {
			callerGroups[group] = true
		}
	}

	filtered := make([]models.AppGroup, 0, len(appGroups))
	for _, appGroup := range appGroups {
		var visible []models.App
		for _, app := range appGroup.Apps {
			if len(app.Audience) == 0 {
				visible = append(visible, app)
				continue
			}
			for _, allowed := range app.Audience {
				if callerGroups[allowed] {
					visible = append(visible, app)
					break
				}
			}
		}
		if len(visible) > 0 {
			appGroup.Apps = visible
			filtered = append(filtered, appGroup)
		}
	}
	return filtered
}

type AppResponse struct {
	models.AppGroup
}

func NewAppResponse(appGroup models.AppGroup) *AppResponse {
	resp := &AppResponse{AppGroup: appGroup}

	return resp
}

func (rd *AppResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

func NewAppListResponse(appGroups []models.AppGroup) []render.Renderer {
	list := []render.Renderer{}
	for _, app := range appGroups {
		list = append(list, NewAppResponse(app))
	}
	return list
}
