package handlers

import (
	"net/http"

	"github.com/akshaym-5/go-url-shortener/internal/shortener"
	"github.com/akshaym-5/go-url-shortener/pkg/utils"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *shortener.Service
}

func NewHandler(svc *shortener.Service) *Handler {
	return &Handler{svc: svc}
}

type createReq struct {
	Original    string `json:"original_url" binding:"required,url"`
	CustomAlias string `json:"custom_alias"`
}

type createResp struct {
	ShortURL string `json:"short_url"`
}

func (h *Handler) CreateShortURL(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.PrepareResponse(nil, err.Error(), http.StatusBadRequest))
		return
	}

	short, err := h.svc.Create(c.Request.Context(), req.Original, req.CustomAlias)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.PrepareResponse(nil, err.Error(), http.StatusInternalServerError))
		return
	}
	c.JSON(http.StatusOK, utils.PrepareResponse(createResp{ShortURL: short}, nil, http.StatusCreated))
}

func (h *Handler) DeleteShortURL(c *gin.Context) {
	id := c.Param("id")
	err := h.svc.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.PrepareResponse("SUCCESS", nil, http.StatusOK))
}

func (h *Handler) Redirect(c *gin.Context) {
	id := c.Param("id")
	orig, err := h.svc.Resolve(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.PrepareResponse(nil, err.Error(), http.StatusInternalServerError))
		return
	}
	if orig == "" {
		c.JSON(http.StatusNotFound, utils.PrepareResponse(nil, "NOT FOUND", http.StatusNotFound))
		return
	}
	c.Redirect(http.StatusFound, orig)
}
