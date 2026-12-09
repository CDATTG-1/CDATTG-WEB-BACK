package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sena/cdattg-web-golang/database"
	"github.com/sena/cdattg-web-golang/services"
)

const (
	limiteBaseDatosBytes = 500 * 1024 * 1024
	limiteArchivosBytes  = 1024 * 1024 * 1024
)

type almacenamientoRecurso struct {
	Clave          string `json:"clave"`
	Nombre         string `json:"nombre"`
	IncluidoBytes  int64  `json:"incluido_bytes"`
	ConsumidoBytes int64  `json:"consumido_bytes"`
}

type almacenamientoRespuesta struct {
	ActualizadoEn string                  `json:"actualizado_en"`
	Recursos      []almacenamientoRecurso `json:"recursos"`
}

type AlmacenamientoHandler struct{}

func NewAlmacenamientoHandler() *AlmacenamientoHandler {
	return &AlmacenamientoHandler{}
}

// FichasInactivadas lista las fichas apagadas a mano y las que se apagaron por fecha.
func (h *AlmacenamientoHandler) FichasInactivadas(c *gin.Context) {
	rows, err := services.ListarFichasInactivas()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudieron leer las fichas inactivas"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": len(rows)})
}

// ZipFichasInactivadas entrega el ZIP con el Excel de esas fichas.
func (h *AlmacenamientoHandler) ZipFichasInactivadas(c *gin.Context) {
	data, err := services.ZipFichasInactivas()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo armar el ZIP"})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="fichas-inactivas.zip"`)
	c.Data(http.StatusOK, "application/zip", data)
}

// BorrarFichasInactivadas archiva esas fichas solo si ya se guardó el ZIP y se confirmó dos veces.
func (h *AlmacenamientoHandler) BorrarFichasInactivadas(c *gin.Context) {
	var req services.BorrarFichasInactivasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	res, err := services.BorrarFichasInactivas(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

// Get devuelve lo que Supabase asigna y lo consumido ahora mismo.
func (h *AlmacenamientoHandler) Get(c *gin.Context) {
	recursos := make([]almacenamientoRecurso, 0, 3)
	if disco, ok := usoDiscoSupabase(); ok {
		recursos = append(recursos, disco)
	}
	recursos = append(recursos,
		almacenamientoRecurso{
			Clave:          "base",
			Nombre:         "Base de datos",
			IncluidoBytes:  limiteBaseDatosBytes,
			ConsumidoBytes: tamanoBaseDatos(),
		},
		almacenamientoRecurso{
			Clave:          "archivos",
			Nombre:         "Archivos",
			IncluidoBytes:  limiteArchivosBytes,
			ConsumidoBytes: tamanoArchivos(),
		},
	)
	c.JSON(http.StatusOK, gin.H{"data": almacenamientoRespuesta{
		ActualizadoEn: time.Now().Format(time.RFC3339),
		Recursos:      recursos,
	}})
}

func tamanoBaseDatos() int64 {
	var bytes int64
	err := database.GetDB().Raw("SELECT pg_database_size(current_database())").Scan(&bytes).Error
	if err != nil {
		return 0
	}
	return bytes
}

func tamanoArchivos() int64 {
	var bytes int64
	err := database.GetDB().Raw(
		"SELECT COALESCE(SUM((metadata->>'size')::bigint), 0) FROM storage.objects",
	).Scan(&bytes).Error
	if err != nil {
		return 0
	}
	return bytes
}

type discoSupabase struct {
	Metrics struct {
		FsSizeBytes int64 `json:"fs_size_bytes"`
		FsUsedBytes int64 `json:"fs_used_bytes"`
	} `json:"metrics"`
}

func usoDiscoSupabase() (almacenamientoRecurso, bool) {
	token := strings.TrimSpace(os.Getenv("SUPABASE_ACCESS_TOKEN"))
	ref := strings.TrimSpace(os.Getenv("SUPABASE_PROJECT_REF"))
	if token == "" || ref == "" {
		return almacenamientoRecurso{}, false
	}
	req, err := http.NewRequest(http.MethodGet, "https://api.supabase.com/v1/projects/"+ref+"/config/disk/util", nil)
	if err != nil {
		return almacenamientoRecurso{}, false
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return almacenamientoRecurso{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return almacenamientoRecurso{}, false
	}
	var disco discoSupabase
	if err := json.NewDecoder(resp.Body).Decode(&disco); err != nil {
		return almacenamientoRecurso{}, false
	}
	if disco.Metrics.FsSizeBytes <= 0 {
		return almacenamientoRecurso{}, false
	}
	return almacenamientoRecurso{
		Clave:          "disco",
		Nombre:         "Disco",
		IncluidoBytes:  disco.Metrics.FsSizeBytes,
		ConsumidoBytes: disco.Metrics.FsUsedBytes,
	}, true
}
