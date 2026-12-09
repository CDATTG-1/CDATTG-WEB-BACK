/**
 * Prueba que un instructor reciba un solo aviso con sus fichas.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"strings"
	"testing"
	"time"

	"github.com/sena/cdattg-web-golang/repositories"
)

func TestAgruparAvisosUnCorreoConVariasFichas(t *testing.T) {
	hoy := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	filas := []repositories.SesionSinAsistenciaTomadaRow{
		{InstructorID: 7, InstructorNombre: "Ana Ruiz", NumeroDocumento: "1120955821", FichaNumero: "3406451", ProgramaNombre: "Software", Fecha: hoy},
		{InstructorID: 7, InstructorNombre: "Ana Ruiz", NumeroDocumento: "1120955821", FichaNumero: "3354961", ProgramaNombre: "Redes", Fecha: hoy},
		{InstructorID: 7, NumeroDocumento: "1120955821", FichaNumero: "3406451", Fecha: hoy},
		{InstructorID: 9, InstructorNombre: "Otro", NumeroDocumento: "999", FichaNumero: "111", Fecha: hoy},
	}
	correos := map[uint]string{7: "cj.deysdayr@gmail.com", 9: "otro@sena.edu.co"}

	avisos := agruparAvisos(filas, correos, "1120955821")
	if len(avisos) != 1 {
		t.Fatalf("debía salir un solo instructor, salieron %d", len(avisos))
	}
	if avisos[0].Correo != "cj.deysdayr@gmail.com" {
		t.Fatalf("correo %s", avisos[0].Correo)
	}
	if len(avisos[0].Fichas) != 2 {
		t.Fatalf("debían quedar dos fichas, quedaron %d", len(avisos[0].Fichas))
	}
	if avisos[0].Fichas[0].Numero != "3354961" || avisos[0].Fichas[1].Numero != "3406451" {
		t.Fatalf("orden %s %s", avisos[0].Fichas[0].Numero, avisos[0].Fichas[1].Numero)
	}

	pagina := htmlAvisoAsistencia(avisos[0], "2026-12-09", "")
	if !strings.Contains(pagina, "3406451") || !strings.Contains(pagina, "3354961") {
		t.Fatal("el correo no lista las dos fichas")
	}
	if strings.Contains(pagina, ">111</td>") {
		t.Fatal("entró una ficha de otro instructor")
	}
	for _, columna := range []string{">Ficha<", ">Programa<", ">Sede<", ">Fecha<"} {
		if !strings.Contains(pagina, columna) {
			t.Fatal("falta la columna " + columna)
		}
	}
	if !strings.Contains(pagina, enlaceAsistenciaPublica) || !strings.Contains(pagina, "Acceso rápido") {
		t.Fatal("el correo no trae el acceso rápido a la asistencia")
	}
	if !strings.Contains(pagina, "2 fichas") {
		t.Fatal("el correo no resume la cantidad de fichas")
	}
	if !strings.Contains(pagina, nombreCentro) || !strings.Contains(pagina, "cid:"+logoCorreoCID) {
		t.Fatal("el correo no trae el logo ni el nombre del centro")
	}
	if strings.Contains(pagina, "#39a900") || strings.Contains(pagina, "#f7fbf8") || strings.Contains(pagina, "#0f3d2e") {
		t.Fatal("el correo todavía usa el verde de las tarjetas")
	}
}

func TestAgruparAvisosOmiteInstructorSinCorreo(t *testing.T) {
	filas := []repositories.SesionSinAsistenciaTomadaRow{{
		InstructorID: 3, NumeroDocumento: "10", FichaNumero: "1", Fecha: time.Now(),
	}}
	if len(agruparAvisos(filas, map[uint]string{}, "")) != 0 {
		t.Fatal("sin correo no se arma aviso")
	}
}
