// Package realtime keeps one WebSocket per device for pushes. The database is the
// truth: a device that was offline reads its inbox.
package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
)

const (
	queue      = 64
	pingEvery  = 30 * time.Second
	writeLimit = 10 * time.Second
	frameLimit = apperr.MaxBody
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

	mu      sync.Mutex
	devices map[string]*connection
	closed  bool
	sends   *apperr.Limiter
}

func NewHub() *Hub {
	return &Hub{devices: map[string]*connection{}, sends: apperr.NewLimiter(120, time.Minute)}
}

func (h *Hub) Notify(deviceIDs []string, event string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range deviceIDs {
		if c := h.devices[id]; c != nil {
			push(c, frame{Type: event, Data: data})
		}
	}
}

// push drops a client too slow to keep up rather than blocking the others.
func push(c *connection, f frame) {
	select {
	case c.send <- f:
	default:
		c.close()
	}
}

func (h *Hub) Disconnect(deviceID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c := h.devices[deviceID]; c != nil {
		c.close()
	}
}

// Close ends every socket; server shutdown does not reach hijacked connections.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, c := range h.devices {
		c.close()
	}
}

func (h *Hub) add(deviceID string, c *connection) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old := h.devices[deviceID]; old != nil {
		old.close()
	}
	h.devices[deviceID] = c
	return !h.closed
}

func (h *Hub) drop(deviceID string, c *connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.devices[deviceID] == c {
		delete(h.devices, deviceID)
	}
}

func (h *Hub) Register(r gin.IRouter) { r.GET("/ws", h.serve) }

// serve expects {"type":"auth","data":{"token":...}} first, so that no token is
// ever in a URL or a log. Accept refuses a browser from another origin.
func (h *Hub) serve(c *gin.Context) {
	ws, err := websocket.Accept(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(frameLimit)
	ctx, cancel := context.WithCancel(context.WithoutCancel(c.Request.Context()))
	defer cancel()

	var auth struct {
		Type string `json:"type"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	authCtx, authCancel := context.WithTimeout(ctx, 5*time.Second)
	err = wsjson.Read(authCtx, ws, &auth)
	authCancel()
	session, sessionErr := h.Accounts.Session(ctx, auth.Data.Token)
	if err != nil || auth.Type != "auth" || sessionErr != nil {
		_ = ws.Close(websocket.StatusPolicyViolation, "authentication required")
		return
	}

	conn := &connection{send: make(chan frame, queue), close: cancel}
	if !h.add(session.DeviceID, conn) {
		return
	}
	defer h.drop(session.DeviceID, conn)
	push(conn, frame{Type: "ready", Data: map[string]any{"device_id": session.DeviceID, "status": session.Status}})
	go h.write(ctx, ws, conn, auth.Data.Token)
	h.read(ctx, ws, conn, auth.Data.Token)
}

func (h *Hub) write(ctx context.Context, ws *websocket.Conn, c *connection, token string) {
	defer c.close()
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case f := <-c.send:
			writeCtx, cancel := context.WithTimeout(ctx, writeLimit)
			err = wsjson.Write(writeCtx, ws, f)
			cancel()
		case <-ticker.C:
			// The session may have been signed out since the socket opened.
			pingCtx, cancel := context.WithTimeout(ctx, writeLimit)
			if _, err = h.Accounts.Session(pingCtx, token); err == nil {
				err = ws.Ping(pingCtx)
			}
			cancel()
		}
		if err != nil {
			return
		}
	}
}

func (h *Hub) read(ctx context.Context, ws *websocket.Conn, c *connection, token string) {
	for {
		var in struct {
			Type string          `json:"type"`
			Ref  string          `json:"ref"`
			Data json.RawMessage `json:"data"`
		}
		if err := wsjson.Read(ctx, ws, &in); err != nil {
			return
		}
		session, err := h.Accounts.Session(ctx, token)
		if err != nil {
			return
		}
		data, err := h.handle(ctx, session, in.Type, in.Data)
		reply := frame{Type: "result", Ref: in.Ref, Data: data}
		if err != nil {
			e := apperr.Public(err)
			reply = frame{Type: "error", Ref: in.Ref, Data: map[string]any{"code": e.Code, "message": e.Message, "details": e.Details}}
		}
		push(c, reply)
	}
}

func (h *Hub) handle(ctx context.Context, by identity.Session, kind string, data json.RawMessage) (any, error) {
	if !by.Active() {
		return nil, apperr.New(http.StatusForbidden, "DEVICE_PENDING", "This device is not approved yet")
	}
	switch kind {
	case "message.send":
		var out chat.Outgoing
		if json.Unmarshal(data, &out) != nil {
			return nil, apperr.Invalid("Invalid message")
		}
		if !h.sends.Allow(by.DeviceID) {
			return nil, apperr.TooMany()
		}
		return h.Chat.Send(ctx, by, out)
	case "inbox.ack":
		var ack struct {
			MessageIDs []string `json:"message_ids"`
		}
		if json.Unmarshal(data, &ack) != nil {
			return nil, apperr.Invalid("Invalid acknowledgement")
		}
		return nil, h.Chat.Ack(ctx, by.DeviceID, ack.MessageIDs)
	}
	return nil, apperr.Invalid("Unknown type")
}
