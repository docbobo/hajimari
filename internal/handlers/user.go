package handlers

import (
	"net/http"
	"strings"

	"github.com/spf13/viper"
	"github.com/toboshii/hajimari/internal/models"
	utilStrings "github.com/toboshii/hajimari/internal/util/strings"
)

// userFromRequest extracts the authenticated user from the trusted identity
// headers injected by the authenticating reverse proxy. It returns nil for
// anonymous requests, i.e. when the user header is absent or empty.
func userFromRequest(r *http.Request) *models.User {
	userHeader := viper.GetString("auth.headers.user")
	nameHeader := viper.GetString("auth.headers.name")
	emailHeader := viper.GetString("auth.headers.email")
	groupsHeader := viper.GetString("auth.headers.groups")

	username := r.Header.Get(userHeader)
	if username == "" {
		logger.Debugf("auth: anonymous request (no %q header)", userHeader)
		return nil
	}

	// Log the raw values as received, including the multi-value case:
	// Go's Header.Get returns only the first value, so dump all of them.
	logger.Debugf("auth: raw headers for user %q: %s=%q %s=%q %s=%q %s=%q (all %s values=%q)",
		username,
		userHeader, r.Header.Get(userHeader),
		nameHeader, r.Header.Get(nameHeader),
		emailHeader, r.Header.Get(emailHeader),
		groupsHeader, r.Header.Get(groupsHeader),
		groupsHeader, r.Header.Values(groupsHeader),
	)

	// Join all header values in case the proxy sends repeated headers
	// instead of (or in addition to) a single comma-separated one.
	groups := utilStrings.SplitList(strings.Join(r.Header.Values(groupsHeader), ","))

	logger.Debugf("auth: user %q parsed groups=%q (count=%d)", username, groups, len(groups))

	return &models.User{
		Username:    username,
		DisplayName: r.Header.Get(nameHeader),
		Email:       r.Header.Get(emailHeader),
		Groups:      groups,
	}
}
