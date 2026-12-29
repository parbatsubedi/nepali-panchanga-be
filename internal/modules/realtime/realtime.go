// Package realtime keeps one WebSocket per device for pushes. The database is the
// truth: a device that was offline reads its inbox.
package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/response"
)

const (
	queue      = 64
	pingEvery  = 30 * time.Second
	writeLimit = 10 * time.Second
	frameLimit = apperr.MaxBody
	// recheckEvery pings, the session is looked up again, for expiry. Signing
	// out or removing a device disconnects at once, without waiting for this.
	recheckEvery = 10
)

type frame struct {
	Type string `json:"type"`
	// Ref is echoed in the reply to a client frame.
	Ref  string `json:"ref,omitempty"`
	Data any    `json:"data,omitempty"`
}

type connection struct {
	send  chan frame
	close context.CancelFunc
}

// Hub implements events.Notifier for this process.
type Hub struct {
	Accounts *identity.Service
	Chat     *chat.Service
	// AllowedOrigins are web hosts, besides the API's own, that may connect.
	AllowedOrigins []string
	// MaxSockets caps open sockets, signed in or not; 0 is no cap.
	MaxSockets int
	open       atomic.Int64

	mutex   sync.Mutex
	devices map[string]*connection
	closed  bool
	sends   *apperr.Limiter
	typing  *apperr.Limiter
}

func NewHub() *Hub {
	return &Hub{devices: map[string]*connection{}, sends: apperr.NewLimiter(120, time.Minute), typing: apperr.NewLimiter(40, time.Minute)}
}

func (hub *Hub) Notify(deviceIDs []string, event string, data any) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	for _, id := range deviceIDs {
		if socketClient := hub.devices[id]; socketClient != nil {
			push(socketClient, frame{Type: event, Data: data})
		}
	}
}

// push drops a client too slow to keep up rather than blocking the others.
func push(socketClient *connection, message frame) {
	select {
	case socketClient.send <- message:
	default:
		socketClient.close()
	}
}

func (hub *Hub) Disconnect(deviceID string) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	if socketClient := hub.devices[deviceID]; socketClient != nil {
		socketClient.close()
	}
}

// Close ends every socket; server shutdown does not reach hijacked connections.
func (hub *Hub) Close() {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	hub.closed = true
	for _, socketClient := range hub.devices {
		socketClient.close()
	}
}

func (hub *Hub) add(deviceID string, socketClient *connection) bool {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	if previous := hub.devices[deviceID]; previous != nil {
		previous.close()
	}
	hub.devices[deviceID] = socketClient
	return !hub.closed
}

func (hub *Hub) drop(deviceID string, socketClient *connection) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	if hub.devices[deviceID] == socketClient {
		delete(hub.devices, deviceID)
	}
}

func (hub *Hub) Register(router gin.IRouter) { router.GET("/ws", hub.serve) }

// serve expects {"type":"auth","data":{"token":...}} first, so that no token is
// ever in a URL or a log. Accept refuses a browser from another origin.
func (hub *Hub) serve(ginContext *gin.Context) {
	// Refusing is better than running out of memory for everyone already connected.
	defer hub.open.Add(-1)
	if open := hub.open.Add(1); hub.MaxSockets > 0 && open > int64(hub.MaxSockets) {
		response.Fail(ginContext, http.StatusServiceUnavailable, "BUSY", "Too many connections, try again shortly")
		return
	}
	socket, err := websocket.Accept(ginContext.Writer, ginContext.Request, &websocket.AcceptOptions{OriginPatterns: hub.AllowedOrigins})
	if err != nil {
		return
	}
	defer socket.CloseNow()
	socket.SetReadLimit(frameLimit)
	ctx, cancel := context.WithCancel(context.WithoutCancel(ginContext.Request.Context()))
	defer cancel()

	var auth struct {
		Type string `json:"type"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	authCtx, authCancel := context.WithTimeout(ctx, 5*time.Second)
	err = wsjson.Read(authCtx, socket, &auth)
	authCancel()
	session, sessionErr := hub.Accounts.Session(ctx, auth.Data.Token)
	if err != nil || auth.Type != "auth" || sessionErr != nil {
		_ = socket.Close(websocket.StatusPolicyViolation, "authentication required")
		return
	}

	socketClient := &connection{send: make(chan frame, queue), close: cancel}
	if !hub.add(session.DeviceID, socketClient) {
		return
	}
	defer hub.drop(session.DeviceID, socketClient)
	push(socketClient, frame{Type: "ready", Data: map[string]any{"device_id": session.DeviceID, "status": session.Status}})
	go hub.write(ctx, socket, socketClient, auth.Data.Token)
	hub.read(ctx, socket, socketClient, auth.Data.Token)
}

func (hub *Hub) write(ctx context.Context, socket *websocket.Conn, socketClient *connection, token string) {
	defer socketClient.close()
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for beats := 1; ; {
		var err error
		select {
		case <-ctx.Done():
			return
		case message := <-socketClient.send:
			writeCtx, cancel := context.WithTimeout(ctx, writeLimit)
			err = wsjson.Write(writeCtx, socket, message)
			cancel()
		case <-ticker.C:
			// The session may have been signed out since the socket opened.
			pingCtx, cancel := context.WithTimeout(ctx, writeLimit)
			if beats%recheckEvery == 0 {
				_, err = hub.Accounts.Session(pingCtx, token)
			}
			beats++
			if err == nil {
				err = socket.Ping(pingCtx)
			}
			cancel()
		}
		if err != nil {
			return
		}
	}
}

func (hub *Hub) read(ctx context.Context, socket *websocket.Conn, socketClient *connection, token string) {
	for {
		var incoming struct {
			Type string          `json:"type"`
			Ref  string          `json:"ref"`
			Data json.RawMessage `json:"data"`
		}
		if err := wsjson.Read(ctx, socket, &incoming); err != nil {
			return
		}
		session, err := hub.Accounts.Session(ctx, token)
		if err != nil {
			return
		}
		data, err := hub.handle(ctx, session, incoming.Type, incoming.Data)
		reply := frame{Type: "result", Ref: incoming.Ref, Data: data}
		if err != nil {
			appError := apperr.Public(err)
			reply = frame{Type: "error", Ref: incoming.Ref, Data: map[string]any{"code": appError.Code, "message": appError.Message, "details": appError.Details}}
		}
		push(socketClient, reply)
	}
}

func (hub *Hub) handle(ctx context.Context, caller identity.Session, kind string, data json.RawMessage) (any, error) {
	if !caller.Active() {
		return nil, apperr.New(http.StatusForbidden, "DEVICE_PENDING", "This device is not approved yet")
	}
	switch kind {
	case "message.send":
		var outgoing chat.Outgoing
		if json.Unmarshal(data, &outgoing) != nil {
			return nil, apperr.Invalid("Invalid message")
		}
		if !hub.sends.Allow(caller.DeviceID) {
			return nil, apperr.TooMany()
		}
		return hub.Chat.Send(ctx, caller, outgoing)
	case "typing":
		var typing struct {
			ConversationID string `json:"conversation_id"`
			Active         bool   `json:"active"`
		}
		if json.Unmarshal(data, &typing) != nil {
			return nil, apperr.Invalid("Invalid typing")
		}
		if !hub.typing.Allow(caller.DeviceID) {
			return nil, apperr.TooMany()
		}
		return nil, hub.Chat.Typing(ctx, caller.UserID, typing.ConversationID, typing.Active)
	case "inbox.ack":
		var acknowledgement struct {
			MessageIDs []string `json:"message_ids"`
		}
		if json.Unmarshal(data, &acknowledgement) != nil {
			return nil, apperr.Invalid("Invalid acknowledgement")
		}
		return nil, hub.Chat.Ack(ctx, caller.DeviceID, acknowledgement.MessageIDs)
	}
	return nil, apperr.Invalid("Unknown type")
}
