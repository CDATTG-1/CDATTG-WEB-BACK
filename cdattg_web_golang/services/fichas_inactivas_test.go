/**
 * Pruebo el ZIP y la frase antes de archivar fichas inactivas.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestZipDeFichasInactivas(t *testing.T) {
	data, err := zipDeFichasInactivas([]FichaInactiva{{
		Ficha: "2926122", Nombre: "Corte", Origen: "Manual", Tipo: "Regular",
	}})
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
