package chat

import (
	"context"
	"crypto/rand"
	"net/http"
	"slices"
	"time"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
)

const (
	maxCiphertext = 64 << 10
	retention     = 30 * 24 * time.Hour
)

type Recipient struct {
	DeviceID   string `json:"device_id"`
	Ciphertext []byte `json:"ciphertext"`
}

// Outgoing is encrypted on the sender's device. A "message" is either one
// ciphertext per recipient device (pairwise), or a single group ciphertext for a
// puja at the current epoch. A "key" carries sender or media keys to some devices.
type Outgoing struct {
	ConversationID string      `json:"conversation_id"`
	ClientID       string      `json:"client_id"`
	Kind           string      `json:"kind"`
	Epoch          int64       `json:"epoch"`
	Ciphertext     []byte      `json:"ciphertext"`
	Recipients     []Recipient `json:"recipients"`
}

type Sent struct {
	ID        string    `json:"id"`
	ClientID  string    `json:"client_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Envelope is a message as one device receives it.
type Envelope struct {
	MessageID      string    `json:"message_id"`
	ConversationID string    `json:"conversation_id"`
	SenderUserID   string    `json:"sender_user_id"`
	SenderDeviceID string    `json:"sender_device_id"`
	Kind           string    `json:"kind"`
	Epoch          int64     `json:"epoch"`
	Ciphertext     []byte    `json:"ciphertext"`
	CreatedAt      time.Time `json:"created_at"`
}

func (outgoing Outgoing) check() error {
	grouped, pairwise := len(outgoing.Ciphertext) > 0, len(outgoing.Recipients) > 0
	if outgoing.ClientID == "" || len(outgoing.ClientID) > 64 || grouped == pairwise ||
		(outgoing.Kind != "message" && outgoing.Kind != "key") || (outgoing.Kind == "key" && grouped) || len(outgoing.Ciphertext) > maxCiphertext {
		return apperr.Invalid("Send client_id, kind and either ciphertext or recipients")
	}
	for _, recipient := range outgoing.Recipients {
		if len(recipient.Ciphertext) == 0 || len(recipient.Ciphertext) > maxCiphertext {
			return apperr.Invalid("Each recipient needs a ciphertext of at most 64 KB")
		}
	}
	return nil
}

// mismatch tells the sender how its device list differs from the conversation's.
func mismatch(members []string, sender string, outgoing Outgoing) error {
	wanted := map[string]bool{}
	for _, id := range members {
		if id != sender {
			wanted[id] = true
		}
	}
	missing, extra := []string{}, []string{}
	seen := map[string]bool{}
	for _, recipient := range outgoing.Recipients {
		if !wanted[recipient.DeviceID] || seen[recipient.DeviceID] {
			extra = append(extra, recipient.DeviceID)
		}
		seen[recipient.DeviceID] = true
	}
	// A key may go to some devices only; a message must reach them all.
	if outgoing.Kind == "message" {
		for id := range wanted {
			if !seen[id] {
				missing = append(missing, id)
			}
		}
	}
	if len(missing)+len(extra) == 0 {
		return nil
	}
	slices.Sort(missing)
	return &apperr.Error{Status: http.StatusConflict, Code: "DEVICE_LIST_MISMATCH",
		Message: "The device list has changed", Details: map[string]any{"missing": missing, "extra": extra}}
}

// Send stores the ciphertext for each device and then pushes to those online.
func (chatService *Service) Send(ctx context.Context, caller identity.Session, outgoing Outgoing) (Sent, error) {
	if err := outgoing.check(); err != nil {
		return Sent{}, err
	}
	var sent Sent
	var targets []string
	var conversation Conversation
	err := chatService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) (err error) {
		if conversation, err = Lock(transaction, outgoing.ConversationID, caller.UserID, "SHARE"); err != nil {
			return err
		}
		// A retry of the same client_id returns the first result.
		query := transaction.Raw("SELECT id, client_id, created_at FROM messages WHERE sender_device_id = ? AND client_id = ?", caller.DeviceID, outgoing.ClientID).Scan(&sent)
		if query.Error != nil || query.RowsAffected > 0 {
			return query.Error
		}
		if conversation.Kind == KindDirect {
			var blocked bool
			err := transaction.Raw(`SELECT EXISTS (SELECT 1 FROM members m JOIN blocks b
				ON (b.blocker_id = m.user_id AND b.blocked_id = ?) OR (b.blocker_id = ? AND b.blocked_id = m.user_id)
				WHERE m.conversation_id = ?)`, caller.UserID, caller.UserID, conversation.ID).Scan(&blocked).Error
			if err != nil {
				return err
			}
			if blocked {
				return apperr.Forbidden("This user cannot be messaged")
			}
		}
		members, err := Devices(transaction, conversation.ID)
		if err != nil {
			return err
		}
		if outgoing.Ciphertext != nil {
			if conversation.Kind == KindDirect {
				return apperr.Invalid("A direct message needs one ciphertext per device")
			}
			if outgoing.Epoch != conversation.Epoch {
				return &apperr.Error{Status: http.StatusConflict, Code: "EPOCH_MISMATCH",
					Message: "Make new keys and send again", Details: map[string]any{"epoch": conversation.Epoch}}
			}
		} else if err := mismatch(members, caller.DeviceID, outgoing); err != nil {
			return err
		}
		sent = Sent{ID: rand.Text(), ClientID: outgoing.ClientID, CreatedAt: time.Now().UTC()}
		err = transaction.Exec(`INSERT INTO messages (id, conversation_id, sender_user_id, sender_device_id, client_id, kind, epoch, ciphertext, created_at)
			VALUES (?,?,?,?,?,?,?,?,?)`, sent.ID, conversation.ID, caller.UserID, caller.DeviceID, outgoing.ClientID, outgoing.Kind,
			conversation.Epoch, outgoing.Ciphertext, sent.CreatedAt).Error
		if err != nil {
			return err
		}
		if outgoing.Ciphertext != nil {
			for _, id := range members {
				if id != caller.DeviceID {
					outgoing.Recipients = append(outgoing.Recipients, Recipient{DeviceID: id})
				}
			}
		}
		for _, recipient := range outgoing.Recipients {
			if err := transaction.Exec("INSERT INTO inbox (device_id, message_id, ciphertext) VALUES (?,?,?)", recipient.DeviceID, sent.ID, recipient.Ciphertext).Error; err != nil {
				return err
			}
			targets = append(targets, recipient.DeviceID)
		}
		return nil
	})
	if err != nil {
		return Sent{}, err
	}
	// The push says only that there is mail; the device then reads its inbox.
	chatService.Events.Notify(targets, "message.new", map[string]any{"conversation_id": conversation.ID, "message_id": sent.ID})
	return sent, nil
}

// Inbox lists what the device has not acknowledged, oldest first.
func (chatService *Service) Inbox(ctx context.Context, deviceID string) ([]Envelope, error) {
	list := []Envelope{}
	err := chatService.Database.WithContext(ctx).Raw(`SELECT m.id AS message_id, m.conversation_id, m.sender_user_id, m.sender_device_id,
		m.kind, m.epoch, coalesce(i.ciphertext, m.ciphertext) AS ciphertext, m.created_at
		FROM inbox i JOIN messages m ON m.id = i.message_id WHERE i.device_id = ? ORDER BY m.seq LIMIT 100`, deviceID).Scan(&list).Error
	return list, err
}

// Ack deletes delivered envelopes, and the body once every device has it.
func (chatService *Service) Ack(ctx context.Context, deviceID string, messageIDs []string) error {
	if len(messageIDs) == 0 || len(messageIDs) > 100 {
		return apperr.Invalid("Acknowledge 1 to 100 messages")
	}
	return chatService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("DELETE FROM inbox WHERE device_id = ? AND message_id IN ?", deviceID, messageIDs).Error; err != nil {
			return err
		}
		return transaction.Exec(`UPDATE messages SET ciphertext = NULL WHERE id IN ?
			AND NOT EXISTS (SELECT 1 FROM inbox WHERE message_id = messages.id)`, messageIDs).Error
	})
}

// Purge drops ciphertext nobody collected in time.
func (chatService *Service) Purge(ctx context.Context) error {
	database, before := chatService.Database.WithContext(ctx), time.Now().Add(-retention)
	if err := database.Exec("DELETE FROM inbox USING messages m WHERE m.id = inbox.message_id AND m.created_at < ?", before).Error; err != nil {
		return err
	}
	return database.Exec(`UPDATE messages SET ciphertext = NULL WHERE ciphertext IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM inbox WHERE message_id = messages.id)`).Error
}
