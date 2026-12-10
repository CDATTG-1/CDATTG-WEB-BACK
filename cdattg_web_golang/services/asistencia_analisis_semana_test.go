package services

import (
	"testing"
	"time"

	"github.com/sena/cdattg-web-golang/dto"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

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
