/**
 * Pruebo que borrar fichas inactivas rechaza un cuerpo incompleto.
 *
 * @author Cristian Deysdayr Jiménez
 */
package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBorrarFichasInactivadasSinZip(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewAlmacenamientoHandler()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"descarga_ok":false,"confirmacion_1":"ELIMINAR","confirmacion_2":"ELIMINAR"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	h.BorrarFichasInactivadas(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("esperaba 400, llegó %d %s", w.Code, w.Body.String())
	}
}
