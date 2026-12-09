/**
 * Recuerda el resultado de una consulta de solo lectura.
 * Si ya se pidió, la pantalla recibe esa copia al momento
 * y la base se vuelve a leer en segundo plano cuando la copia envejece.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"sync"
	"time"
)

const consultaRecuerdo = 45 * time.Minute

type consultaGuardada struct {
	frescoHasta time.Time
	guardaHasta time.Time
	val         any
}

type consultaEnCurso struct {
	done chan struct{}
	val  any
	err  error
}

var (
	consultasMem     sync.Map
	consultasMu      sync.Mutex
	consultasEnCurso = map[string]*consultaEnCurso{}
)

// RecordarConsulta devuelve el resultado guardado o ejecuta la carga una sola vez
// aunque varias pantallas la pidan al mismo tiempo.
func RecordarConsulta[T any](clave string, ttl time.Duration, cargar func() (T, error)) (T, error) {
	var cero T
	if item, ok := consultaGuardadaDe(clave); ok {
		typed, bien := item.val.(T)
		if bien && time.Now().Before(item.frescoHasta) {
			return typed, nil
		}
		if bien && time.Now().Before(item.guardaHasta) {
			refrescarConsulta(clave, ttl, cargar)
			return typed, nil
		}
	}

	consultasMu.Lock()
	if item, ok := consultaGuardadaDe(clave); ok {
		if typed, bien := item.val.(T); bien && time.Now().Before(item.guardaHasta) {
			consultasMu.Unlock()
			if time.Now().After(item.frescoHasta) {
				refrescarConsulta(clave, ttl, cargar)
			}
			return typed, nil
		}
	}
	if curso, ok := consultasEnCurso[clave]; ok {
		consultasMu.Unlock()
		<-curso.done
		if curso.err != nil {
			return cero, curso.err
		}
		typed, _ := curso.val.(T)
		return typed, nil
	}
	curso := &consultaEnCurso{done: make(chan struct{})}
	consultasEnCurso[clave] = curso
	consultasMu.Unlock()

	val, err := cargar()
	terminarConsulta(clave, ttl, curso, val, err)
	if err != nil {
		return cero, err
	}
	return val, nil
}

func refrescarConsulta[T any](clave string, ttl time.Duration, cargar func() (T, error)) {
	consultasMu.Lock()
	if _, ok := consultasEnCurso[clave]; ok {
		consultasMu.Unlock()
		return
	}
	curso := &consultaEnCurso{done: make(chan struct{})}
	consultasEnCurso[clave] = curso
	consultasMu.Unlock()

	go func() {
		val, err := cargar()
		terminarConsulta(clave, ttl, curso, val, err)
	}()
}

func terminarConsulta[T any](clave string, ttl time.Duration, curso *consultaEnCurso, val T, err error) {
	curso.val = val
	curso.err = err
	if err == nil {
		ahora := time.Now()
		consultasMem.Store(clave, consultaGuardada{
			frescoHasta: ahora.Add(ttl),
			guardaHasta: ahora.Add(ttl + consultaRecuerdo),
			val:         val,
		})
	}
	consultasMu.Lock()
	delete(consultasEnCurso, clave)
	close(curso.done)
	consultasMu.Unlock()
}

func consultaGuardadaDe(clave string) (consultaGuardada, bool) {
	guardada, ok := consultasMem.Load(clave)
	if !ok {
		return consultaGuardada{}, false
	}
	item := guardada.(consultaGuardada)
	if time.Now().After(item.guardaHasta) {
		consultasMem.Delete(clave)
		return consultaGuardada{}, false
	}
	return item, true
}
