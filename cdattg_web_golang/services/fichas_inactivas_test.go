/**
 * Pruebo el ZIP y la frase antes de archivar fichas inactivas.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestZipDeFichasInactivas(t *testing.T) {
	data, err := zipDeFichasInactivas([]FichaInactiva{{
		ID: 7, Ficha: "2926122", Nombre: "Corte", Origen: "Manual", Tipo: "Regular",
		FechaInicio: "2026-03-02", FechaFin: "2026-03-09",
	}}, []aprendizRespaldo{{
		FichaID: 7, Documento: "100", Nombre: "Ana Ruiz", Estado: "Activo", Oculto: "Sí",
	}}, []asistenciaRespaldo{{
		FichaID: 7, Fecha: "2026-03-02", Documento: "100", Nombre: "Ana Ruiz",
		Estado: "Asistencia completa", Oculto: "Sí",
	}}, []diaFichaRespaldo{{FichaID: 7, DiaID: 1}}, []pausaFormacion{{
		FichaID: 7, Inicio: "2026-03-09", Fin: "2026-03-09", Motivo: "PARO",
	}}, time.Date(2026, 12, 9, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.File) != 1 || r.File[0].Name != "fichas-inactivas.xlsx" {
		t.Fatalf("zip %v", r.File)
	}
	archivo, err := r.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer archivo.Close()
	cuerpo, err := io.ReadAll(archivo)
	if err != nil {
		t.Fatal(err)
	}
	libro, err := excelize.OpenReader(bytes.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	defer libro.Close()
	filas, err := libro.GetRows("2926122")
	if err != nil {
		t.Fatal(err)
	}
	texto := strings.Join(flatten(filas), " ")
	for _, parte := range []string{"fechas cargadas en la ficha", "Aprendices", "asistio", "Lunes", "2026-03-02", "2026-03-09", "No aplica", "Sin formación", "PARO", "Ana Ruiz"} {
		if !strings.Contains(texto, parte) {
			t.Fatalf("falta %q en %v", parte, filas)
		}
	}
}

func flatten(filas [][]string) []string {
	var out []string
	for _, fila := range filas {
		out = append(out, fila...)
	}
	return out
}

func TestRangoSinFechasUsaRegistro(t *testing.T) {
	hoy := time.Date(2026, 12, 9, 0, 0, 0, 0, time.Local)
	rango := rangoDeFicha(FichaInactiva{Registrada: "2026-01-15", FechaInactivacion: "2026-06-01"}, hoy)
	if rango.Desde != "2026-01-15" || rango.Hasta != "2026-06-01" {
		t.Fatal(rango)
	}
	if !strings.Contains(rango.Nota, "inactivó a mano") {
		t.Fatal(rango.Nota)
	}
	vieja := rangoDeFicha(FichaInactiva{Registrada: "2026-03-20"}, hoy)
	if vieja.Desde != "" || vieja.Hasta != "" || !strings.Contains(vieja.Nota, "no hay fecha guardada") {
		t.Fatal(vieja)
	}
}

func TestValidarBorrarFichasInactivas(t *testing.T) {
	ok := BorrarFichasInactivasRequest{DescargaOk: true, Confirmacion1: "ELIMINAR", Confirmacion2: "ELIMINAR"}
	if err := validarBorrarFichasInactivas(ok); err != nil {
		t.Fatal(err)
	}
	sinZip := ok
	sinZip.DescargaOk = false
	if err := validarBorrarFichasInactivas(sinZip); err == nil {
		t.Fatal("sin zip debía fallar")
	}
	mala := ok
	mala.Confirmacion2 = "borrar"
	if err := validarBorrarFichasInactivas(mala); err == nil {
		t.Fatal("frase mala debía fallar")
	}
}
