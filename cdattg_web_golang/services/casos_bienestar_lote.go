/**
 * Junta en pocas lecturas lo que alertas y bienestar pedían por cada sesión.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"fmt"
	"time"

	"github.com/sena/cdattg-web-golang/database"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
)

type loteSesionesFormacion struct {
	fichas    map[uint]*models.FichaCaracterizacion
	asignadas map[string]*models.InstructorFichaCaracterizacion
	dias      map[string][]models.InstructorFichaDias
	traslados map[uint][]models.InstructorFichaTrasladoFecha
}

func claveInstructorFicha(fichaID, instructorID uint) string {
	return fmt.Sprintf("%d|%d", fichaID, instructorID)
}

func idsFichaDeSesiones(sesiones []repositories.SesionCasosBienestarRaw) []uint {
	visto := make(map[uint]struct{}, len(sesiones))
	ids := make([]uint, 0, len(sesiones))
	for _, s := range sesiones {
		if s.FichaID == 0 {
			continue
		}
		if _, ya := visto[s.FichaID]; ya {
			continue
		}
		visto[s.FichaID] = struct{}{}
		ids = append(ids, s.FichaID)
	}
	return ids
}

func (c *CasosBienestarCalculator) loteSesiones(
	sesiones []repositories.SesionCasosBienestarRaw,
	desde, hasta time.Time,
) (loteSesionesFormacion, bool) {
	db := database.GetDB()
	ids := idsFichaDeSesiones(sesiones)
	if db == nil || len(ids) == 0 {
		return loteSesionesFormacion{}, false
	}
	if err := c.calendario.PrecargarSinFormacionFichas(ids, desde, hasta); err != nil {
		return loteSesionesFormacion{}, false
	}

	var fichas []models.FichaCaracterizacion
	if err := db.Where("id IN ?", ids).
		Preload("Jornada").
		Preload("FichaDiasFormacion").
		Find(&fichas).Error; err != nil {
		return loteSesionesFormacion{}, false
	}
	lote := loteSesionesFormacion{
		fichas:    make(map[uint]*models.FichaCaracterizacion, len(fichas)),
		asignadas: make(map[string]*models.InstructorFichaCaracterizacion),
		dias:      make(map[string][]models.InstructorFichaDias),
		traslados: make(map[uint][]models.InstructorFichaTrasladoFecha),
	}
	for i := range fichas {
		lote.fichas[fichas[i].ID] = &fichas[i]
	}

	var asignadas []models.InstructorFichaCaracterizacion
	if err := db.Where("ficha_id IN ?", ids).Find(&asignadas).Error; err != nil {
		return loteSesionesFormacion{}, false
	}
	for i := range asignadas {
		clave := claveInstructorFicha(asignadas[i].FichaID, asignadas[i].InstructorID)
		lote.asignadas[clave] = &asignadas[i]
	}

	var dias []models.InstructorFichaDias
	if err := db.Where("ficha_id IN ?", ids).Find(&dias).Error; err != nil {
		return loteSesionesFormacion{}, false
	}
	for i := range dias {
		clave := claveInstructorFicha(dias[i].FichaID, dias[i].InstructorID)
		lote.dias[clave] = append(lote.dias[clave], dias[i])
	}

	var traslados []models.InstructorFichaTrasladoFecha
	if err := db.Where("ficha_id IN ?", ids).
		Where("(fecha_origen BETWEEN ? AND ?) OR (fecha_destino BETWEEN ? AND ?)", desde, hasta, desde, hasta).
		Find(&traslados).Error; err != nil {
		return loteSesionesFormacion{}, false
	}
	for i := range traslados {
		lote.traslados[traslados[i].FichaID] = append(lote.traslados[traslados[i].FichaID], traslados[i])
	}
	return lote, true
}

func filtrarSesionesConLote(
	calendario *CalendarioFormacionService,
	sesiones []repositories.SesionCasosBienestarRaw,
	lote loteSesionesFormacion,
) []repositories.SesionCasosBienestarRaw {
	validas := make([]repositories.SesionCasosBienestarRaw, 0, len(sesiones))
	for _, s := range sesiones {
		ficha := lote.fichas[s.FichaID]
		if ficha == nil || !ficha.Status {
			continue
		}
		ifc := lote.asignadas[claveInstructorFicha(s.FichaID, s.InstructorID)]
		if ifc == nil {
			continue
		}
		dias := lote.dias[claveInstructorFicha(s.FichaID, s.InstructorID)]
		if calendario.DebeTomarAsistenciaEnFechaConDatos(
			ficha, ifc, ficha.FichaDiasFormacion, dias, lote.traslados[s.FichaID], s.Fecha,
		) {
			validas = append(validas, s)
		}
	}
	return validas
}
