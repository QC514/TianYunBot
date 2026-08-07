package core

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/smallfawn/sillyGirl/utils"
)

const (
	pluginUserRuntimeBucket  = "__plugin_users__"
	pluginUserRuntimeListKey = "list"
)

var pluginUserAuthorizations = MakeBucket("plugin_user_authorizations")

func isPluginRuntimeBucket(name string) bool {
	return name == pluginUserRuntimeBucket
}

type userOpenPluginRecord struct {
	openPluginRecord
}

type pluginRuntimeUserBindings struct {
	QQ       string `json:"qq"`
	Telegram string `json:"telegram"`
}

// pluginRuntimeUser is the public, read-only user view exposed to a running
// plugin. Password hashes, storage keys and internal timestamps never cross the
// runtime boundary.
type pluginRuntimeUser struct {
	ID       string                    `json:"id"`
	Username string                    `json:"username"`
	Nickname string                    `json:"nickname"`
	Disabled bool                      `json:"disabled"`
	Bindings pluginRuntimeUserBindings `json:"bindings"`
	Records  []pluginUserFormRecord    `json:"records,omitempty"`
}

func init() {
	GinApi(GET, "/api/user/plugins", RequireUserAuth, func(ctx *gin.Context) {
		user := currentNormalUser(ctx)
		if user == nil {
			ApiError(ctx, http.StatusUnauthorized, "????")
			return
		}
		ApiOK(ctx, userOpenPluginRecords(user))
	})
}

func userOpenPluginRecords(user *normalUser) []userOpenPluginRecord {
	if user == nil {
		return []userOpenPluginRecord{}
	}
	openRows := openPluginRecords(Functions)
	rows := make([]userOpenPluginRecord, 0, len(openRows))
	for _, plugin := range openRows {
		rows = append(rows, userOpenPluginRecord{openPluginRecord: plugin})
	}
	return rows
}

func pluginUserAuthorizationKey(userID string, pluginID string) string {
	return strings.TrimSpace(userID) + ":" + strings.TrimSpace(pluginID)
}

func pluginRuntimeUsers(pluginID string) []pluginRuntimeUser {
	pluginID = strings.TrimSpace(pluginID)
	plugin := installedPluginByUUID(pluginID)
	if pluginID == "" || plugin == nil {
		return []pluginRuntimeUser{}
	}
	rows, err := listNormalUsers()
	if err != nil {
		return []pluginRuntimeUser{}
	}
	result := make([]pluginRuntimeUser, 0, len(rows))
	for _, row := range rows {
		result = append(result, pluginRuntimeUser{
			ID:       row.ID,
			Username: row.Username,
			Nickname: row.Nickname,
			Disabled: row.Disabled,
			Bindings: pluginRuntimeUserBindings{
				QQ:       row.Bindings.QQ,
				Telegram: row.Bindings.Telegram,
			},
			Records: pluginUserRecords(row.ID, pluginID),
		})
	}
	return result
}

func pluginUserRuntimeValue(pluginID string, key string) string {
	if strings.TrimSpace(key) != pluginUserRuntimeListKey {
		return ""
	}
	return "o:" + string(utils.JsonMarshal(pluginRuntimeUsers(pluginID)))
}

