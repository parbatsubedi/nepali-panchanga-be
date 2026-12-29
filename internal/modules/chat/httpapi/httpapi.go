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

func (handler *Handler) Register(router gin.IRouter) {
	group := router.Group("", handler.auth)
	group.GET("/conversations", func(ginContext *gin.Context) {
		list, err := handler.service.List(ginContext.Request.Context(), identityapi.Session(ginContext).UserID)
		apperr.Write(ginContext, list, err)
	})
	group.POST("/conversations/direct", func(ginContext *gin.Context) {
		var request struct {
			User string `json:"user"`
		}
		// Limited, because this looks people up by number.
		if !handler.sends.Allow("d:" + identityapi.Session(ginContext).UserID) {
			apperr.Write(ginContext, nil, apperr.TooMany())
		} else if apperr.Bind(ginContext, &request) {
			conversation, err := handler.service.Direct(ginContext.Request.Context(), identityapi.Session(ginContext), request.User)
			apperr.Write(ginContext, conversation, err)
		}
	})
	group.GET("/conversations/:id", func(ginContext *gin.Context) {
		roster, err := handler.service.Roster(ginContext.Request.Context(), identityapi.Session(ginContext).UserID, ginContext.Param("id"))
		apperr.Write(ginContext, roster, err)
	})
	group.POST("/conversations/:id/messages", func(ginContext *gin.Context) {
		var request chat.Outgoing
		session := identityapi.Session(ginContext)
		if !handler.sends.Allow(session.DeviceID) {
			apperr.Write(ginContext, nil, apperr.TooMany())
		} else if apperr.Bind(ginContext, &request) {
			request.ConversationID = ginContext.Param("id")
			sent, err := handler.service.Send(ginContext.Request.Context(), session, request)
			apperr.Write(ginContext, sent, err)
		}
	})
	group.GET("/inbox", func(ginContext *gin.Context) {
		list, err := handler.service.Inbox(ginContext.Request.Context(), identityapi.Session(ginContext).DeviceID)
		apperr.Write(ginContext, list, err)
	})
	group.POST("/inbox/ack", func(ginContext *gin.Context) {
		var request struct {
			MessageIDs []string `json:"message_ids"`
		}
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.service.Ack(ginContext.Request.Context(), identityapi.Session(ginContext).DeviceID, request.MessageIDs))
		}
	})
	block := func(blocked bool) gin.HandlerFunc {
		return func(ginContext *gin.Context) {
			apperr.Write(ginContext, nil, handler.service.Block(ginContext.Request.Context(), identityapi.Session(ginContext).UserID, ginContext.Param("id"), blocked))
		}
	}
	group.PUT("/users/:id/block", block(true))
	group.DELETE("/users/:id/block", block(false))
}
