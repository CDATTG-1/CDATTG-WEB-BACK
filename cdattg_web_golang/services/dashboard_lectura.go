/**
 * Arma el panel con una lectura de fichas y otra de asistencias,
 * en lugar de repetirlas por cada día.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sena/cdattg-web-golang/config"
	"github.com/sena/cdattg-web-golang/dto"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

type fichaDesdeReader interface {
	FindActivasDesde(time.Time, *uint) ([]models.FichaCaracterizacion, error)
}

type vinieronRangoReader interface {
	VinieronPorFichaEntre(time.Time, time.Time, []uint) (map[string]map[uint]int, error)
}

type sesionFichasReader interface {
	FichaIDsConSesion(string, []uint) (map[uint]struct{}, error)
}

type lecturaDashboard struct {
	fichas     []models.FichaCaracterizacion
	conteo     map[uint]int
	sedeIDs    []uint
	calendario *CalendarioFormacionService
}

type lecturaGuardada struct {
	hasta time.Time
	lect  *lecturaDashboard
}

var lecturasDashboard sync.Map

const lecturaDashboardTTL = 15 * time.Second

func claveLecturaDashboard(desde, hasta time.Time, sedeIDs []uint) string {
	var b strings.Builder
	b.WriteString(desde.Format(time.DateOnly))
	b.WriteByte('|')
	b.WriteString(hasta.Format(time.DateOnly))
	for _, id := range sedeIDs {
		b.WriteByte('|')
		b.WriteString(strconv.FormatUint(uint64(id), 10))
	}
	return b.String()
}

func fichaTieneDia(f models.FichaCaracterizacion, diaID uint) bool {
	for _, d := range f.FichaDiasFormacion {
		if d.DiaFormacionID == diaID {
			return true
		}
	}
	return false
}

func fichaVigenteElDia(f models.FichaCaracterizacion, dia time.Time) bool {
	if config.IgnorarVigenciaFicha() {
		return true
	}
	if f.FechaFin == nil {
		return true
	}
	return !fechaCalendario(*f.FechaFin).Before(fechaCalendario(dia))
}

func fichasDelDia(list []models.FichaCaracterizacion, dia time.Time, sedeIDs []uint) []models.FichaCaracterizacion {
	diaID := WeekdayToDiaFormacionID(dia.Weekday())
	out := make([]models.FichaCaracterizacion, 0)
	for i := range list {
		f := list[i]
		if !f.Status || !fichaVigenteElDia(f, dia) || !fichaTieneDia(f, diaID) || !fichaEnSedes(f.SedeID, sedeIDs) {
			continue
		}
		out = append(out, f)
	}
	return out
}

func intentarLecturaDashboard(
	fichaRepo repositories.FichaRepository,
	aprendizRepo repositories.AprendizRepository,
	sedeIDs []uint,
	desde, hasta time.Time,
) (*lecturaDashboard, error) {
	lector, ok := fichaRepo.(fichaDesdeReader)
	if !ok {
		return nil, nil
	}
	clave := claveLecturaDashboard(desde, hasta, sedeIDs)
	if previa, ok := lecturasDashboard.Load(clave); ok {
		item := previa.(lecturaGuardada)
		if time.Now().Before(item.hasta) && item.lect != nil {
			return item.lect, nil
		}
	}
	var sede *uint
	if len(sedeIDs) == 1 {
		sede = &sedeIDs[0]
	}
	fichas, err := lector.FindActivasDesde(desde, sede)
	if err != nil {
		return nil, err
	}
	if len(sedeIDs) > 1 {
		fichas = filtrarFichasPorSedes(fichas, sedeIDs)
	}
	ids := make([]uint, len(fichas))
	sedes := make([]uint, 0)
	vista := make(map[uint]struct{})
	for i := range fichas {
		ids[i] = fichas[i].ID
		if fichas[i].SedeID == nil || *fichas[i].SedeID == 0 {
			continue
		}
		if _, ya := vista[*fichas[i].SedeID]; ya {
			continue
		}
		vista[*fichas[i].SedeID] = struct{}{}
		sedes = append(sedes, *fichas[i].SedeID)
	}
	conteo, err := aprendizRepo.CountActivosByFichaIDs(ids)
	if err != nil {
		return nil, err
	}
	cal := NewCalendarioFormacionService()
	_ = cal.PrecargarFestivosEnRango(desde, hasta)
	_ = cal.PrecargarSinFormacionSedes(sedes, desde, hasta)
	lect := &lecturaDashboard{
		fichas:     fichas,
		conteo:     conteo,
		sedeIDs:    sedeIDs,
		calendario: cal,
	}
	lecturasDashboard.Store(clave, lecturaGuardada{hasta: time.Now().Add(lecturaDashboardTTL), lect: lect})
	return lect, nil
}

func (l *lecturaDashboard) esperados(fecha string, filtrarHorario bool) (*dashboardEsperadosCalc, error) {
	loc := utils.AppLocation()
	refTime := time.Now().In(loc)
	fechaConsulta, err := time.ParseInLocation(time.DateOnly, fecha, loc)
	if err != nil {
		fechaConsulta = refTime
	}
	esHoy := esFechaDashboardHoy(fecha, loc)
	delDia := fichasDelDia(l.fichas, fechaConsulta, l.sedeIDs)
	delDia = filtrarFichasConFormacionEnFecha(delDia, fechaConsulta, l.calendario)
	filtered, jornadas := filtrarFichasEsperadasDashboard(delDia, refTime, esHoy && filtrarHorario)
	total := 0
	for i := range filtered {
		total += l.conteo[filtered[i].ID]
	}
	return &dashboardEsperadosCalc{
		TotalEsperados:  total,
		JornadasActivas: jornadas,
		FichasEsperadas: filtered,
		ConteoPorFicha:  l.conteo,
	}, nil
}

func (l *lecturaDashboard) historial(asistRepo repositories.AsistenciaRepository, fechaRef string) ([]dto.DashboardDiaFormacionStats, bool, error) {
	lector, ok := asistRepo.(vinieronRangoReader)
	if !ok {
		return nil, false, nil
	}
	loc := utils.AppLocation()
	ref, err := time.ParseInLocation(time.DateOnly, fechaRef, loc)
	if err != nil {
		ref = time.Now().In(loc)
	}
	inicio := fechaCalendario(ref.AddDate(0, 0, -89))
	fin := fechaCalendario(ref).AddDate(0, 0, 1)
	porDia, err := lector.VinieronPorFichaEntre(inicio, fin, l.sedeIDs)
	if err != nil {
		return nil, true, err
	}
	collected := make([]dto.DashboardDiaFormacionStats, 0, dashboardDiasFormacionHistorial)
	day := ref
	for attempts := 0; len(collected) < dashboardDiasFormacionHistorial && attempts < 90; attempts++ {
		dayStr := day.Format(time.DateOnly)
		formacionDia, errForm := l.esperados(dayStr, false)
		if errForm != nil {
			return nil, true, errForm
		}
		if formacionDia != nil && formacionDia.TotalEsperados > 0 {
			vinieron := 0
			if porFicha := porDia[dayStr]; porFicha != nil {
				for i := range formacionDia.FichasEsperadas {
					vinieron += porFicha[formacionDia.FichasEsperadas[i].ID]
				}
			}
			collected = append(collected, dto.DashboardDiaFormacionStats{
				Fecha:     dayStr,
				Etiqueta:  etiquetaDiaFormacionChart(day, loc),
				Esperados: formacionDia.TotalEsperados,
				Vinieron:  vinieron,
				Pct:       dashboardPctVinieron(vinieron, formacionDia.TotalEsperados),
			})
		}
		day = day.AddDate(0, 0, -1)
	}
	for i, j := 0, len(collected)-1; i < j; i, j = i+1, j-1 {
		collected[i], collected[j] = collected[j], collected[i]
	}
	return collected, true, nil
}
