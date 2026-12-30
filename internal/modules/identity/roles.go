package identity

import (
	"context"
	"slices"

	"nepali-panchanga-be/internal/platform/apperr"
)

// Role says what an account may do beyond its own messages, calls and pujas.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// Permission is one guarded action. Routes ask for a permission, never a role.
type Permission string

const (
	PermissionUploadOfficial Permission = "official:upload"
	PermissionManageRoles    Permission = "roles:manage"
	PermissionReadActivity   Permission = "activity:read"
)

var rolePermissions = map[Role][]Permission{
	RoleUser:  {},
	RoleAdmin: {PermissionUploadOfficial, PermissionManageRoles, PermissionReadActivity},
}

func (role Role) Can(permission Permission) bool {
	return slices.Contains(rolePermissions[role], permission)
}

// Permissions is what a role may do, so that a client can show only that.
func (role Role) Permissions() []Permission {
	return append([]Permission{}, rolePermissions[role]...)
}

// Administrators lists the usernames that hold the admin role.
func (identityService *Service) Administrators(ctx context.Context) ([]string, error) {
	usernames := []string{}
	err := identityService.Database.WithContext(ctx).Raw("SELECT username FROM users WHERE role = ? ORDER BY username", RoleAdmin).Scan(&usernames).Error
	return usernames, err
}

// SetRole changes an account's role. It takes effect on the account's next request.
// by names who did it, for the activity record.
func (identityService *Service) SetRole(ctx context.Context, username string, role Role, by string) error {
	if _, known := rolePermissions[role]; !known {
		return apperr.Invalid("Role must be user or admin")
	}
	var user struct{ ID string }
	ok, err := one(identityService.Database.WithContext(ctx), &user, "UPDATE users SET role = ? WHERE username = ? RETURNING id", role, username)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.NotFound()
	}
	identityService.record(ctx, user.ID, ActionRoleChanged, "", string(role)+" by "+by)
	return nil
}
