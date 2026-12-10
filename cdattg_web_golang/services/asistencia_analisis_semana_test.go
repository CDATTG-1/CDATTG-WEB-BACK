package services

import (
	"testing"
	"time"

	"github.com/sena/cdattg-web-golang/dto"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

func TestFichaNuevaNoCuentaEnSemanaAnterior(t *testing.T) {
	loc := utils.AppLocation()
	inicio := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	ficha := models.FichaCaracterizacion{FechaInicio: &inicio}
	diaAnterior := time.Date(2026, 12, 2, 10, 0, 0, 0, loc)
	if fichaExistiaElDia(ficha, diaAnterior) {
		t.Fatal("una ficha con fecha de esta semana no debe aparecer en la semana anterior")
	}
	diaActual := time.Date(2026, 12, 9, 10, 0, 0, 0, loc)
	if !fichaExistiaElDia(ficha, diaActual) {
		t.Fatal("la ficha sí debe contar desde su fecha cargada")
	}
}

func TestFichaSinFechaUsaElRegistro(t *testing.T) {
	loc := utils.AppLocation()
	ficha := models.FichaCaracterizacion{}
	ficha.CreatedAt = time.Date(2026, 12, 8, 15, 0, 0, 0, loc)
	if fichaExistiaElDia(ficha, time.Date(2026, 12, 2, 0, 0, 0, 0, loc)) {
		t.Fatal("antes del registro la ficha no existía")
	}
	if !fichaExistiaElDia(ficha, time.Date(2026, 12, 8, 0, 0, 0, 0, loc)) {
		t.Fatal("el día del registro sí cuenta")
	}
}

func TestRangoSemanaElegidaNormalizaAlLunes(t *testing.T) {
	loc := utils.AppLocation()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, loc)
	desde, hasta, err := rangoSemanaElegida("2026-11-25", ahora)
	if err != nil {
		t.Fatal(err)
	}
	if desde.Format(time.DateOnly) != "2026-11-23" {
		t.Fatalf("lunes = %s", desde.Format(time.DateOnly))
	}
	if hasta.Format(time.DateOnly) != "2026-11-30" {
		t.Fatalf("fin = %s", hasta.Format(time.DateOnly))
	}
}

func TestRangoSemanaElegidaRechazaElFuturo(t *testing.T) {
	loc := utils.AppLocation()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, loc)
	if _, _, err := rangoSemanaElegida("2026-12-21", ahora); err == nil {
		t.Fatal("una semana futura no se consulta")
	}
}

func TestDetalleIncluyeFichaDelFiltroSinSesiones(t *testing.T) {
	hora := dto.AnalisisHoraTomaSection{
		DetallePorFicha: []dto.AnalisisHoraTomaPorFicha{
			{
				FichaID:       1,
				FichaNumero:   "100",
				FichaActiva:   false,
				PromedioHora:  "08:00",
				TotalSesiones: 4,
			},
			{
				FichaID:       9,
				FichaNumero:   "900",
				FichaActiva:   true,
				PromedioHora:  "07:00",
				TotalSesiones: 11,
			},
		},
		TotalSesiones: 15,
	}
	cumpl := dto.AnalisisCumplimientoSection{Items: []dto.AnalisisCumplimientoFicha{
		{FichaID: 1, FichaNumero: "100"},
		{FichaID: 2, FichaNumero: "200", ProgramaNombre: "Inactiva", JornadaNombre: "Noche"},
	}}
	fichas := []models.FichaCaracterizacion{{}, {}}
	fichas[0].ID = 1
	fichas[0].Status = false
	fichas[1].ID = 2
	fichas[1].Status = false
	sesiones := map[uint]*fichaSesionesAgrupadas{
		1: {totalSesiones: 4, minutosIngreso: []int{8 * 60}},
		9: {totalSesiones: 11, minutosIngreso: []int{7 * 60}},
	}
	igualarDetalleConCumplimiento(&hora, sesiones, cumpl, fichas)
	if hora.TotalSesiones != 4 {
		t.Fatalf("las sesiones de la ficha fuera del filtro no cuentan: %d", hora.TotalSesiones)
	}
	if len(hora.DetallePorFicha) != len(cumpl.Items) {
		t.Fatalf("filas A = %d, filas B = %d", len(hora.DetallePorFicha), len(cumpl.Items))
	}
	if hora.PromedioHora != "08:00" {
		t.Fatalf("promedio = %s", hora.PromedioHora)
	}
	var sinTomas *dto.AnalisisHoraTomaPorFicha
	for i := range hora.DetallePorFicha {
		if hora.DetallePorFicha[i].FichaID == 2 {
			sinTomas = &hora.DetallePorFicha[i]
		}
	}
	if sinTomas == nil || sinTomas.TotalSesiones != 0 || sinTomas.PromedioHora != "—" || sinTomas.FichaActiva {
		t.Fatalf("fila sin tomas = %+v", sinTomas)
	}
}

func TestPromedioUsaSoloHorasRegistradas(t *testing.T) {
	loc := utils.AppLocation()
	ingreso := time.Date(2026, 12, 1, 8, 30, 0, 0, loc)
	salida := time.Date(2026, 12, 1, 16, 0, 0, 0, loc)
	conHora := repositories.SesionDetalleRow{
		FichaID:     1,
		FichaNumero: "100",
		Fecha:       time.Date(2026, 12, 1, 0, 0, 0, 0, loc),
		PrimeraHora: &ingreso,
		UltimaHora:  &salida,
	}
	sinHora := repositories.SesionDetalleRow{
		FichaID:     1,
		FichaNumero: "100",
		Fecha:       time.Date(2026, 12, 2, 0, 0, 0, 0, loc),
	}
	res := armarHoraToma([]repositories.SesionDetalleRow{sinHora, conHora})
	if res.section.TotalSesiones != 2 {
		t.Fatalf("sesiones = %d", res.section.TotalSesiones)
	}
	if res.section.PromedioHora != "08:30" {
		t.Fatalf("ingreso = %s", res.section.PromedioHora)
	}
	if res.section.PromedioHoraSalida != "16:00" {
		t.Fatalf("salida = %s", res.section.PromedioHoraSalida)
	}
}

func TestDiasProgramadosSonDeFormacionNoCalendario(t *testing.T) {
	inicio := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
	fin := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	ficha := models.FichaCaracterizacion{FechaInicio: &inicio, FechaFin: &fin}
	ficha.ID = 7
	hoy := time.Date(2026, 12, 9, 15, 0, 0, 0, utils.AppLocation())
	sec := dto.AnalisisCumplimientoSection{Items: []dto.AnalisisCumplimientoFicha{{
		FichaID:         7,
		DiasProgramados: 60,
		DiasConSesion:   0,
		TotalSesiones:   4,
		DetalleDias:     []dto.AnalisisCumplimientoDia{{Fecha: "2026-12-01", Programado: true}},
	}}}
	sesiones := map[uint]*fichaSesionesAgrupadas{
		7: {fechas: map[string]struct{}{
			"2026-03-04": {},
			"2026-03-07": {},
			"2026-06-04": {},
		}},
	}
	aplicarTotalesDeFormacion(&sec, []models.FichaCaracterizacion{ficha}, sesiones, hoy, time.Time{}, func(_ *models.FichaCaracterizacion, d time.Time) bool {
		return d.Weekday() != time.Saturday && d.Weekday() != time.Sunday
	})
	if sec.Items[0].DiasProgramados != 5 {
		t.Fatalf("días de formación = %d", sec.Items[0].DiasProgramados)
	}
	if sec.Items[0].DiasConSesion != 2 {
		t.Fatalf("con sesión = %d", sec.Items[0].DiasConSesion)
	}
	if sec.Items[0].TotalSesiones != 4 || len(sec.Items[0].DetalleDias) != 1 {
		t.Fatal("el detalle del período no se toca")
	}
}
