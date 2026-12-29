// Package httpapi serves sign-up, sign-in and device management.
package httpapi

import (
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
func Token(c *gin.Context) string {
	token, _ := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	return token
}

// Session is the device that Require let through.
func Session(c *gin.Context) identity.Session {
	s, _ := c.Get(sessionKey)
	session, _ := s.(identity.Session)
	return session
}

// Require admits signed-in devices; with active set, only approved ones.
func Require(service *identity.Service, active bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, err := service.Session(c.Request.Context(), Token(c))
		if err == nil && active && !session.Active() {
			err = apperr.New(403, "DEVICE_PENDING", "Approve this device from one already signed in")
		}
		if err != nil {
			apperr.Write(c, nil, err)
			return
		}
		c.Set(sessionKey, session)
	}
}

func (h *Handler) Register(r gin.IRouter) {
	auth := r.Group("/auth", apperr.NewLimiter(20, time.Minute).PerIP())
	auth.POST("/phone/start", h.startPhone)
	auth.POST("/phone/register", h.registerPhone)
	auth.POST("/google/register", h.registerGoogle)
	auth.POST("/challenge", h.challenge)
	auth.POST("/login", h.login)
	auth.POST("/reset-identity", h.reset)
	auth.POST("/logout", Require(h.service, false), func(c *gin.Context) {
		err := h.service.Logout(c.Request.Context(), Token(c))
		if err == nil {
			h.service.Events.Disconnect(Session(c).DeviceID)
		}
		apperr.Write(c, nil, err)
	})

	r.GET("/me", Require(h.service, false), func(c *gin.Context) {
		account, err := h.service.Account(c.Request.Context(), Session(c).UserID)
		apperr.Write(c, account, err)
	})
	devices := r.Group("/devices", Require(h.service, true))
	devices.POST("/:id/approve", h.approve)
	devices.DELETE("/:id", func(c *gin.Context) {
		apperr.Write(c, nil, h.service.Revoke(c.Request.Context(), Session(c), c.Param("id")))
	})
}

func (h *Handler) startPhone(c *gin.Context) {
	var req struct {
		Phone string `json:"phone"`
		Email string `json:"email"`
	}
	if apperr.Bind(c, &req) {
		id, err := h.service.StartPhone(c.Request.Context(), req.Phone, req.Email)
		apperr.Write(c, gin.H{"registration_id": id}, err)
	}
}

func (h *Handler) registerPhone(c *gin.Context) {
	var req identity.PhoneRegistration
	if apperr.Bind(c, &req) {
		result, err := h.service.RegisterPhone(c.Request.Context(), req)
		apperr.Write(c, result, err)
	}
}

func (h *Handler) registerGoogle(c *gin.Context) {
	var req identity.GoogleRegistration
	if apperr.Bind(c, &req) {
		result, err := h.service.RegisterGoogle(c.Request.Context(), req)
		apperr.Write(c, result, err)
	}
}

func (h *Handler) challenge(c *gin.Context) {
	var req struct {
		DeviceID string `json:"device_id"`
	}
	if apperr.Bind(c, &req) {
		nonce, err := h.service.Challenge(c.Request.Context(), req.DeviceID)
		apperr.Write(c, gin.H{"nonce": nonce}, err)
	}
}

func (h *Handler) login(c *gin.Context) {
	var req identity.Login
	if apperr.Bind(c, &req) {
		result, err := h.service.SignIn(c.Request.Context(), req)
		apperr.Write(c, result, err)
	}
}

func (h *Handler) reset(c *gin.Context) {
	var req struct {
		identity.Credential
		IdentityKey []byte             `json:"identity_key"`
		Device      identity.NewDevice `json:"device"`
	}
	if apperr.Bind(c, &req) {
		result, err := h.service.Reset(c.Request.Context(), req.Credential, req.IdentityKey, req.Device)
		apperr.Write(c, result, err)
	}
}

func (h *Handler) approve(c *gin.Context) {
	var req struct {
		IdentitySignature []byte `json:"identity_signature"`
	}
	if apperr.Bind(c, &req) {
		apperr.Write(c, nil, h.service.Approve(c.Request.Context(), Session(c), c.Param("id"), req.IdentitySignature))
	}
}
