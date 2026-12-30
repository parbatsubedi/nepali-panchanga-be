package calling_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
)

func actions(entries []identity.Activity) []string {
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Action)
	}
	return names
}

func TestCountryCodesAndWelcome(t *testing.T) {
	testWorld := newWorld(t)
	var codes []identity.CountryCode
	testWorld.do("", "GET", "/country-codes", nil, 200, &codes)
	if len(codes) < 20 || codes[0].DialCode != "+977" || codes[0].ISO != "NP" {
		t.Fatalf("codes: %+v", codes)
	}

	ram := testWorld.register("ram", "+9779800000001")
	gita := testWorld.register("gita", "+919800000002")
	for user, want := range map[*client]string{ram: "+977", gita: "+91"} {
		var account identity.Account
		testWorld.do(user.token, "GET", "/me", nil, 200, &account)
		if account.User.CountryCode == nil || *account.User.CountryCode != want {
			t.Fatalf("%s: country code %v, want %s", user.username, account.User.CountryCode, want)
		}
	}

	for range 100 {
		testWorld.mail.mutex.Lock()
		text := testWorld.mail.welcomed["ram@yopmail.com"]
		testWorld.mail.mutex.Unlock()
		if strings.Contains(text, "\n\nram\n\n") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no email with the username")
}

func TestActivity(t *testing.T) {
	testWorld := newWorld(t)
	ram := testWorld.register("ram", "+9779800000001")
	sita := testWorld.register("sita", "+9779800000002")
	testWorld.do("", "POST", "/auth/login", gin.H{"identifier": "ram", "password": "not the password", "device_id": ram.deviceID}, 401, nil)

	var own []identity.Activity
	testWorld.do(ram.token, "GET", "/me/activity", nil, 200, &own)
	if got := actions(own); !slices.Equal(got, []string{"sign_in_failed", "signed_in", "registered"}) {
		t.Fatal(got)
	}
	if own[0].IP == "" || own[0].UserAgent == "" || own[0].Username != "ram" {
		t.Fatalf("origin not kept: %+v", own[0])
	}

	testWorld.do("", "GET", "/admin/activity", nil, 401, nil)
	testWorld.do(sita.token, "GET", "/admin/activity", nil, 403, nil)
	testWorld.do(sita.token, "POST", "/auth/logout", nil, 200, nil)
	if err := testWorld.application.Accounts.SetRole(t.Context(), "ram", identity.RoleAdmin, "test"); err != nil {
		t.Fatal(err)
	}

	var all, hers, older []identity.Activity
	testWorld.do(ram.token, "GET", "/admin/activity", nil, 200, &all)
	if len(all) != 7 || all[0].Action != "role_changed" || all[0].Detail != "admin by test" {
		t.Fatalf("all: %v", actions(all))
	}
	testWorld.do(ram.token, "GET", "/admin/activity?username=Sita", nil, 200, &hers)
	if got := actions(hers); !slices.Equal(got, []string{"signed_out", "signed_in", "registered"}) {
		t.Fatal(got)
	}
	testWorld.do(ram.token, "GET", "/admin/activity?before="+strconv.FormatInt(hers[0].ID, 10)+"&username=sita", nil, 200, &older)
	if len(older) != 2 {
		t.Fatal(actions(older))
	}
}
