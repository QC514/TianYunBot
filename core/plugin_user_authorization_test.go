package core

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/smallfawn/sillyGirl/core/common"
)

func TestPluginRuntimeUsersExposeBindingsAndForms(t *testing.T) {
	defer func(prev []*common.Function) { Functions = prev }(Functions)

	plugin := &common.Function{UUID: "form-plugin", Title: "form plugin", Type: NODE, Open: true, HasUserForm: true}
	Functions = []*common.Function{plugin}

	user, err := createNormalUser("runtime-user", "Secret123", "runtime user")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	t.Cleanup(func() {
		_ = deleteNormalUser(user.Username)
		authorizationKey := pluginUserAuthorizationKey(user.ID, plugin.UUID)
		_, _, _ = pluginUserAuthorizations.Set(authorizationKey, "")
	})
	if _, err := updateNormalUserBinding(user.Username, "qq", "10001"); err != nil {
		t.Fatalf("bind qq: %v", err)
	}
	if _, err := updateNormalUserBinding(user.Username, "telegram", "20002"); err != nil {
		t.Fatalf("bind telegram: %v", err)
	}

	users := pluginRuntimeUsers(plugin.UUID)
	if len(users) != 1 {
		t.Fatalf("runtime users = %#v", users)
	}
	if users[0].Username != "runtime-user" || users[0].Bindings.QQ != "10001" || users[0].Bindings.Telegram != "20002" {
		t.Fatalf("unexpected runtime user: %#v", users[0])
	}

	value := pluginUserRuntimeValue(plugin.UUID, pluginUserRuntimeListKey)
	if !strings.HasPrefix(value, "o:") {
		t.Fatalf("runtime value prefix = %q", value)
	}
	decoded := []pluginRuntimeUser{}
	if err := json.Unmarshal([]byte(value[2:]), &decoded); err != nil {
		t.Fatalf("decode runtime value: %v", err)
	}
	if len(decoded) != 1 || decoded[0].ID != user.ID {
		t.Fatalf("decoded runtime users = %#v", decoded)
	}
}