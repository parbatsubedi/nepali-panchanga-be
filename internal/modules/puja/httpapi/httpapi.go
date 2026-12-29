// Package httpapi serves pujas and their invites.
package httpapi

import (
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/modules/puja"
	"nepali-panchanga-be/internal/platform/apperr"
)

type Handler struct {
	service *puja.Service
	auth    gin.HandlerFunc
	joins   *apperr.Limiter
}

func New(service *puja.Service, accounts *identity.Service) *Handler {
	return &Handler{service, identityapi.Require(accounts, true), apperr.NewLimiter(20, time.Minute)}
}

func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/pujas", h.auth)
	g.POST("", func(c *gin.Context) {
		var req puja.Input
		if apperr.Bind(c, &req) {
			p, err := h.service.Create(c.Request.Context(), identityapi.Session(c), req)
			apperr.Write(c, p, err)
		}
	})
	g.GET("", func(c *gin.Context) {
		list, err := h.service.List(c.Request.Context(), identityapi.Session(c).UserID)
		apperr.Write(c, list, err)
	})
	g.POST("/join", func(c *gin.Context) {
		var req struct {
			Code string `json:"code"`
		}
		if !h.joins.Allow(identityapi.Session(c).UserID) {
			apperr.Write(c, nil, apperr.TooMany())
		} else if apperr.Bind(c, &req) {
			p, err := h.service.Join(c.Request.Context(), identityapi.Session(c), req.Code)
			apperr.Write(c, p, err)
		}
	})
	g.GET("/:id", func(c *gin.Context) {
		p, err := h.service.Get(c.Request.Context(), identityapi.Session(c).UserID, c.Param("id"))
		apperr.Write(c, p, err)
	})
	g.PATCH("/:id", func(c *gin.Context) {
		var req puja.Input
		if apperr.Bind(c, &req) {
			p, err := h.service.Update(c.Request.Context(), identityapi.Session(c), c.Param("id"), req)
			apperr.Write(c, p, err)
		}
	})
	g.POST("/:id/members", func(c *gin.Context) {
		var req struct {
			Users []string `json:"users"`
		}
		if apperr.Bind(c, &req) {
			apperr.Write(c, nil, h.service.Add(c.Request.Context(), identityapi.Session(c), c.Param("id"), req.Users))
		}
	})
	g.DELETE("/:id/members/:user", func(c *gin.Context) {
		apperr.Write(c, nil, h.service.Remove(c.Request.Context(), identityapi.Session(c), c.Param("id"), c.Param("user")))
	})
	g.PUT("/:id/members/:user/role", func(c *gin.Context) {
		var req struct {
			Role string `json:"role"`
		}
		if apperr.Bind(c, &req) {
			apperr.Write(c, nil, h.service.SetRole(c.Request.Context(), identityapi.Session(c), c.Param("id"), c.Param("user"), req.Role))
		}
	})
	g.POST("/:id/invites", func(c *gin.Context) {
		req := struct {
			MaxUses int `json:"max_uses"`
			Hours   int `json:"expires_in_hours"`
		}{100, 72}
		if apperr.Bind(c, &req) {
			invite, err := h.service.NewInvite(c.Request.Context(), identityapi.Session(c), c.Param("id"), req.MaxUses, req.Hours)
			apperr.Write(c, invite, err)
		}
	})
	g.DELETE("/:id/invites/:invite", func(c *gin.Context) {
		apperr.Write(c, nil, h.service.RevokeInvite(c.Request.Context(), identityapi.Session(c), c.Param("id"), c.Param("invite")))
	})
}
