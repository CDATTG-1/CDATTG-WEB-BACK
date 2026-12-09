/**
 * Recuerda por un momento el resultado de una consulta de solo lectura
 * para no volver a pedirla a la base mientras sigue vigente.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"sync"
	"time"
)

type consultaGuardada struct {
	hasta time.Time
	val   any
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
	if val, ok := consultaVigente(clave); ok {
		if typed, bien := val.(T); bien {
			return typed, nil
		}
	}

	consultasMu.Lock()
	if val, ok := consultaVigente(clave); ok {
		consultasMu.Unlock()
		if typed, bien := val.(T); bien {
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
	curso.val = val
	curso.err = err
	if err == nil {
		consultasMem.Store(clave, consultaGuardada{hasta: time.Now().Add(ttl), val: val})
	}
	consultasMu.Lock()
	delete(consultasEnCurso, clave)
	close(curso.done)
	consultasMu.Unlock()
	if err != nil {
		return cero, err
	}
	return val, nil
}

func consultaVigente(clave string) (any, bool) {
	guardada, ok := consultasMem.Load(clave)
	if !ok {
		return nil, false
	}
	item := guardada.(consultaGuardada)
	if time.Now().After(item.hasta) {
		consultasMem.Delete(clave)
		return nil, false
	}
	return item.val, true
}
