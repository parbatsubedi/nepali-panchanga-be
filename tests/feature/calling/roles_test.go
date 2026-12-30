package calling_test

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
)

func TestRoles(t *testing.T) {
	testWorld := newWorld(t)
	ram := testWorld.register("ram", "+9779800000001")
	sita := testWorld.register("sita", "+9779800000002")

	var account identity.Account
	testWorld.do(ram.token, "GET", "/me", nil, 200, &account)
	if account.User.Role != identity.RoleUser || len(account.Permissions) != 0 {
		t.Fatalf("a new account: %q %v", account.User.Role, account.Permissions)
	}

	makeAdmin := gin.H{"role": "admin"}
	testWorld.do("", "PUT", "/admin/users/sita/role", makeAdmin, 401, nil)
	testWorld.do(ram.token, "PUT", "/admin/users/ram/role", makeAdmin, 403, nil)
	testWorld.do(ram.token, "GET", "/admin/admins", nil, 403, nil)

	// The first administrator is made on the server, not through the API.
	if err := testWorld.application.Accounts.SetRole(context.Background(), "ram", identity.RoleAdmin, "test"); err != nil {
		t.Fatal(err)
	}
	testWorld.do(ram.token, "GET", "/me", nil, 200, &account)
	if len(account.Permissions) != 3 {
		t.Fatal(account.Permissions)
	}
	testWorld.do(ram.token, "PUT", "/admin/users/sita/role", gin.H{"role": "owner"}, 400, nil)
	testWorld.do(ram.token, "PUT", "/admin/users/nobody/role", makeAdmin, 404, nil)
	testWorld.do(ram.token, "PUT", "/admin/users/ram/role", gin.H{"role": "user"}, 403, nil)
	testWorld.do(ram.token, "PUT", "/admin/users/sita/role", makeAdmin, 200, nil)

	var admins []string
	testWorld.do(sita.token, "GET", "/admin/admins", nil, 200, &admins)
	if len(admins) != 2 {
		t.Fatal(admins)
	}
	// Removing the role takes effect on the very next request.
	testWorld.do(sita.token, "PUT", "/admin/users/ram/role", gin.H{"role": "user"}, 200, nil)
	testWorld.do(ram.token, "GET", "/admin/admins", nil, 403, nil)
}
