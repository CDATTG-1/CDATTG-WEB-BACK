package services

import (
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/config"
	"github.com/sena/cdattg-web-golang/database"
	"github.com/sena/cdattg-web-golang/dto"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
)

// InstructorAgendaService expande eventos de programación por semana.
type InstructorAgendaService struct {
	fichaRepo         repositories.FichaRepository
	instFichaRepo     repositories.InstructorFichaRepository
	instFichaDiasRepo repositories.InstructorFichaDiasRepository
	trasladoFechaRepo repositories.InstructorFichaTrasladoFechaRepository
	instRepo          repositories.InstructorRepository
	horarioSvc        *InstructorHorarioService
	fichasLista       map[uint]*models.FichaCaracterizacion
	diasPorFicha      map[uint][]models.InstructorFichaDias
	trasladosPorFicha map[uint][]models.InstructorFichaTrasladoFecha
	instructorListo   *models.Instructor
}

func NewInstructorAgendaService() *InstructorAgendaService {
	return &InstructorAgendaService{
		fichaRepo:         repositories.NewFichaRepository(),
		instFichaRepo:     repositories.NewInstructorFichaRepository(),
		instFichaDiasRepo: repositories.NewInstructorFichaDiasRepository(),
		trasladoFechaRepo: repositories.NewInstructorFichaTrasladoFechaRepository(),
		instRepo:          repositories.NewInstructorRepository(),
		horarioSvc:        NewInstructorHorarioService(),
	}
}

func parseFechaLocal(s string) (time.Time, error) {
	return time.ParseInLocation(time.DateOnly, s, time.Local)
}

func nombreDiaPorID(id uint) string {
	return nombreDia(id)
}

// AgendaInstructor devuelve eventos del instructor en el rango [desde, hasta].
func (s *InstructorAgendaService) AgendaInstructor(instructorID uint, desde, hasta string) (*dto.InstructorAgendaResponse, error) {
	d0, err := parseFechaLocal(desde)
	if err != nil {
		return nil, err
	}
	d1, err := parseFechaLocal(hasta)
	if err != nil {
		return nil, err
	}
	assignments, err := s.instFichaRepo.FindByInstructorID(instructorID)
	if err != nil {
		return nil, err
	}
	s.precargarAgenda(instructorID, assignments, d0, d1)
	var eventos []dto.InstructorAgendaEvent
	for _, asg := range assignments {
		evs, err := s.expandirAsignacion(asg, d0, d1, nil)
		if err != nil {
			return nil, err
		}
		eventos = append(eventos, evs...)
	}
	return &dto.InstructorAgendaResponse{Desde: desde, Hasta: hasta, Eventos: eventos}, nil
}

// AgendaFicha devuelve eventos de todos los instructores de la ficha en el rango.
func (s *InstructorAgendaService) AgendaFicha(fichaID uint, desde, hasta string) (*dto.InstructorAgendaResponse, error) {
	d0, err := parseFechaLocal(desde)
	if err != nil {
		return nil, err
	}
	d1, err := parseFechaLocal(hasta)
	if err != nil {
		return nil, err
	}
	assignments, err := s.instFichaRepo.FindByFichaID(fichaID)
	if err != nil {
		return nil, err
	}
	var eventos []dto.InstructorAgendaEvent
	for _, asg := range assignments {
		evs, err := s.expandirAsignacion(asg, d0, d1, &fichaID)
		if err != nil {
			return nil, err
		}
		eventos = append(eventos, evs...)
	}
	return &dto.InstructorAgendaResponse{Desde: desde, Hasta: hasta, Eventos: eventos}, nil
}

type agendaContexto struct {
	progNombre     string
	sedeNombre     string
	ambienteNombre string
	instNombre     string
	instDoc        string
	vigInicio      *time.Time
	vigFin         *time.Time
	diaSet         map[uint]bool
}

func (s *InstructorAgendaService) cargarContextoAgenda(
	asg models.InstructorFichaCaracterizacion,
	ficha *models.FichaCaracterizacion,
	diaIDs []uint,
) agendaContexto {
	fichaInicio, fichaFin := config.FechasVigenciaFicha(ficha)
	ctx := agendaContexto{
		vigInicio: intersectarVigencia(fichaInicio, asg.FechaInicio),
		vigFin:    intersectarVigenciaFin(fichaFin, asg.FechaFin),
		diaSet:    make(map[uint]bool, len(diaIDs)),
	}
	for _, id := range diaIDs {
		ctx.diaSet[id] = true
	}
	inst := s.instructorListo
	var errInst error
	if inst == nil || inst.ID != asg.InstructorID {
		inst, errInst = s.instRepo.FindByID(asg.InstructorID)
		if errInst == nil {
			s.instructorListo = inst
		}
	}
	if inst != nil {
		if inst.Persona != nil {
			ctx.instNombre = inst.Persona.GetFullName()
			ctx.instDoc = inst.Persona.NumeroDocumento
		} else {
			ctx.instNombre = inst.NombreCompletoCache
			ctx.instDoc = inst.NumeroDocumentoCache
		}
	}
	if ficha.ProgramaFormacion != nil {
		ctx.progNombre = ficha.ProgramaFormacion.Nombre
	}
	if strings.TrimSpace(ctx.progNombre) == "" {
		ctx.progNombre = strings.TrimSpace(ficha.Nombre)
	}
	if ficha.Sede != nil {
		ctx.sedeNombre = ficha.Sede.Nombre
	}
	ctx.ambienteNombre = formatAmbienteRuta(ficha.Ambiente)
	return ctx
}

func (s *InstructorAgendaService) eventosEnRango(
	ficha *models.FichaCaracterizacion,
	asg models.InstructorFichaCaracterizacion,
	desde, hasta time.Time,
	ctx agendaContexto,
	traslados []models.InstructorFichaTrasladoFecha,
) []dto.InstructorAgendaEvent {
	var eventos []dto.InstructorAgendaEvent
	for d := desde; !d.After(hasta); d = d.AddDate(0, 0, 1) {
		diaID := WeekdayToDiaFormacionID(d.Weekday())
		diaMomento := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		if !diaDentroDeVigencia(diaMomento, ctx.vigInicio, ctx.vigFin) {
			continue
		}
		if ctx.diaSet[diaID] && !instructorCedeSesionTraslado(traslados, asg.InstructorID, d) {
			eventos = appendEventosDiaFicha(eventos, ficha, asg, d, diaID, ctx, s.horarioSvc)
		}
		if diaPrestado, ok := instructorSesionPrestadaTraslado(traslados, asg.InstructorID, d); ok {
			eventos = appendEventosDiaFicha(eventos, ficha, asg, d, diaPrestado, ctx, s.horarioSvc)
		}
	}
	return eventos
}

func (s *InstructorAgendaService) expandirAsignacion(
	asg models.InstructorFichaCaracterizacion,
	desde, hasta time.Time,
	fichaFilter *uint,
) ([]dto.InstructorAgendaEvent, error) {
	ficha := s.fichasLista[asg.FichaID]
	var err error
	if ficha == nil {
		ficha, err = s.fichaRepo.FindByID(asg.FichaID)
		if err != nil || ficha == nil || !ficha.Status {
			return nil, nil
		}
	} else if !ficha.Status {
		return nil, nil
	}
	if fichaFilter != nil && *fichaFilter != asg.FichaID {
		return nil, nil
	}
	var diasInst []models.InstructorFichaDias
	if s.diasPorFicha != nil {
		diasInst = s.diasPorFicha[asg.FichaID]
	} else {
		diasInst, err = s.instFichaDiasRepo.FindByInstructorAndFicha(asg.InstructorID, asg.FichaID)
		if err != nil {
			return nil, err
		}
	}
	diaIDs := diaIDsProgramadosInstructor(diasInst)
	if len(diaIDs) == 0 {
		for _, fd := range ficha.FichaDiasFormacion {
			if fd.DiaFormacionID > 0 {
				diaIDs = append(diaIDs, fd.DiaFormacionID)
			}
		}
	}
	ctx := s.cargarContextoAgenda(asg, ficha, diaIDs)
	var traslados []models.InstructorFichaTrasladoFecha
	if s.trasladosPorFicha != nil {
		traslados = s.trasladosPorFicha[ficha.ID]
	} else {
		traslados, err = s.trasladoFechaRepo.FindByFichaInRange(ficha.ID, desde, hasta)
		if err != nil {
			return nil, err
		}
	}
	return s.eventosEnRango(ficha, asg, desde, hasta, ctx, traslados), nil
}

func (s *InstructorAgendaService) precargarAgenda(instructorID uint, assignments []models.InstructorFichaCaracterizacion, desde, hasta time.Time) {
	db := database.GetDB()
	if db == nil || len(assignments) == 0 {
		return
	}
	ids := make([]uint, 0, len(assignments))
	visto := make(map[uint]struct{})
	for _, asg := range assignments {
		if _, ya := visto[asg.FichaID]; ya {
			continue
		}
		visto[asg.FichaID] = struct{}{}
		ids = append(ids, asg.FichaID)
	}
	var fichas []models.FichaCaracterizacion
	if err := db.Where("id IN ?", ids).
		Preload("ProgramaFormacion").Preload("Sede").Preload("Jornada").
		Preload("FichaDiasFormacion").Preload("Ambiente.Piso.Bloque").
		Find(&fichas).Error; err != nil {
		return
	}
	s.fichasLista = make(map[uint]*models.FichaCaracterizacion, len(fichas))
	for i := range fichas {
		s.fichasLista[fichas[i].ID] = &fichas[i]
	}
	var dias []models.InstructorFichaDias
	if err := db.Where("instructor_id = ? AND ficha_id IN ?", instructorID, ids).Find(&dias).Error; err != nil {
		s.fichasLista = nil
		return
	}
	s.diasPorFicha = make(map[uint][]models.InstructorFichaDias)
	for i := range dias {
		s.diasPorFicha[dias[i].FichaID] = append(s.diasPorFicha[dias[i].FichaID], dias[i])
	}
	var traslados []models.InstructorFichaTrasladoFecha
	if err := db.Where("ficha_id IN ?", ids).
		Where("(fecha_origen BETWEEN ? AND ?) OR (fecha_destino BETWEEN ? AND ?)", desde, hasta, desde, hasta).
		Find(&traslados).Error; err != nil {
		s.fichasLista = nil
		s.diasPorFicha = nil
		return
	}
	s.trasladosPorFicha = make(map[uint][]models.InstructorFichaTrasladoFecha)
	for i := range traslados {
		s.trasladosPorFicha[traslados[i].FichaID] = append(s.trasladosPorFicha[traslados[i].FichaID], traslados[i])
	}
}
