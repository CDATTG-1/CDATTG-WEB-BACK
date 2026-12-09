/**
 * Arma el Excel del respaldo: un resumen y una hoja por ficha con sus registros.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sena/cdattg-web-golang/database"
	"github.com/xuri/excelize/v2"
)

type aprendizRespaldo struct {
	FichaID   uint
	Documento string
	Nombre    string
	Estado    string
	Oculto    string
}

type asistenciaRespaldo struct {
	FichaID     uint
	Fecha       string
	Documento   string
	Nombre      string
	Estado      string
	Ingreso     string
	Salida      string
	Oculto      string
	Observacion string
}

type diaFichaRespaldo struct {
	FichaID uint
	DiaID   uint
}

type pausaFormacion struct {
	FichaID uint
	SedeID  uint
	Inicio  string
	Fin     string
	Motivo  string
}

type rangoReporte struct {
	Desde string
	Hasta string
	Nota  string
}

type filaAsistenciaExcel struct {
	Fecha       string
	Dia         string
	Documento   string
	Nombre      string
	Asistio     string
	Estado      string
	Ingreso     string
	Salida      string
	Oculto      string
	Observacion string
}

var cabeceraExcelFichas = []string{
	"ficha", "nombre", "tipo", "programa", "sede", "jornada",
	"instructor", "fecha_inicio", "fecha_fin", "origen", "total_horas",
}

var cabeceraAprendices = []string{"documento", "nombre", "estado", "oculto_en_asistencia"}

var cabeceraAsistencias = []string{
	"fecha", "dia", "documento", "nombre", "asistio", "estado", "ingreso", "salida", "oculto_en_asistencia", "observacion",
}

var nombresDia = []string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"}

func listarAprendicesRespaldo(ids []uint) ([]aprendizRespaldo, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []aprendizRespaldo
	err := database.GetDB().Raw(`
		SELECT a.ficha_caracterizacion_id AS ficha_id,
		       COALESCE(p.numero_documento, '') AS documento,
		       BTRIM(CONCAT_WS(' ', NULLIF(BTRIM(p.primer_nombre), ''), NULLIF(BTRIM(p.segundo_nombre), ''),
		            NULLIF(BTRIM(p.primer_apellido), ''), NULLIF(BTRIM(p.segundo_apellido), ''))) AS nombre,
		       CASE WHEN a.estado THEN 'Activo' ELSE 'Inactivo' END AS estado,
		       CASE WHEN a.oculto_en_asistencia THEN 'Sí' ELSE 'No' END AS oculto
		FROM aprendices a
		JOIN personas p ON p.id = a.persona_id
		WHERE a.deleted_at IS NULL
		  AND a.ficha_caracterizacion_id IN ?
		ORDER BY a.ficha_caracterizacion_id, p.numero_documento
	`, ids).Scan(&rows).Error
	return rows, err
}

func listarAsistenciasRespaldo(ids []uint) ([]asistenciaRespaldo, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []asistenciaRespaldo
	err := database.GetDB().Raw(`
		SELECT ifc.ficha_id AS ficha_id,
		       COALESCE(to_char(asis.fecha, 'YYYY-MM-DD'), '') AS fecha,
		       COALESCE(p.numero_documento, '') AS documento,
		       BTRIM(CONCAT_WS(' ', NULLIF(BTRIM(p.primer_nombre), ''), NULLIF(BTRIM(p.segundo_nombre), ''),
		            NULLIF(BTRIM(p.primer_apellido), ''), NULLIF(BTRIM(p.segundo_apellido), ''))) AS nombre,
		       CASE aa.estado
		           WHEN 'ASISTENCIA_COMPLETA' THEN 'Asistencia completa'
		           WHEN 'ASISTENCIA_PARCIAL' THEN 'Asistencia parcial'
		           WHEN 'ABANDONO_JORNADA' THEN 'Abandono de jornada'
		           WHEN 'REGISTRO_POR_CORREGIR' THEN 'Registro por corregir'
		           WHEN '' THEN 'Sin clasificar'
		           ELSE COALESCE(aa.estado, 'Sin clasificar')
		       END AS estado,
		       COALESCE(to_char(aa.hora_ingreso, 'HH24:MI'), '') AS ingreso,
		       COALESCE(to_char(aa.hora_salida, 'HH24:MI'), '') AS salida,
		       CASE WHEN ap.oculto_en_asistencia THEN 'Sí' ELSE 'No' END AS oculto,
		       COALESCE(aa.observaciones, '') AS observacion
		FROM asistencia_aprendices aa
		JOIN asistencias asis ON asis.id = aa.asistencia_id AND asis.deleted_at IS NULL
		JOIN instructor_fichas_caracterizacion ifc ON ifc.id = asis.instructor_ficha_id AND ifc.deleted_at IS NULL
		JOIN aprendices ap ON ap.id = aa.aprendiz_ficha_id
		JOIN personas p ON p.id = ap.persona_id
		WHERE aa.deleted_at IS NULL
		  AND ifc.ficha_id IN ?
		ORDER BY ifc.ficha_id, asis.fecha, p.numero_documento
	`, ids).Scan(&rows).Error
	return rows, err
}

func listarDiasRespaldo(ids []uint) ([]diaFichaRespaldo, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []diaFichaRespaldo
	err := database.GetDB().Raw(`
		SELECT ficha_id, dia_formacion_id AS dia_id
		FROM ficha_dias_formacion
		WHERE deleted_at IS NULL
		  AND ficha_id IN ?
	`, ids).Scan(&rows).Error
	return rows, err
}

func listarPausasFormacion(fichas []FichaInactiva) ([]pausaFormacion, error) {
	if len(fichas) == 0 {
		return nil, nil
	}
	ids := make([]uint, len(fichas))
	sedeVisto := map[uint]struct{}{}
	var sedes []uint
	for i, ficha := range fichas {
		ids[i] = ficha.ID
		if ficha.SedeID == 0 {
			continue
		}
		if _, ok := sedeVisto[ficha.SedeID]; ok {
			continue
		}
		sedeVisto[ficha.SedeID] = struct{}{}
		sedes = append(sedes, ficha.SedeID)
	}
	var deFicha []pausaFormacion
	err := database.GetDB().Raw(`
		SELECT ficha_id, 0 AS sede_id,
		       to_char(fecha_inicio, 'YYYY-MM-DD') AS inicio,
		       to_char(fecha_fin, 'YYYY-MM-DD') AS fin,
		       motivo
		FROM dias_sin_formacion_ficha
		WHERE deleted_at IS NULL AND ficha_id IN ?
	`, ids).Scan(&deFicha).Error
	if err != nil {
		return nil, err
	}
	if len(sedes) == 0 {
		return deFicha, nil
	}
	var deSede []pausaFormacion
	err = database.GetDB().Raw(`
		SELECT 0 AS ficha_id, sede_id,
		       to_char(fecha_inicio, 'YYYY-MM-DD') AS inicio,
		       to_char(fecha_fin, 'YYYY-MM-DD') AS fin,
		       motivo
		FROM dias_sin_formacion_sede
		WHERE deleted_at IS NULL AND sede_id IN ?
	`, sedes).Scan(&deSede).Error
	if err != nil {
		return nil, err
	}
	return append(deFicha, deSede...), nil
}

func rangoDeFicha(ficha FichaInactiva, _ time.Time) rangoReporte {
	if ficha.FechaInicio != "" && ficha.FechaFin != "" {
		return rangoReporte{
			Desde: ficha.FechaInicio,
			Hasta: ficha.FechaFin,
			Nota:  "Rango: fechas cargadas en la ficha (" + ficha.FechaInicio + " a " + ficha.FechaFin + ").",
		}
	}
	if ficha.FechaInactivacion != "" {
		desde := ficha.Registrada
		if desde == "" {
			desde = ficha.FechaInactivacion
		}
		return rangoReporte{
			Desde: desde,
			Hasta: ficha.FechaInactivacion,
			Nota:  "Rango: fecha de registro en el sistema (" + desde + ") hasta la fecha en que se inactivó a mano (" + ficha.FechaInactivacion + ").",
		}
	}
	return rangoReporte{
		Nota: "Sin rango de fechas: no tiene inicio ni fin, y no hay fecha guardada de cuándo se inactivó.",
	}
}

func motivoSinFormacion(fecha string, fichaID, sedeID uint, pausas []pausaFormacion) string {
	var partes []string
	visto := map[string]struct{}{}
	for _, pausa := range pausas {
		if pausa.Inicio == "" || fecha < pausa.Inicio || fecha > pausa.Fin {
			continue
		}
		deFicha := pausa.FichaID > 0 && pausa.FichaID == fichaID
		deSede := pausa.SedeID > 0 && pausa.SedeID == sedeID
		if !deFicha && !deSede {
			continue
		}
		if _, ok := visto[pausa.Motivo]; ok {
			continue
		}
		visto[pausa.Motivo] = struct{}{}
		partes = append(partes, pausa.Motivo)
	}
	return strings.Join(partes, ". ")
}

func nombreDiaSemana(fecha string) string {
	t, err := time.Parse("2006-01-02", fecha)
	if err != nil {
		return ""
	}
	return nombresDia[t.Weekday()]
}

func fechasDeFormacion(inicio, fin string, dias map[uint]struct{}) []string {
	if len(dias) == 0 {
		return nil
	}
	desde, errDesde := time.Parse("2006-01-02", inicio)
	hasta, errHasta := time.Parse("2006-01-02", fin)
	if errDesde != nil || errHasta != nil || hasta.Before(desde) {
		return nil
	}
	if hasta.After(desde.AddDate(3, 0, 0)) {
		hasta = desde.AddDate(3, 0, 0)
	}
	var fechas []string
	for dia := desde; !dia.After(hasta); dia = dia.AddDate(0, 0, 1) {
		if _, ok := dias[WeekdayToDiaFormacionID(dia.Weekday())]; !ok {
			continue
		}
		fechas = append(fechas, dia.Format("2006-01-02"))
	}
	return fechas
}

func filasAsistenciaExcel(ficha FichaInactiva, aprendices []aprendizRespaldo, asistencias []asistenciaRespaldo, dias map[uint]struct{}, pausas []pausaFormacion, hoy time.Time) []filaAsistenciaExcel {
	type clave struct {
		documento string
		fecha     string
	}
	conRegistro := map[clave]struct{}{}
	filas := make([]filaAsistenciaExcel, 0, len(asistencias))
	for _, asis := range asistencias {
		conRegistro[clave{asis.Documento, asis.Fecha}] = struct{}{}
		filas = append(filas, filaAsistenciaExcel{
			Fecha: asis.Fecha, Dia: nombreDiaSemana(asis.Fecha), Documento: asis.Documento, Nombre: asis.Nombre,
			Asistio: "Sí", Estado: asis.Estado, Ingreso: asis.Ingreso, Salida: asis.Salida,
			Oculto: asis.Oculto, Observacion: asis.Observacion,
		})
	}
	rango := rangoDeFicha(ficha, hoy)
	for _, fecha := range fechasDeFormacion(rango.Desde, rango.Hasta, dias) {
		for _, ap := range aprendices {
			if _, ok := conRegistro[clave{ap.Documento, fecha}]; ok {
				continue
			}
			motivo := motivoSinFormacion(fecha, ficha.ID, ficha.SedeID, pausas)
			fila := filaAsistenciaExcel{
				Fecha: fecha, Dia: nombreDiaSemana(fecha), Documento: ap.Documento, Nombre: ap.Nombre,
				Asistio: "No", Estado: "Sin registro", Oculto: ap.Oculto,
			}
			if motivo != "" {
				fila.Asistio = "No aplica"
				fila.Estado = "Sin formación"
				fila.Observacion = motivo
			}
			filas = append(filas, fila)
		}
	}
	sort.Slice(filas, func(i, j int) bool {
		if filas[i].Fecha != filas[j].Fecha {
			return filas[i].Fecha < filas[j].Fecha
		}
		if filas[i].Documento != filas[j].Documento {
			return filas[i].Documento < filas[j].Documento
		}
		return filas[i].Asistio > filas[j].Asistio
	})
	return filas
}

func filaExcelFicha(f FichaInactiva) []string {
	return []string{
		f.Ficha, f.Nombre, f.Tipo, f.Programa, f.Sede, f.Jornada,
		f.Instructor, f.FechaInicio, f.FechaFin, f.Origen, f.TotalHoras,
	}
}

func nombreHojaFicha(numero string, id uint, usados map[string]struct{}) string {
	base := strings.TrimSpace(numero)
	if base == "" {
		base = fmt.Sprintf("ficha-%d", id)
	}
	base = strings.Map(func(r rune) rune {
		switch r {
		case '\\', '/', '*', '?', ':', '[', ']':
			return '-'
		default:
			return r
		}
	}, base)
	if utf8.RuneCountInString(base) > 28 {
		base = string([]rune(base)[:28])
	}
	nombre := base
	if _, ok := usados[nombre]; ok {
		nombre = fmt.Sprintf("%s-%d", base, id)
		if utf8.RuneCountInString(nombre) > 31 {
			nombre = string([]rune(nombre)[:31])
		}
	}
	usados[nombre] = struct{}{}
	return nombre
}

func escribirFila(f *excelize.File, hoja string, fila int, vals []string) {
	for c, v := range vals {
		celda, _ := excelize.CoordinatesToCellName(c+1, fila)
		_ = f.SetCellValue(hoja, celda, v)
	}
}

func excelDeFichasInactivas(rows []FichaInactiva, aprendices []aprendizRespaldo, asistencias []asistenciaRespaldo, dias []diaFichaRespaldo, pausas []pausaFormacion, hoy time.Time) ([]byte, error) {
	porAprendiz := map[uint][]aprendizRespaldo{}
	for _, row := range aprendices {
		porAprendiz[row.FichaID] = append(porAprendiz[row.FichaID], row)
	}
	porAsistencia := map[uint][]asistenciaRespaldo{}
	for _, row := range asistencias {
		porAsistencia[row.FichaID] = append(porAsistencia[row.FichaID], row)
	}
	porDia := map[uint]map[uint]struct{}{}
	for _, dia := range dias {
		if porDia[dia.FichaID] == nil {
			porDia[dia.FichaID] = map[uint]struct{}{}
		}
		porDia[dia.FichaID][dia.DiaID] = struct{}{}
	}

	libro := excelize.NewFile()
	defer func() { _ = libro.Close() }()
	resumen := "Resumen"
	_ = libro.SetSheetName(libro.GetSheetName(0), resumen)
	escribirFila(libro, resumen, 1, cabeceraExcelFichas)
	for i := range rows {
		escribirFila(libro, resumen, i+2, filaExcelFicha(rows[i]))
	}

	usados := map[string]struct{}{resumen: {}}
	for i := range rows {
		hoja := nombreHojaFicha(rows[i].Ficha, rows[i].ID, usados)
		if _, err := libro.NewSheet(hoja); err != nil {
			return nil, err
		}
		escribirHojaFicha(libro, hoja, rows[i], porAprendiz[rows[i].ID], porAsistencia[rows[i].ID], porDia[rows[i].ID], pausas, hoy)
	}
	buf, err := libro.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func escribirHojaFicha(libro *excelize.File, hoja string, ficha FichaInactiva, aprendices []aprendizRespaldo, asistencias []asistenciaRespaldo, dias map[uint]struct{}, pausas []pausaFormacion, hoy time.Time) {
	escribirFila(libro, hoja, 1, []string{"Datos de la ficha"})
	escribirFila(libro, hoja, 2, cabeceraExcelFichas)
	escribirFila(libro, hoja, 3, filaExcelFicha(ficha))
	escribirFila(libro, hoja, 4, []string{rangoDeFicha(ficha, hoy).Nota})

	fila := 6
	escribirFila(libro, hoja, fila, []string{"Aprendices"})
	fila++
	escribirFila(libro, hoja, fila, cabeceraAprendices)
	fila++
	if len(aprendices) == 0 {
		escribirFila(libro, hoja, fila, []string{"Sin aprendices"})
		fila++
	}
	for _, ap := range aprendices {
		escribirFila(libro, hoja, fila, []string{ap.Documento, ap.Nombre, ap.Estado, ap.Oculto})
		fila++
	}

	fila++
	escribirFila(libro, hoja, fila, []string{"Asistencias"})
	fila++
	encabezado := fila
	escribirFila(libro, hoja, fila, cabeceraAsistencias)
	fila++
	filas := filasAsistenciaExcel(ficha, aprendices, asistencias, dias, pausas, hoy)
	if len(filas) == 0 {
		escribirFila(libro, hoja, fila, []string{"Sin asistencias"})
		return
	}
	for _, asis := range filas {
		escribirFila(libro, hoja, fila, []string{
			asis.Fecha, asis.Dia, asis.Documento, asis.Nombre, asis.Asistio, asis.Estado,
			asis.Ingreso, asis.Salida, asis.Oculto, asis.Observacion,
		})
		fila++
	}
	desde, _ := excelize.CoordinatesToCellName(1, encabezado)
	hasta, _ := excelize.CoordinatesToCellName(len(cabeceraAsistencias), fila-1)
	_ = libro.AutoFilter(hoja, desde+":"+hasta, nil)
}
