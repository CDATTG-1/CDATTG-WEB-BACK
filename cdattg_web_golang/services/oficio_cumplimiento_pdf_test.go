package services

import (
	"bytes"
	"testing"
	"time"

	"github.com/sena/cdattg-web-golang/utils"
)

func TestOficioPdfSaleConElMembrete(t *testing.T) {
	informe := &InformeSemanal{
		Desde:        "2026-11-30",
		Hasta:        "2026-12-05",
		TotalActivas: 1,
		Tomaron: []InformeSemanalGrupo{{
			Programa: "Analisis",
			Fichas:   []InformeSemanalFicha{{Numero: "3173334", Jornada: "Diurna", Pct: 95}},
		}},
		Mejorar: []InformeSemanalGrupo{},
		CasiNo:  []InformeSemanalGrupo{},
	}
	fecha := time.Date(2026, 12, 10, 12, 0, 0, 0, utils.AppLocation())
	archivo, nombre, err := oficioCumplimientoPDF(informe, fecha)
	if err != nil {
		t.Fatal(err)
	}
	if nombre != "oficio_cumplimiento_toma_asistencia_2026-12-10.pdf" {
		t.Fatalf("nombre = %s", nombre)
	}
	if !bytes.HasPrefix(archivo, []byte("%PDF")) {
		t.Fatal("no es un PDF")
	}
	if !bytes.Contains(archivo, []byte("GD-F-008")) || !bytes.Contains(archivo, []byte("3173334")) {
		t.Fatal("el oficio no trae el formato ni la ficha")
	}
}
