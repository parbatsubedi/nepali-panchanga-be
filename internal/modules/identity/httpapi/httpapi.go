// Package httpapi serves sign-up, sign-in and device management.
package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
)

const sessionKey = "session"

type Handler struct{ service *identity.Service }

func New(service *identity.Service) *Handler { return &Handler{service} }

// Token returns the bearer token of a request.
func Token(ginContext *gin.Context) string {
	token, _ := strings.CutPrefix(ginContext.GetHeader("Authorization"), "Bearer ")
	return token
}

// Session is the device that Require let through.
func Session(ginContext *gin.Context) identity.Session {
	stored, _ := ginContext.Get(sessionKey)
	session, _ := stored.(identity.Session)
	return session
}

// Require admits signed-in devices; with active set, only approved ones.
func Require(service *identity.Service, active bool) gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		session, err := service.Session(ginContext.Request.Context(), Token(ginContext))
		if err == nil && active && !session.Active() {
			err = apperr.New(403, "DEVICE_PENDING", "Approve this device from one already signed in")
		}
		if err != nil {
			apperr.Write(ginContext, nil, err)
			return
		}
		ginContext.Set(sessionKey, session)
	}
}

// origin keeps where the request came from, for the activity record.
func origin(ginContext *gin.Context) {
	ginContext.Request = ginContext.Request.WithContext(identity.WithOrigin(ginContext.Request.Context(),
		identity.Origin{IP: ginContext.ClientIP(), UserAgent: ginContext.Request.UserAgent()}))
}

func (handler *Handler) activity(ginContext *gin.Context, query identity.ActivityQuery) {
	query.Before, _ = strconv.ParseInt(ginContext.Query("before"), 10, 64)
	entries, err := handler.service.Activity(ginContext.Request.Context(), query)
	apperr.Write(ginContext, entries, err)
}

func (handler *Handler) Register(router gin.IRouter) {
	router = router.Group("", origin)
	router.GET("/country-codes", func(ginContext *gin.Context) {
		codes, err := handler.service.CountryCodes(ginContext.Request.Context())
		apperr.Write(ginContext, codes, err)
	})
	router.GET("/me/activity", Require(handler.service, true), func(ginContext *gin.Context) {
		handler.activity(ginContext, identity.ActivityQuery{UserID: Session(ginContext).UserID})
	})
	auth := router.Group("/auth", apperr.NewLimiter(40, time.Minute).PerIP())
	auth.POST("/username", handler.suggestUsername)
	auth.POST("/email/start", handler.startEmail)
	auth.POST("/email/verify", handler.verifyEmail)
	auth.POST("/email/register", handler.registerEmail)
	auth.POST("/google/register", handler.registerGoogle)
	auth.POST("/challenge", handler.challenge)
	auth.POST("/login", handler.login)
	auth.POST("/reset-identity", handler.reset)
	auth.POST("/logout", Require(handler.service, false), func(ginContext *gin.Context) {
		err := handler.service.Logout(ginContext.Request.Context(), Token(ginContext), Session(ginContext))
		if err == nil {
			handler.service.Events.Disconnect(Session(ginContext).DeviceID)
		}
		apperr.Write(ginContext, nil, err)
	})

	router.GET("/me", Require(handler.service, false), func(ginContext *gin.Context) {
		account, err := handler.service.Account(ginContext.Request.Context(), Session(ginContext).UserID)
		apperr.Write(ginContext, account, err)
	})
	router.PUT("/me", Require(handler.service, true), func(ginContext *gin.Context) {
		var request identity.Name
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.service.Rename(ginContext.Request.Context(), Session(ginContext).UserID, request))
		}
	})
	handler.registerRoles(router)
	devices := router.Group("/devices", Require(handler.service, true))
	devices.POST("/:id/approve", handler.approve)
	devices.DELETE("/:id", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.service.Revoke(ginContext.Request.Context(), Session(ginContext), ginContext.Param("id")))
	})
}

func (handler *Handler) suggestUsername(ginContext *gin.Context) {
	var request identity.Name
	if apperr.Bind(ginContext, &request) {
		username, err := handler.service.SuggestUsername(ginContext.Request.Context(), request)
		apperr.Write(ginContext, gin.H{"username": username}, err)
	}
}

func (handler *Handler) startEmail(ginContext *gin.Context) {
	var request struct {
		Phone string `json:"phone"`
		Email string `json:"email"`
	}
	if apperr.Bind(ginContext, &request) {
		id, err := handler.service.StartEmail(ginContext.Request.Context(), request.Phone, request.Email)
		apperr.Write(ginContext, gin.H{"registration_id": id}, err)
	}
}

func (handler *Handler) verifyEmail(ginContext *gin.Context) {
	var request struct {
		RegistrationID string `json:"registration_id" binding:"required"`
		EmailCode      string `json:"email_code" binding:"required"`
	}
	if apperr.Bind(ginContext, &request) {
		err := handler.service.VerifyEmail(ginContext.Request.Context(), request.RegistrationID, request.EmailCode)
		apperr.Write(ginContext, gin.H{}, err)
	}
}

func (handler *Handler) registerEmail(ginContext *gin.Context) {
	var request identity.EmailRegistration
	if apperr.Bind(ginContext, &request) {
		result, err := handler.service.RegisterEmail(ginContext.Request.Context(), request)
		apperr.Write(ginContext, result, err)
	}
}

func (handler *Handler) registerGoogle(ginContext *gin.Context) {
	var request identity.GoogleRegistration
	if apperr.Bind(ginContext, &request) {
		result, err := handler.service.RegisterGoogle(ginContext.Request.Context(), request)
		apperr.Write(ginContext, result, err)
	}
}

func (handler *Handler) challenge(ginContext *gin.Context) {
	var request struct {
		DeviceID string `json:"device_id"`
	}
	if apperr.Bind(ginContext, &request) {
		nonce, err := handler.service.Challenge(ginContext.Request.Context(), request.DeviceID)
		apperr.Write(ginContext, gin.H{"nonce": nonce}, err)
	}
}

func (handler *Handler) login(ginContext *gin.Context) {
	var request identity.Login
	if apperr.Bind(ginContext, &request) {
		result, err := handler.service.SignIn(ginContext.Request.Context(), request)
		apperr.Write(ginContext, result, err)
	}
}

func (handler *Handler) reset(ginContext *gin.Context) {
	var request struct {
		identity.Credential
		IdentityKey []byte             `json:"identity_key"`
		Device      identity.NewDevice `json:"device"`
	}
	if apperr.Bind(ginContext, &request) {
		result, err := handler.service.Reset(ginContext.Request.Context(), request.Credential, request.IdentityKey, request.Device)
		apperr.Write(ginContext, result, err)
	}
}

func (handler *Handler) approve(ginContext *gin.Context) {
	var request struct {
		IdentitySignature []byte `json:"identity_signature"`
	}
	if apperr.Bind(ginContext, &request) {
		apperr.Write(ginContext, nil, handler.service.Approve(ginContext.Request.Context(), Session(ginContext), ginContext.Param("id"), request.IdentitySignature))
	}
}
