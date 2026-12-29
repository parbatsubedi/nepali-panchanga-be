// Package httpapi serves conversations and encrypted messages.
package httpapi

import (
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/platform/apperr"
)

type Handler struct {
	service *chat.Service
	auth    gin.HandlerFunc
	sends   *apperr.Limiter
}

func New(service *chat.Service, accounts *identity.Service) *Handler {
	return &Handler{service, identityapi.Require(accounts, true), apperr.NewLimiter(120, time.Minute)}
}

func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("", h.auth)
	g.GET("/conversations", func(c *gin.Context) {
		list, err := h.service.List(c.Request.Context(), identityapi.Session(c).UserID)
		apperr.Write(c, list, err)
	})
	g.POST("/conversations/direct", func(c *gin.Context) {
		var req struct {
			User string `json:"user"`
		}
		// Limited, because this looks people up by number.
		if !h.sends.Allow("d:" + identityapi.Session(c).UserID) {
			apperr.Write(c, nil, apperr.TooMany())
		} else if apperr.Bind(c, &req) {
			conversation, err := h.service.Direct(c.Request.Context(), identityapi.Session(c), req.User)
			apperr.Write(c, conversation, err)
		}
	})
	g.GET("/conversations/:id", func(c *gin.Context) {
		roster, err := h.service.Roster(c.Request.Context(), identityapi.Session(c).UserID, c.Param("id"))
		apperr.Write(c, roster, err)
	})
	g.POST("/conversations/:id/messages", func(c *gin.Context) {
		var req chat.Outgoing
		session := identityapi.Session(c)
		if !h.sends.Allow(session.DeviceID) {
			apperr.Write(c, nil, apperr.TooMany())
		} else if apperr.Bind(c, &req) {
			req.ConversationID = c.Param("id")
			sent, err := h.service.Send(c.Request.Context(), session, req)
			apperr.Write(c, sent, err)
		}
	})
	g.GET("/inbox", func(c *gin.Context) {
		list, err := h.service.Inbox(c.Request.Context(), identityapi.Session(c).DeviceID)
		apperr.Write(c, list, err)
	})
	g.POST("/inbox/ack", func(c *gin.Context) {
		var req struct {
			MessageIDs []string `json:"message_ids"`
		}
		if apperr.Bind(c, &req) {
			apperr.Write(c, nil, h.service.Ack(c.Request.Context(), identityapi.Session(c).DeviceID, req.MessageIDs))
		}
	})
	block := func(on bool) gin.HandlerFunc {
		return func(c *gin.Context) {
			apperr.Write(c, nil, h.service.Block(c.Request.Context(), identityapi.Session(c).UserID, c.Param("id"), on))
		}
	}
	g.PUT("/users/:id/block", block(true))
	g.DELETE("/users/:id/block", block(false))
}
