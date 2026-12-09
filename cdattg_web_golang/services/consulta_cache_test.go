/**
 * Comprueba que una consulta ya hecha se entrega al momento
 * y se vuelve a leer cuando pasa el tiempo fresco.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestRecordarConsultaEntregaLoGuardadoYLuegoLoRefresca(t *testing.T) {
	var cargas atomic.Int32
	hecho := make(chan struct{})
	clave := "prueba-recordar-" + t.Name()
	cargar := func() (int, error) {
		n := int(cargas.Add(1))
		if n == 2 {
			close(hecho)
		}
		return n, nil
	}

	primero, err := RecordarConsulta(clave, 20*time.Millisecond, cargar)
	if err != nil || primero != 1 {
		t.Fatalf("primera carga = %d, %v", primero, err)
	}

	time.Sleep(40 * time.Millisecond)
	segundo, err := RecordarConsulta(clave, 20*time.Millisecond, cargar)
	if err != nil || segundo != 1 {
		t.Fatalf("mientras refresca debio devolver 1, obtuvo %d, %v", segundo, err)
	}

	select {
	case <-hecho:
	case <-time.After(time.Second):
		t.Fatal("no refresco la consulta guardada")
	}

	tercero, err := RecordarConsulta(clave, 20*time.Millisecond, cargar)
	if err != nil || tercero != 2 {
		t.Fatalf("despues de refrescar debio devolver 2, obtuvo %d, %v", tercero, err)
	}
}
