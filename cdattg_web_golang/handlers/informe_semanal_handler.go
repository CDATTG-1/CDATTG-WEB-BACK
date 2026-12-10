package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/services"
	"gorm.io/gorm"
)

type InformeSemanalHandler struct {
	svc services.InformeSemanalService
}

func NewInformeSemanalHandler() *InformeSemanalHandler {
	return &InformeSemanalHandler{svc: services.NewInformeSemanalService()}
}

func (h *InformeSemanalHandler) Get(c *gin.Context) {
	informe, err := h.svc.Consultar()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No fue posible armar el informe semanal."})
		return
	}
	c.JSON(http.StatusOK, informe)
}

type correoInformeBody struct {
	Correo string `json:"correo"`
}

func (h *InformeSemanalHandler) CrearCorreo(c *gin.Context) {
	var body correoInformeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Escribe el correo."})
		return
	}
	fila, err := h.svc.CrearCorreo(body.Correo)
	if err != nil {
		responderErrorCorreo(c, err)
		return
	}
	c.JSON(http.StatusCreated, fila)
}

func (h *InformeSemanalHandler) ActualizarCorreo(c *gin.Context) {
	id, ok := idCorreo(c)
	if !ok {
		return
	}
	var body correoInformeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Escribe el correo."})
		return
	}
	fila, err := h.svc.ActualizarCorreo(id, body.Correo)
	if err != nil {
		responderErrorCorreo(c, err)
		return
	}
	c.JSON(http.StatusOK, fila)
}

func (h *InformeSemanalHandler) EliminarCorreo(c *gin.Context) {
	id, ok := idCorreo(c)
	if !ok {
		return
	}
	if err := h.svc.EliminarCorreo(id); err != nil {
		responderErrorCorreo(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func idCorreo(c *gin.Context) (uint, bool) {
	n, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El correo no existe."})
		return 0, false
	}
	return uint(n), true
}

func responderErrorCorreo(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrCorreoInvalido):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, repositories.ErrCorreoRepetido):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "El correo no existe."})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No fue posible guardar el correo."})
	}
}
