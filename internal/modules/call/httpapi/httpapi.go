// Package httpapi serves calls and the LiveKit webhook.
package httpapi

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/call"
	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/platform/apperr"
)

type Handler struct {
	service *call.Service
	auth    gin.HandlerFunc
}

func New(service *call.Service, accounts *identity.Service) *Handler {
	return &Handler{service, identityapi.Require(accounts, true)}
}

func (h *Handler) Register(r gin.IRouter) {
	// The webhook proves itself with LiveKit's signature, not a session.
	r.POST("/livekit/webhook", h.webhook)

	g := r.Group("", h.auth)
	g.POST("/conversations/:id/calls", func(c *gin.Context) {
		var req struct {
			Video bool `json:"video"`
		}
		if apperr.Bind(c, &req) {
			started, err := h.service.Start(c.Request.Context(), identityapi.Session(c), c.Param("id"), req.Video)
			apperr.Write(c, started, err)
		}
	})
	g.GET("/conversations/:id/calls/active", func(c *gin.Context) {
		running, err := h.service.Active(c.Request.Context(), identityapi.Session(c).UserID, c.Param("id"))
		apperr.Write(c, gin.H{"call": running}, err)
	})
	g.POST("/calls/:id/token", func(c *gin.Context) {
		ticket, err := h.service.Join(c.Request.Context(), identityapi.Session(c), c.Param("id"))
		apperr.Write(c, ticket, err)
	})
	g.POST("/calls/:id/decline", func(c *gin.Context) {
		apperr.Write(c, nil, h.service.Decline(c.Request.Context(), identityapi.Session(c), c.Param("id")))
	})
	g.POST("/calls/:id/end", func(c *gin.Context) {
		apperr.Write(c, nil, h.service.End(c.Request.Context(), identityapi.Session(c), c.Param("id")))
	})
}

func (h *Handler) webhook(c *gin.Context) {
	if h.service.Media == nil {
		apperr.Write(c, nil, apperr.NotFound())
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, apperr.MaxBody))
	if err != nil {
		apperr.Write(c, nil, apperr.Invalid("Unreadable body"))
		return
	}
	event, err := h.service.Media.Webhook(c.GetHeader("Authorization"), body)
	if err != nil {
		apperr.Write(c, nil, apperr.Unauthorized())
		return
	}
	if event.Event == "participant_joined" {
		err = h.service.Joined(c.Request.Context(), event.Room.Name, event.Participant.Identity)
	}
	apperr.Write(c, nil, err)
}
