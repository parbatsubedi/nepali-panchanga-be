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

func (handler *Handler) Register(router gin.IRouter) {
	// The webhook proves itself with LiveKit's signature, not a session.
	router.POST("/livekit/webhook", handler.webhook)

	group := router.Group("", handler.auth)
	group.POST("/conversations/:id/calls", func(ginContext *gin.Context) {
		var request struct {
			Video bool `json:"video"`
		}
		if apperr.Bind(ginContext, &request) {
			started, err := handler.service.Start(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), request.Video)
			apperr.Write(ginContext, started, err)
		}
	})
	group.GET("/conversations/:id/calls/active", func(ginContext *gin.Context) {
		running, err := handler.service.Active(ginContext.Request.Context(), identityapi.Session(ginContext).UserID, ginContext.Param("id"))
		apperr.Write(ginContext, gin.H{"call": running}, err)
	})
	group.POST("/calls/:id/token", func(ginContext *gin.Context) {
		ticket, err := handler.service.Join(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"))
		apperr.Write(ginContext, ticket, err)
	})
	group.POST("/calls/:id/decline", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.service.Decline(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id")))
	})
	group.POST("/calls/:id/leave", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.service.Leave(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id")))
	})
	group.POST("/calls/:id/end", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.service.End(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id")))
	})
}

func (handler *Handler) webhook(ginContext *gin.Context) {
	if handler.service.Media == nil {
		apperr.Write(ginContext, nil, apperr.NotFound())
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(ginContext.Writer, ginContext.Request.Body, apperr.MaxBody))
	if err != nil {
		apperr.Write(ginContext, nil, apperr.Invalid("Unreadable body"))
		return
	}
	event, err := handler.service.Media.Webhook(ginContext.GetHeader("Authorization"), body)
	if err != nil {
		apperr.Write(ginContext, nil, apperr.Unauthorized())
		return
	}
	switch event.Event {
	case "participant_joined":
		err = handler.service.Joined(ginContext.Request.Context(), event.Room.Name, event.Participant.Identity)
	case "participant_left":
		err = handler.service.Left(ginContext.Request.Context(), event.Room.Name, event.Participant.Identity)
	}
	apperr.Write(ginContext, nil, err)
}
