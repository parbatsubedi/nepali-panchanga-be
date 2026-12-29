package identity_test

import (
	"testing"

	"nepali-panchanga-be/internal/modules/identity"
)

func TestOnlyAdministratorsHavePermissions(t *testing.T) {
	for _, permission := range []identity.Permission{identity.PermissionUploadOfficial, identity.PermissionManageRoles} {
		if !identity.RoleAdmin.Can(permission) {
			t.Errorf("admin cannot %s", permission)
		}
		if identity.RoleUser.Can(permission) || identity.Role("").Can(permission) {
			t.Errorf("an ordinary account can %s", permission)
		}
	}
}
