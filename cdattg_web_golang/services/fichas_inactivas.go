/**
 * Lista, respalda y archiva las fichas inactivas, a mano o por fecha.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"errors"
	"time"

	"github.com/sena/cdattg-web-golang/database"
	"github.com/xuri/excelize/v2"
)

const fraseBorrarFichas = "ELIMINAR"

// Misma regla que SincronizarVigencia: el override manual gana; si no hay, manda la fecha.
const whereFichaInactiva = `
	fc.deleted_at IS NULL
	AND (
		CASE
			WHEN fc.status_manual IS NOT NULL THEN fc.status_manual
			WHEN fc.fecha_fin IS NOT NULL AND fc.fecha_fin::date < CURRENT_DATE THEN false
			WHEN fc.fecha_inicio IS NOT NULL AND fc.fecha_inicio::date > CURRENT_DATE THEN false
			ELSE true
		END
	) = false`

const fromFichaInactiva = `
	FROM fichas_caracterizacion fc
	LEFT JOIN programas_formacion pf ON pf.id = fc.programa_formacion_id AND pf.deleted_at IS NULL
	LEFT JOIN sedes s ON s.id = fc.sede_id AND s.deleted_at IS NULL
	LEFT JOIN jornadas j ON j.id = fc.jornada_id AND j.deleted_at IS NULL
	LEFT JOIN instructors i ON i.id = fc.instructor_id AND i.deleted_at IS NULL
	WHERE ` + whereFichaInactiva

// FichaInactiva es una ficha apagada, con los datos que se muestran y se guardan.
type FichaInactiva struct {
	ID          uint   `json:"id"`
	Ficha       string `json:"ficha"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Programa    string `json:"programa"`
	Sede        string `json:"sede"`
	Jornada     string `json:"jornada"`
	Instructor  string `json:"instructor"`
	FechaInicio string `json:"fecha_inicio"`
	FechaFin    string `json:"fecha_fin"`
	Origen      string `json:"origen"`
	TotalHoras  string `json:"total_horas"`
}

type BorrarFichasInactivasRequest struct {
	DescargaOk    bool   `json:"descarga_ok"`
	Confirmacion1 string `json:"confirmacion_1"`
	Confirmacion2 string `json:"confirmacion_2"`
}

type BorrarFichasInactivasResponse struct {
	Eliminadas int64 `json:"eliminadas"`
}

const selectFichaInactiva = `
	SELECT fc.id,
	       fc.ficha,
	       COALESCE(NULLIF(BTRIM(fc.nombre), ''), '') AS nombre,
	       CASE fc.tipo_formacion
	           WHEN 'MEDIA_TECNICA' THEN 'Media técnica'
	           WHEN 'FORMACION_COMPLEMENTARIA' THEN 'Complementaria'
	           ELSE 'Regular'
	       END AS tipo,
	       COALESCE(pf.nombre, '') AS programa,
	       COALESCE(s.nombre, '') AS sede,
	       COALESCE(j.nombre, '') AS jornada,
	       COALESCE(i.nombre_completo_cache, '') AS instructor,
	       COALESCE(to_char(fc.fecha_inicio, 'YYYY-MM-DD'), '') AS fecha_inicio,
	       COALESCE(to_char(fc.fecha_fin, 'YYYY-MM-DD'), '') AS fecha_fin,
	       CASE WHEN fc.status_manual IS NOT NULL THEN 'Manual' ELSE 'Por fecha' END AS origen,
	       COALESCE(fc.total_horas::text, '') AS total_horas
	` + fromFichaInactiva + `
	ORDER BY fc.ficha`

// ListarFichasInactivas trae las fichas apagadas a mano y las que vencieron por fecha.
func ListarFichasInactivas() ([]FichaInactiva, error) {
	var rows []FichaInactiva
	err := database.GetDB().Raw(selectFichaInactiva).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []FichaInactiva{}
	}
	return rows, nil
}

// ZipFichasInactivas arma el ZIP con el Excel de esas fichas.
func ZipFichasInactivas() ([]byte, error) {
	rows, err := ListarFichasInactivas()
	if err != nil {
		return nil, err
	}
	return zipDeFichasInactivas(rows)
}

func validarBorrarFichasInactivas(req BorrarFichasInactivasRequest) error {
	if !req.DescargaOk {
		return errors.New("debe guardar la copia ZIP antes de eliminar")
	}
	if req.Confirmacion1 != fraseBorrarFichas || req.Confirmacion2 != fraseBorrarFichas {
		return errors.New("escriba ELIMINAR en las dos confirmaciones")
	}
	return nil
}

// BorrarFichasInactivas archiva las fichas inactivas. Las personas siguen en el sistema.
func BorrarFichasInactivas(req BorrarFichasInactivasRequest) (*BorrarFichasInactivasResponse, error) {
	if err := validarBorrarFichasInactivas(req); err != nil {
		return nil, err
	}
	res := database.GetDB().Exec(`
		UPDATE fichas_caracterizacion AS fc
		SET deleted_at = ?, updated_at = ?
		WHERE `+whereFichaInactiva, time.Now(), time.Now())
	if res.Error != nil {
		return nil, res.Error
	}
	return &BorrarFichasInactivasResponse{Eliminadas: res.RowsAffected}, nil
}

var cabeceraExcelFichas = []string{
	"ficha", "nombre", "tipo", "programa", "sede", "jornada",
	"instructor", "fecha_inicio", "fecha_fin", "origen", "total_horas",
}

func filaExcelFicha(f FichaInactiva) []string {
	return []string{
		f.Ficha, f.Nombre, f.Tipo, f.Programa, f.Sede, f.Jornada,
		f.Instructor, f.FechaInicio, f.FechaFin, f.Origen, f.TotalHoras,
	}
}

func excelDeFichasInactivas(rows []FichaInactiva) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	hoja := "Fichas inactivas"
	nombre := f.GetSheetName(0)
	_ = f.SetSheetName(nombre, hoja)
	for c, titulo := range cabeceraExcelFichas {
		celda, _ := excelize.CoordinatesToCellName(c+1, 1)
		_ = f.SetCellValue(hoja, celda, titulo)
	}
	for i := range rows {
		vals := filaExcelFicha(rows[i])
		for c, v := range vals {
			celda, _ := excelize.CoordinatesToCellName(c+1, i+2)
			_ = f.SetCellValue(hoja, celda, v)
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func zipDeFichasInactivas(rows []FichaInactiva) ([]byte, error) {
	xlsx, err := excelDeFichasInactivas(rows)
	if err != nil {
		return nil, err
	}
	return zipConExcel("fichas-inactivas.xlsx", xlsx)
}
