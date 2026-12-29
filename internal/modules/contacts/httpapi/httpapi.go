// Package httpapi serves the contact list.
package httpapi

import (
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/contacts"
	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/platform/apperr"
)

type Handler struct {
	contactService *contacts.Service
	authenticate   gin.HandlerFunc
	requests       *apperr.Limiter
	searches       *apperr.Limiter
}

func New(contactService *contacts.Service, accounts *identity.Service) *Handler {
	return &Handler{contactService, identityapi.Require(accounts, true), apperr.NewLimiter(20, time.Minute), apperr.NewLimiter(30, time.Minute)}
}

func (handler *Handler) Register(router gin.IRouter) {
	router.GET("/users", handler.authenticate, func(ginContext *gin.Context) {
		userID := identityapi.Session(ginContext).UserID
		if !handler.searches.Allow(userID) {
			apperr.Write(ginContext, nil, apperr.TooMany())
			return
		}
		found, err := handler.contactService.Search(ginContext.Request.Context(), userID, ginContext.Query("q"))
		apperr.Write(ginContext, found, err)
	})
	group := router.Group("/contacts", handler.authenticate)
	group.GET("", func(ginContext *gin.Context) {
		list, err := handler.contactService.List(ginContext.Request.Context(), identityapi.Session(ginContext).UserID)
		apperr.Write(ginContext, list, err)
	})
	group.POST("", func(ginContext *gin.Context) {
		var request struct {
			Username string `json:"username"`
		}
		// Limited, so usernames cannot be tried in bulk.
		if !handler.requests.Allow(identityapi.Session(ginContext).UserID) {
			apperr.Write(ginContext, nil, apperr.TooMany())
		} else if apperr.Bind(ginContext, &request) {
			contact, err := handler.contactService.Request(ginContext.Request.Context(), identityapi.Session(ginContext), request.Username)
			apperr.Write(ginContext, contact, err)
		}
	})
	group.POST("/:user/accept", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.contactService.Accept(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("user")))
	})
	group.DELETE("/:user", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.contactService.Remove(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("user")))
	})
}
