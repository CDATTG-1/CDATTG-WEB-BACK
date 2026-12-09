package services

import (
	"sort"
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/database"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

const msgInstructorSinAsignar = "Sin asignar"

// InstructorResponsableResolver determina quién debe tomar asistencia hoy en una ficha.
type loteInstructoresFicha struct {
	ifcs      []models.InstructorFichaCaracterizacion
	dias      map[uint][]models.InstructorFichaDias
	traslados []models.InstructorFichaTrasladoFecha
}

type InstructorResponsableResolver struct {
	calendario    *CalendarioFormacionService
	instFichaRepo repositories.InstructorFichaRepository
	fichaRepo     repositories.FichaRepository
	loteListo     bool
	lote          map[uint]loteInstructoresFicha
}

func NewInstructorResponsableResolver(calendario *CalendarioFormacionService) *InstructorResponsableResolver {
	return &InstructorResponsableResolver{
		calendario:    calendario,
		instFichaRepo: repositories.NewInstructorFichaRepository(),
		fichaRepo:     repositories.NewFichaRepository(),
	}
}

func instructorNombreFromModel(inst *models.Instructor) string {
	if inst == nil {
		return ""
	}
	if inst.Persona != nil {
		return inst.Persona.GetFullName()
	}
	return strings.TrimSpace(inst.NombreCompletoCache)
}

func (r *InstructorResponsableResolver) nombreFromInstructorFichas(ficha *models.FichaCaracterizacion, instructorID uint) string {
	for j := range ficha.InstructorFichas {
		if ficha.InstructorFichas[j].InstructorID != instructorID || ficha.InstructorFichas[j].Instructor == nil {
			continue
		}
		return instructorNombreFromModel(ficha.InstructorFichas[j].Instructor)
	}
	return ""
}

func (r *InstructorResponsableResolver) nombreInstructorFicha(ifc models.InstructorFichaCaracterizacion, fichaID uint) string {
	if ifc.Instructor != nil {
		if nombre := instructorNombreFromModel(ifc.Instructor); nombre != "" {
			return nombre
		}
	}
	ficha, errInst := r.fichaRepo.FindByIDWithInstructoresAndAprendices(fichaID)
	if errInst != nil || ficha == nil {
		return ""
	}
	return r.nombreFromInstructorFichas(ficha, ifc.InstructorID)
}

func (r *InstructorResponsableResolver) fallbackInstructorPrincipal(ficha models.FichaCaracterizacion) (string, *uint) {
	if ficha.InstructorID == nil || *ficha.InstructorID == 0 {
		return msgInstructorSinAsignar, nil
	}
	if ficha.Instructor != nil {
		if nombre := instructorNombreFromModel(ficha.Instructor); nombre != "" {
			return nombre, ficha.InstructorID
		}
	}
	full, err := r.fichaRepo.FindByID(ficha.ID)
	if err != nil || full == nil || full.Instructor == nil {
		return msgInstructorSinAsignar, nil
	}
	return instructorNombreFromModel(full.Instructor), ficha.InstructorID
}

func parseFechaDashboard(fecha string) time.Time {
	loc := utils.AppLocation()
	fechaT, err := time.ParseInLocation(time.DateOnly, fecha, loc)
	if err != nil {
		return time.Now().In(loc)
	}
	return fechaT
}

func (r *InstructorResponsableResolver) collectNombresInstructoresSesion(
	ficha models.FichaCaracterizacion,
	fechaT time.Time,
) ([]string, *uint) {
	list, err := r.instFichaRepo.FindByFichaID(ficha.ID)
	if err != nil {
		list = nil
	}
	nombres := make([]string, 0)
	var firstID *uint
	for i := range list {
		ifc := list[i]
		if !r.calendario.EsSesionFormacionValida(ficha.ID, ifc.InstructorID, fechaT) {
			continue
		}
		nombre := r.nombreInstructorFicha(ifc, ficha.ID)
		if nombre == "" {
			continue
		}
		nombres = append(nombres, nombre)
		if firstID == nil {
			id := ifc.InstructorID
			firstID = &id
		}
	}
	return nombres, firstID
}

func (r *InstructorResponsableResolver) NombresParaFicha(ficha models.FichaCaracterizacion, fecha string) (string, *uint) {
	if r.loteListo {
		return r.nombresDesdeLote(ficha, fecha)
	}
	nombres, firstID := r.collectNombresInstructoresSesion(ficha, parseFechaDashboard(fecha))
	if len(nombres) == 0 {
		return r.fallbackInstructorPrincipal(ficha)
	}
	sort.Strings(nombres)
	return strings.Join(nombres, ", "), firstID
}

func (r *InstructorResponsableResolver) nombresDesdeLote(ficha models.FichaCaracterizacion, fecha string) (string, *uint) {
	datos := r.lote[ficha.ID]
	fechaT := parseFechaDashboard(fecha)
	nombres := make([]string, 0)
	var firstID *uint
	for i := range datos.ifcs {
		ifc := datos.ifcs[i]
		if !r.calendario.DebeTomarAsistenciaEnFechaConDatos(&ficha, &ifc, ficha.FichaDiasFormacion, datos.dias[ifc.InstructorID], datos.traslados, fechaT) {
			continue
		}
		nombre := instructorNombreFromModel(ifc.Instructor)
		if nombre == "" {
			continue
		}
		nombres = append(nombres, nombre)
		if firstID == nil {
			id := ifc.InstructorID
			firstID = &id
		}
	}
	if len(nombres) == 0 {
		return r.fallbackInstructorPrincipal(ficha)
	}
	sort.Strings(nombres)
	return strings.Join(nombres, ", "), firstID
}

// prepararLote carga instructores, días y traslados de esas fichas de una vez.
func (r *InstructorResponsableResolver) prepararLote(fichas []models.FichaCaracterizacion, fecha string) {
	if r == nil || r.calendario == nil || database.GetDB() == nil || len(fichas) == 0 {
		return
	}
	ids := make([]uint, len(fichas))
	for i := range fichas {
		ids[i] = fichas[i].ID
	}
	db := database.GetDB()
	var asignaciones []models.InstructorFichaCaracterizacion
	if err := db.Where("ficha_id IN ?", ids).Preload("Instructor").Preload("Instructor.Persona").Find(&asignaciones).Error; err != nil {
		return
	}
	var dias []models.InstructorFichaDias
	if err := db.Where("ficha_id IN ?", ids).Find(&dias).Error; err != nil {
		return
	}
	dia := fechaCalendario(parseFechaDashboard(fecha))
	var traslados []models.InstructorFichaTrasladoFecha
	if err := db.Where("ficha_id IN ?", ids).
		Where("(fecha_origen BETWEEN ? AND ?) OR (fecha_destino BETWEEN ? AND ?)", dia, dia, dia, dia).
		Find(&traslados).Error; err != nil {
		return
	}
	_ = r.calendario.PrecargarSinFormacionFichas(ids, dia, dia)
	lote := make(map[uint]loteInstructoresFicha, len(fichas))
	for i := range fichas {
		lote[fichas[i].ID] = loteInstructoresFicha{dias: map[uint][]models.InstructorFichaDias{}}
	}
	for i := range asignaciones {
		item := lote[asignaciones[i].FichaID]
		item.ifcs = append(item.ifcs, asignaciones[i])
		lote[asignaciones[i].FichaID] = item
	}
	for i := range dias {
		item := lote[dias[i].FichaID]
		if item.dias == nil {
			item.dias = map[uint][]models.InstructorFichaDias{}
		}
		item.dias[dias[i].InstructorID] = append(item.dias[dias[i].InstructorID], dias[i])
		lote[dias[i].FichaID] = item
	}
	for i := range traslados {
		item := lote[traslados[i].FichaID]
		item.traslados = append(item.traslados, traslados[i])
		lote[traslados[i].FichaID] = item
	}
	r.lote = lote
	r.loteListo = true
}
