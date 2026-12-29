package calling_test

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/call"
	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/contacts"
	"nepali-panchanga-be/internal/modules/group"
)

func TestContactsAndGroups(t *testing.T) {
	testWorld := newWorld(t)
	ram := testWorld.register("ram", "+9779800000001")
	sita := testWorld.register("sita", "+9779800000002")
	hari := testWorld.register("hari", "+9779800000003")

	// A request is not yet a contact.
	var contact contacts.Contact
	testWorld.do(ram.token, "POST", "/contacts", gin.H{"username": "sita"}, 200, &contact)
	if contact.Status != contacts.StatusOutgoing {
		t.Fatal(contact.Status)
	}
	family := gin.H{"name": "Family", "users": []string{"sita"}}
	testWorld.do(ram.token, "POST", "/groups", family, 403, nil)
	// Only the person asked can accept.
	testWorld.do(ram.token, "POST", "/contacts/"+sita.userID+"/accept", nil, 404, nil)
	testWorld.do(sita.token, "POST", "/contacts/"+ram.userID+"/accept", nil, 200, nil)
	// Asking each other is also an acceptance.
	testWorld.do(hari.token, "POST", "/contacts", gin.H{"username": "sita"}, 200, nil)
	testWorld.do(sita.token, "POST", "/contacts", gin.H{"username": "hari"}, 200, &contact)
	if contact.Status != contacts.StatusAccepted {
		t.Fatal(contact.Status)
	}

	// People are found by part of a name or username, never by two letters.
	var found []contacts.Contact
	testWorld.do(ram.token, "GET", "/users?q=ha", nil, 400, nil)
	testWorld.do(ram.token, "GET", "/users?q=ha%25", nil, 200, &found)
	if len(found) != 0 {
		t.Fatalf("wildcard: %+v", found)
	}
	testWorld.do(ram.token, "GET", "/users?q=sharma", nil, 200, &found)
	if len(found) != 2 || found[1].Username != "sita" || found[1].Status != contacts.StatusAccepted ||
		found[1].FullName != "sita Sharma" || found[1].Initials != "SS" || found[0].Status != "" {
		t.Fatalf("search: %+v", found)
	}

	var created group.Group
	testWorld.do(ram.token, "POST", "/groups", family, 200, &created)
	path := "/conversations/" + created.ID
	membersPath := "/groups/" + created.ID + "/members"
	// Hari is Sita's contact, not Ram's; and Sita is not an admin.
	testWorld.do(ram.token, "POST", membersPath, gin.H{"users": []string{"hari"}}, 403, nil)
	testWorld.do(sita.token, "POST", membersPath, gin.H{"users": []string{"hari"}}, 403, nil)
	testWorld.do(ram.token, "PUT", membersPath+"/"+sita.userID+"/role", gin.H{"role": "cohost"}, 200, nil)
	testWorld.do(sita.token, "POST", membersPath, gin.H{"users": []string{"hari"}}, 200, nil)

	var roster chat.Roster
	testWorld.do(hari.token, "GET", path, nil, 200, &roster)
	if len(roster.Members) != 3 || roster.Kind != chat.KindGroup {
		t.Fatalf("roster: %d members, %s", len(roster.Members), roster.Kind)
	}
	message := chat.Outgoing{ClientID: "1", Kind: "message", Epoch: roster.Epoch, Ciphertext: []byte("group ciphertext")}
	testWorld.do(hari.token, "POST", path+"/messages", message, 200, nil)

	// Any member starts a video call and everyone is on camera.
	var started call.Call
	testWorld.do(hari.token, "POST", path+"/calls", gin.H{"video": true}, 200, &started)
	var ticket call.Ticket
	testWorld.do(sita.token, "POST", "/calls/"+started.ID+"/token", nil, 200, &ticket)
	if !ticket.CanPublish {
		t.Fatal("member cannot publish in a group")
	}
	testWorld.do(hari.token, "POST", "/calls/"+started.ID+"/end", nil, 200, nil)

	// A group call goes on while two are left, and ends when one hangs up of those two.
	testWorld.do(hari.token, "POST", path+"/calls", gin.H{"video": false}, 200, &started)
	testWorld.connected(hari, sita, ram)
	testWorld.do(ram.token, "POST", "/calls/"+started.ID+"/leave", nil, 200, nil)
	testWorld.do(sita.token, "POST", "/calls/"+started.ID+"/token", nil, 200, nil)
	testWorld.connected(hari, sita)
	testWorld.do(sita.token, "POST", "/calls/"+started.ID+"/leave", nil, 200, nil)
	testWorld.do(hari.token, "POST", "/calls/"+started.ID+"/token", nil, 404, nil)

	// The creator leaves: the admin takes over, and keys must change.
	testWorld.do(hari.token, "DELETE", membersPath+"/"+ram.userID, nil, 403, nil)
	testWorld.do(ram.token, "DELETE", membersPath+"/"+ram.userID, nil, 200, nil)
	var groups []group.Group
	testWorld.do(sita.token, "GET", "/groups", nil, 200, &groups)
	if len(groups) != 1 || groups[0].Role != chat.RoleHost {
		t.Fatalf("groups: %+v", groups)
	}
	message.ClientID = "2"
	testWorld.do(hari.token, "POST", path+"/messages", message, 409, nil)
	testWorld.do(ram.token, "GET", path, nil, 404, nil)

	// Blocking ends the contact.
	testWorld.do(sita.token, "PUT", "/users/"+hari.userID+"/block", nil, 200, nil)
	var list []contacts.Contact
	testWorld.do(sita.token, "GET", "/contacts", nil, 200, &list)
	if len(list) != 1 || list[0].Username != "ram" {
		t.Fatalf("contacts: %+v", list)
	}
}
