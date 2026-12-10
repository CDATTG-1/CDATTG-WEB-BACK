package services

import (
	"strings"
	"testing"
	"time"

	"github.com/sena/cdattg-web-golang/utils"
)

func TestSemanaAnteriorVaDeLunesASabado(t *testing.T) {
	loc := utils.AppLocation()
	jueves := time.Date(2026, 12, 10, 15, 0, 0, 0, loc)
	lunes, sabado := semanaAnteriorLunesSabado(jueves)
	if lunes.Format(time.DateOnly) != "2026-11-30" {
		t.Fatalf("lunes = %s", lunes.Format(time.DateOnly))
	}
	if sabado.Format(time.DateOnly) != "2026-12-05" {
		t.Fatalf("sábado = %s", sabado.Format(time.DateOnly))
	}
	if sabado.Weekday() != time.Saturday || lunes.Weekday() != time.Monday {
		t.Fatal("el corte no es lunes a sábado")
	}
}

func TestElInformeSaleElLunesALas830(t *testing.T) {
	loc := utils.AppLocation()
	antes := time.Date(2026, 12, 7, 8, 29, 0, 0, loc)
	enPunto := time.Date(2026, 12, 7, 8, 30, 0, 0, loc)
	domingo := time.Date(2026, 12, 6, 9, 0, 0, 0, loc)
	if tocaEnviarInforme(antes) || tocaEnviarInforme(domingo) {
		t.Fatal("todavía no toca enviarlo")
	}
	if !tocaEnviarInforme(enPunto) {
		t.Fatal("a las 8:30 del lunes sí toca")
	}
}

func TestBandasDelInformeSemanal(t *testing.T) {
	if bandaCumplimiento(80) != bandaTomaron || bandaCumplimiento(95) != bandaTomaron {
		t.Fatal("80 o más tomó asistencia")
	}
	if bandaCumplimiento(61) != bandaMejorar || bandaCumplimiento(79.9) != bandaMejorar {
		t.Fatal("de 61 a 79 le falta mejorar")
	}
	if bandaCumplimiento(60) != bandaCasiNo || bandaCumplimiento(0) != bandaCasiNo {
		t.Fatal("de 0 a 60 casi no toma")
	}
}

func TestLaCartaSoloAnunciaElOficio(t *testing.T) {
	informe := &InformeSemanal{Desde: "2026-11-30", Hasta: "2026-12-05", TotalActivas: 58}
	pagina := htmlInformeSemanal(informe)
	if !strings.Contains(pagina, "Adjunto el oficio PDF del 30/11/2026 al 05/12/2026") {
		t.Fatal("la carta perdió el texto del oficio")
	}
	if strings.Contains(pagina, "bgcolor") || strings.Contains(pagina, "Fichas activas") {
		t.Fatal("la carta no debe llevar gráfica")
	}
}

func TestCorreoDelInforme(t *testing.T) {
	correo, ok := normalizarCorreo("  Ana@Correo.com ")
	if !ok || correo != "ana@correo.com" {
		t.Fatalf("correo = %s", correo)
	}
	if _, ok := normalizarCorreo("sin-arroba"); ok {
		t.Fatal("aceptó un correo inválido")
	}
}
