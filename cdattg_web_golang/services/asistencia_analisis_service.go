package services

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/dto"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

const analisisCacheTTL = 15 * time.Minute

func claveAnalisis(userID uint, roles []string, p AsistenciaAnalisisParams) string {
	copiados := append([]string(nil), roles...)
	sort.Strings(copiados)
	dia := 0
	if p.DiaSemanaID != nil {
		dia = *p.DiaSemanaID
	}
	apr := uint(0)
	if p.AprendizID != nil {
		apr = *p.AprendizID
	}
	regional, sede := uint(0), uint(0)
	if p.RegionalID != nil {
		regional = *p.RegionalID
	}
	if p.SedeID != nil {
		sede = *p.SedeID
	}
	return strings.Join([]string{
		strconv.FormatUint(uint64(userID), 10),
		strings.Join(copiados, ","),
		p.FechaDesde,
		p.FechaHasta,
		p.Jornada,
		p.FichaBusqueda,
		p.EstadoFicha,
		p.TipoFormacion,
		strconv.Itoa(dia),
		strconv.FormatUint(uint64(apr), 10),
		strconv.FormatUint(uint64(regional), 10),
		strconv.FormatUint(uint64(sede), 10),
		p.Semana,
		strconv.FormatBool(p.Historico),
	}, "|")
}

type AsistenciaAnalisisParams struct {
	FechaDesde    string
	FechaHasta    string
	RegionalID    *uint
	SedeID        *uint
	Jornada       string
	FichaBusqueda string // número de ficha o nombre de programa
	EstadoFicha   string // activas | inactivas | todas
	TipoFormacion string // FORMACION_REGULAR | MEDIA_TECNICA | FORMACION_COMPLEMENTARIA | vacío=todas
	AprendizID    *uint
	DiaSemanaID   *int
	Semana        string // lunes de la semana a consultar; vacío = semana anterior
	Historico     bool   // el resumen de cumplimiento arranca en el inicio de cada ficha
}

type AnalisisRegistrosAprendizParams struct {
	FechaDesde  string
	FechaHasta  string
	RegionalID  *uint
	SedeID      *uint
	FichaNumero string
	Busqueda    string
	AprendizID  *uint
}

type AnalisisExplorarParams struct {
	Query      string
	RegionalID *uint
	SedeID     *uint
}

type AnalisisAprendicesFichaParams struct {
	FechaDesde  string
	FechaHasta  string
	RegionalID  *uint
	SedeID      *uint
	FichaNumero string
	Busqueda    string
}

type AsistenciaAnalisisService interface {
	GetAnalisis(userID uint, roles []string, p AsistenciaAnalisisParams) (*dto.AsistenciaAnalisisResponse, error)
	ExplorarFichas(userID uint, roles []string, p AnalisisExplorarParams) (*dto.AnalisisExplorarFichasResponse, error)
	ListAprendicesFicha(userID uint, roles []string, p AnalisisAprendicesFichaParams) (*dto.AnalisisAprendicesFichaResponse, error)
	GetRegistrosAprendiz(userID uint, roles []string, p AnalisisRegistrosAprendizParams) (*dto.AnalisisRegistrosAprendizResponse, error)
}

type asistenciaAnalisisService struct {
	scopeSvc     DashboardScopeService
	fichaRepo    repositories.FichaRepository
	aprendizRepo repositories.AprendizRepository
	analisisRepo repositories.AsistenciaAnalisisRepository
	asistRepo    repositories.AsistenciaRepository
	calendario   *CalendarioFormacionService
	horarioSvc   *InstructorHorarioService
}

func NewAsistenciaAnalisisService() AsistenciaAnalisisService {
	return &asistenciaAnalisisService{
		scopeSvc:     NewDashboardScopeService(),
		fichaRepo:    repositories.NewFichaRepository(),
		aprendizRepo: repositories.NewAprendizRepository(),
		analisisRepo: repositories.NewAsistenciaAnalisisRepository(),
		asistRepo:    repositories.NewAsistenciaRepository(),
		calendario:   NewCalendarioFormacionService(),
		horarioSvc:   NewInstructorHorarioService(),
	}
}

var nombresDiaSemana = map[int]string{
	1: "Lunes", 2: "Martes", 3: "Miércoles", 4: "Jueves",
	5: "Viernes", 6: "Sábado", 7: "Domingo",
}

func normalizarEstadoFicha(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "inactivas":
		return "inactivas"
	case "todas":
		return "todas"
	default:
		return "activas"
	}
}

func (s *asistenciaAnalisisService) resolverFichaIDs(busqueda string, sedeIDs []uint) ([]uint, bool, error) {
	q := strings.TrimSpace(busqueda)
	if q == "" {
		return nil, false, nil
	}
	if f, err := s.fichaRepo.FindByFicha(q); err == nil && f != nil {
		return []uint{f.ID}, false, nil
	}
	ids, err := s.fichaRepo.FindIDsByFichaOPrograma(q, sedeIDs)
	if err != nil {
		return nil, false, err
	}
	if len(ids) == 0 {
		return nil, true, nil
	}
	return ids, false, nil
}

func (s *asistenciaAnalisisService) GetAnalisis(userID uint, roles []string, p AsistenciaAnalisisParams) (*dto.AsistenciaAnalisisResponse, error) {
	clave := claveAnalisis(userID, roles, p)
	return RecordarConsulta(clave, analisisCacheTTL, func() (*dto.AsistenciaAnalisisResponse, error) {
		return s.calcularAnalisis(userID, roles, p)
	})
}

func (s *asistenciaAnalisisService) calcularAnalisis(userID uint, roles []string, p AsistenciaAnalisisParams) (*dto.AsistenciaAnalisisResponse, error) {
	scope, err := s.scopeSvc.Resolve(userID, roles)
	if err != nil {
		return nil, err
	}
	sedeIDs, empty := s.scopeSvc.ResolveEffectiveSedes(scope, p.RegionalID, p.SedeID)
	if empty {
		return emptyAnalisisResponse(p), nil
	}

	desde, hasta, err := parseRangoAnalisis(p.FechaDesde, p.FechaHasta)
	if err != nil {
		return nil, err
	}
	jornada := strings.TrimSpace(p.Jornada)
	estadoFicha := normalizarEstadoFicha(p.EstadoFicha)
	tipoFormacion, errTipo := normalizeTipoFormacionFilter(p.TipoFormacion)
	if errTipo != nil {
		return nil, errTipo
	}

	fichaIDs, sinMatch, err := s.resolverFichaIDs(p.FichaBusqueda, sedeIDs)
	if err != nil {
		return nil, err
	}
	if sinMatch {
		return emptyAnalisisResponse(p), nil
	}

	filtrosSesion := repositories.AnalisisSesionFiltros{
		Jornada:       jornada,
		EstadoFicha:   estadoFicha,
		TipoFormacion: tipoFormacion,
	}
	horaPeriodo, err := s.buildHoraToma(desde, hasta, sedeIDs, fichaIDs, p.AprendizID, filtrosSesion)
	if err != nil {
		return nil, err
	}
	horaVida, err := s.buildHoraTomaVida(sedeIDs, fichaIDs, p.AprendizID, filtrosSesion)
	if err != nil {
		return nil, err
	}
	cumplimiento, fichasFiltro, err := s.buildCumplimiento(desde, hasta, sedeIDs, fichaIDs, filtrosSesion, horaPeriodo.sesionesPorFicha)
	if err != nil {
		return nil, err
	}
	if p.Historico {
		s.aplicarDiasDeVidaEnCumplimiento(&cumplimiento, fichasFiltro, horaVida.sesionesPorFicha, time.Now(), hasta.Add(-24*time.Hour))
	}
	igualarDetalleConCumplimiento(&horaVida.section, horaVida.sesionesPorFicha, cumplimiento, fichasFiltro)
	diaSemana, err := s.buildSemanaAnterior(p.Semana, sedeIDs, jornada, p.DiaSemanaID, fichaIDs, estadoFicha, tipoFormacion)
	if err != nil {
		return nil, err
	}
	return &dto.AsistenciaAnalisisResponse{
		FechaDesde:   desde.Format(time.DateOnly),
		FechaHasta:   hasta.Add(-24 * time.Hour).Format(time.DateOnly),
		HoraToma:     horaVida.section,
		Cumplimiento: cumplimiento,
		DiaSemana:    diaSemana,
	}, nil
}

func validarParamsRegistrosAprendiz(p AnalisisRegistrosAprendizParams) (fichaNum string, err error) {
	fichaNum = strings.TrimSpace(p.FichaNumero)
	if fichaNum == "" {
		return "", fmt.Errorf("ficha es obligatoria")
	}
	return fichaNum, nil
}

func fichaEnAlcanceSedes(ficha *models.FichaCaracterizacion, sedeIDs []uint) bool {
	if len(sedeIDs) == 0 || ficha.SedeID == nil {
		return true
	}
	for _, sid := range sedeIDs {
		if *ficha.SedeID == sid {
			return true
		}
	}
	return false
}

func (s *asistenciaAnalisisService) nombreProgramaFicha(ficha *models.FichaCaracterizacion) string {
	if nombre := models.NombreProgramaDisplay(ficha); nombre != "" {
		return nombre
	}
	if ficha == nil {
		return ""
	}
	f, err := s.fichaRepo.FindByID(ficha.ID)
	if err != nil || f == nil {
		return ""
	}
	return models.NombreProgramaDisplay(f)
}

func (s *asistenciaAnalisisService) resolverFichaEnAlcance(
	fichaNum string,
	userID uint,
	roles []string,
	regionalID, sedeID *uint,
) (*models.FichaCaracterizacion, []uint, error) {
	scope, err := s.scopeSvc.Resolve(userID, roles)
	if err != nil {
		return nil, nil, err
	}
	sedeIDs, empty := s.scopeSvc.ResolveEffectiveSedes(scope, regionalID, sedeID)
	if empty {
		return nil, nil, fmt.Errorf("sin alcance de sedes")
	}
	ficha, err := s.fichaRepo.FindByFicha(fichaNum)
	if err != nil {
		return nil, nil, fmt.Errorf("ficha no encontrada")
	}
	if !fichaEnAlcanceSedes(ficha, sedeIDs) {
		return nil, nil, fmt.Errorf("ficha fuera de su alcance")
	}
	return ficha, sedeIDs, nil
}

func (s *asistenciaAnalisisService) ExplorarFichas(
	userID uint,
	roles []string,
	p AnalisisExplorarParams,
) (*dto.AnalisisExplorarFichasResponse, error) {
	q := strings.TrimSpace(p.Query)
	if q == "" {
		return nil, fmt.Errorf("indique ficha, programa, nombre o documento")
	}
	scope, err := s.scopeSvc.Resolve(userID, roles)
	if err != nil {
		return nil, err
	}
	sedeIDs, empty := s.scopeSvc.ResolveEffectiveSedes(scope, p.RegionalID, p.SedeID)
	if empty {
		return &dto.AnalisisExplorarFichasResponse{Query: q, Fichas: []dto.AnalisisFichaExplorarItem{}}, nil
	}
	rows, err := s.analisisRepo.FindFichasExplorar(q, sedeIDs, 60)
	if err != nil {
		return nil, err
	}
	out := make([]dto.AnalisisFichaExplorarItem, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		out = append(out, dto.AnalisisFichaExplorarItem{
			FichaID:               r.FichaID,
			FichaNumero:           r.FichaNumero,
			ProgramaNombre:        r.ProgramaNombre,
			SedeNombre:            r.SedeNombre,
			JornadaNombre:         r.JornadaNombre,
			ModalidadNombre:       r.ModalidadNombre,
			InstructorNombre:      r.InstructorNombre,
			AmbienteNombre:        r.AmbienteNombre,
			CantidadAprendices:    r.CantidadAprendices,
			Status:                r.Status,
			CoincidenciasAprendiz: r.CoincidenciasAprendiz,
		})
	}
	return &dto.AnalisisExplorarFichasResponse{Query: q, Fichas: out}, nil
}

func (s *asistenciaAnalisisService) ListAprendicesFicha(
	userID uint,
	roles []string,
	p AnalisisAprendicesFichaParams,
) (*dto.AnalisisAprendicesFichaResponse, error) {
	fichaNum := strings.TrimSpace(p.FichaNumero)
	if fichaNum == "" {
		return nil, fmt.Errorf("ficha es obligatoria")
	}
	ficha, _, err := s.resolverFichaEnAlcance(fichaNum, userID, roles, p.RegionalID, p.SedeID)
	if err != nil {
		return nil, err
	}
	desde, hasta, err := parseRangoAnalisis(p.FechaDesde, p.FechaHasta)
	if err != nil {
		return nil, err
	}
	rows, err := s.analisisRepo.FindAprendicesResumenPorFicha(ficha.ID, desde, hasta, p.Busqueda)
	if err != nil {
		return nil, err
	}
	aprendices := make([]dto.AnalisisAprendizResumen, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		aprendices = append(aprendices, dto.AnalisisAprendizResumen{
			AprendizID:      r.AprendizID,
			NumeroDocumento: r.NumeroDocumento,
			NombreCompleto:  nombreCompletoDesdePartes(r.PrimerNombre, r.SegundoNombre, r.PrimerApellido, r.SegundoApellido),
			TotalRegistros:  r.TotalRegistros,
		})
	}
	return &dto.AnalisisAprendicesFichaResponse{
		FichaID:        ficha.ID,
		FichaNumero:    ficha.Ficha,
		ProgramaNombre: s.nombreProgramaFicha(ficha),
		Aprendices:     aprendices,
	}, nil
}

func nombreCompletoDesdePartes(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return strings.Join(out, " ")
}

func (s *asistenciaAnalisisService) GetRegistrosAprendiz(
	userID uint,
	roles []string,
	p AnalisisRegistrosAprendizParams,
) (*dto.AnalisisRegistrosAprendizResponse, error) {
	fichaNum, err := validarParamsRegistrosAprendiz(p)
	if err != nil {
		return nil, err
	}
	ficha, _, err := s.resolverFichaEnAlcance(fichaNum, userID, roles, p.RegionalID, p.SedeID)
	if err != nil {
		return nil, err
	}

	desde, hasta, err := parseRangoAnalisis(p.FechaDesde, p.FechaHasta)
	if err != nil {
		return nil, err
	}

	rows, err := s.analisisRepo.FindRegistrosAprendizPorFicha(ficha.ID, desde, hasta, p.Busqueda, p.AprendizID)
	if err != nil {
		return nil, err
	}

	return &dto.AnalisisRegistrosAprendizResponse{
		FichaID:        ficha.ID,
		FichaNumero:    ficha.Ficha,
		ProgramaNombre: s.nombreProgramaFicha(ficha),
		Aprendices:     agruparRegistrosAprendiz(rows),
	}, nil
}

func formatoHoraPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	loc := utils.AppLocation()
	s := t.In(loc).Format("15:04")
	return &s
}

func nombreCompletoAprendizRow(r repositories.AprendizRegistroRow) string {
	return nombreCompletoDesdePartes(r.PrimerNombre, r.SegundoNombre, r.PrimerApellido, r.SegundoApellido)
}

func agruparRegistrosAprendiz(rows []repositories.AprendizRegistroRow) []dto.AnalisisAprendizConRegistros {
	loc := utils.AppLocation()
	order := make([]uint, 0)
	byID := make(map[uint]*dto.AnalisisAprendizConRegistros)

	for i := range rows {
		r := &rows[i]
		entry, ok := byID[r.AprendizID]
		if !ok {
			entry = &dto.AnalisisAprendizConRegistros{
				AprendizID:      r.AprendizID,
				NumeroDocumento: r.NumeroDocumento,
				NombreCompleto:  nombreCompletoAprendizRow(*r),
				Registros:       make([]dto.AnalisisRegistroIngresoSalida, 0),
			}
			byID[r.AprendizID] = entry
			order = append(order, r.AprendizID)
		}
		entry.Registros = append(entry.Registros, dto.AnalisisRegistroIngresoSalida{
			AsistenciaID: r.AsistenciaID,
			Fecha:        r.Fecha.In(loc).Format(time.DateOnly),
			HoraIngreso:  formatoHoraPtr(r.HoraIngreso),
			HoraSalida:   formatoHoraPtr(r.HoraSalida),
		})
	}

	out := make([]dto.AnalisisAprendizConRegistros, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	return out
}

func emptyAnalisisResponse(p AsistenciaAnalisisParams) *dto.AsistenciaAnalisisResponse {
	return &dto.AsistenciaAnalisisResponse{
		FechaDesde: p.FechaDesde,
		FechaHasta: p.FechaHasta,
		HoraToma: dto.AnalisisHoraTomaSection{
			DetallePorFicha: []dto.AnalisisHoraTomaPorFicha{},
		},
		Cumplimiento: dto.AnalisisCumplimientoSection{Items: []dto.AnalisisCumplimientoFicha{}},
		DiaSemana: dto.AnalisisDiaSemanaSection{
			SemanaDesde:       "",
			SemanaHasta:       "",
			PorDia:            []dto.AnalisisDiaSemanaFila{},
			DiasMasAsistencia: []dto.AnalisisDiaRanking{},
		},
	}
}

func parseRangoAnalisis(desdeStr, hastaStr string) (time.Time, time.Time, error) {
	loc := utils.AppLocation()
	now := time.Now().In(loc)
	if strings.TrimSpace(hastaStr) == "" {
		hastaStr = now.Format(time.DateOnly)
	}
	if strings.TrimSpace(desdeStr) == "" {
		d := now.AddDate(0, 0, -89)
		desdeStr = d.Format(time.DateOnly)
	}
	desde, err := time.ParseInLocation(time.DateOnly, desdeStr, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("fecha_desde inválida")
	}
	hastaDay, err := time.ParseInLocation(time.DateOnly, hastaStr, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("fecha_hasta inválida")
	}
	hasta := hastaDay.Add(24 * time.Hour)
	if !desde.Before(hasta) {
		return time.Time{}, time.Time{}, fmt.Errorf("fecha_desde debe ser anterior a fecha_hasta")
	}
	return desde, hasta, nil
}

func formatoHoraDesdeMinutos(m int) string {
	if m < 0 {
		m = 0
	}
	h := m / 60
	mi := m % 60
	return fmt.Sprintf("%02d:%02d", h, mi)
}

func formatoHoraPromedio(vals []int) string {
	if len(vals) == 0 {
		return "—"
	}
	return formatoHoraDesdeMinutos(promedioMinutos(vals))
}

func promedioMinutos(vals []int) int {
	if len(vals) == 0 {
		return 0
	}
	sum := 0
	for _, v := range vals {
		sum += v
	}
	return int(math.Round(float64(sum) / float64(len(vals))))
}

type horaTomaBuildResult struct {
	section          dto.AnalisisHoraTomaSection
	sesionesPorFicha map[uint]*fichaSesionesAgrupadas
}

func (s *asistenciaAnalisisService) buildHoraToma(
	desde, hasta time.Time,
	sedeIDs []uint,
	fichaIDs []uint,
	aprendizID *uint,
	filtros repositories.AnalisisSesionFiltros,
) (horaTomaBuildResult, error) {
	rows, err := s.analisisRepo.FindSesionesDetalle(desde, hasta, sedeIDs, fichaIDs, aprendizID, filtros)
	if err != nil {
		return horaTomaBuildResult{}, err
	}
	loc := utils.AppLocation()
	agrupado := agruparSesionesPorFicha(rows, loc)

	allIngreso := make([]int, 0, len(rows))
	allSalida := make([]int, 0, len(rows))
	for _, entry := range agrupado {
		allIngreso = append(allIngreso, entry.minutosIngreso...)
		allSalida = append(allSalida, entry.minutosSalida...)
	}
	avgIngreso := promedioMinutos(allIngreso)
	avgSalida := promedioMinutos(allSalida)

	totalDias := make(map[string]struct{})
	detalle := make([]dto.AnalisisHoraTomaPorFicha, 0, len(agrupado))
	for fid, e := range agrupado {
		for fecha := range e.fechas {
			totalDias[fecha] = struct{}{}
		}
		detalle = append(detalle, dto.AnalisisHoraTomaPorFicha{
			FichaID:            fid,
			FichaNumero:        e.numero,
			ProgramaNombre:     e.programa,
			JornadaNombre:      e.jornada,
			FichaActiva:        e.activa,
			PromedioHora:       formatoHoraPromedio(e.minutosIngreso),
			PromedioHoraSalida: formatoHoraPromedio(e.minutosSalida),
			TotalSesiones:      e.totalSesiones,
			DiasConSesion:      len(e.fechas),
		})
	}
	sort.Slice(detalle, func(i, j int) bool { return detalle[i].FichaNumero < detalle[j].FichaNumero })

	totalSesiones := 0
	for _, e := range agrupado {
		totalSesiones += e.totalSesiones
	}
	return horaTomaBuildResult{
		section: dto.AnalisisHoraTomaSection{
			PromedioHora:          formatoHoraPromedio(allIngreso),
			PromedioMinutosDia:    avgIngreso,
			PromedioHoraSalida:    formatoHoraPromedio(allSalida),
			PromedioMinutosSalida: avgSalida,
			TotalSesiones:         totalSesiones,
			TotalDiasConSesion:    len(totalDias),
			DetallePorFicha:       detalle,
		},
		sesionesPorFicha: agrupado,
	}, nil
}

func (s *asistenciaAnalisisService) buildHoraTomaVida(
	sedeIDs []uint,
	fichaIDs []uint,
	aprendizID *uint,
	filtros repositories.AnalisisSesionFiltros,
) (horaTomaBuildResult, error) {
	rows, err := s.analisisRepo.FindSesionesDeVida(sedeIDs, fichaIDs, aprendizID, filtros)
	if err != nil {
		return horaTomaBuildResult{}, err
	}
	return armarHoraToma(rows), nil
}

func armarHoraToma(rows []repositories.SesionDetalleRow) horaTomaBuildResult {
	loc := utils.AppLocation()
	agrupado := agruparSesionesPorFicha(rows, loc)
	allIngreso := make([]int, 0, len(rows))
	allSalida := make([]int, 0, len(rows))
	for _, entry := range agrupado {
		allIngreso = append(allIngreso, entry.minutosIngreso...)
		allSalida = append(allSalida, entry.minutosSalida...)
	}
	detalle := make([]dto.AnalisisHoraTomaPorFicha, 0, len(agrupado))
	totalSesiones := 0
	for fid, entrada := range agrupado {
		totalSesiones += entrada.totalSesiones
		detalle = append(detalle, dto.AnalisisHoraTomaPorFicha{
			FichaID:            fid,
			FichaNumero:        entrada.numero,
			ProgramaNombre:     entrada.programa,
			JornadaNombre:      entrada.jornada,
			FichaActiva:        entrada.activa,
			PromedioHora:       formatoHoraPromedio(entrada.minutosIngreso),
			PromedioHoraSalida: formatoHoraPromedio(entrada.minutosSalida),
			TotalSesiones:      entrada.totalSesiones,
			DiasConSesion:      len(entrada.fechas),
		})
	}
	sort.Slice(detalle, func(i, j int) bool { return detalle[i].FichaNumero < detalle[j].FichaNumero })
	return horaTomaBuildResult{
		section: dto.AnalisisHoraTomaSection{
			PromedioHora:          formatoHoraPromedio(allIngreso),
			PromedioMinutosDia:    promedioMinutos(allIngreso),
			PromedioHoraSalida:    formatoHoraPromedio(allSalida),
			PromedioMinutosSalida: promedioMinutos(allSalida),
			TotalSesiones:         totalSesiones,
			TotalDiasConSesion:    0,
			DetallePorFicha:       detalle,
		},
		sesionesPorFicha: agrupado,
	}
}

func (s *asistenciaAnalisisService) fichaTieneFormacionEnDia(f *models.FichaCaracterizacion, dia time.Time) bool {
	if f == nil {
		return false
	}
	if s.calendario.EsDiaFestivoColombia(dia) {
		return false
	}
	if f.SedeID != nil && *f.SedeID > 0 && s.calendario.EsDiaSinFormacionSede(*f.SedeID, dia) {
		return false
	}
	if s.calendario.EsDiaSinFormacionFicha(f.ID, dia) {
		return false
	}
	diaID := WeekdayToDiaFormacionID(dia.Weekday())
	return len(s.horarioSvc.bloquesDiaFicha(f, diaID)) > 0
}

func rangoDiasFichaEnConsulta(f *models.FichaCaracterizacion, desde, hasta time.Time) (time.Time, time.Time) {
	loc := utils.AppLocation()
	start := desde.In(loc)
	end := hasta.Add(-time.Second).In(loc)
	if f.FechaInicio != nil {
		fi, _ := time.ParseInLocation(time.DateOnly, f.FechaInicio.Format(time.DateOnly), loc)
		if fi.After(start) {
			start = fi
		}
	}
	if f.FechaFin != nil {
		ff, _ := time.ParseInLocation(time.DateOnly, f.FechaFin.Format(time.DateOnly), loc)
		if ff.Before(end) {
			end = ff
		}
	}
	return start, end
}

func (s *asistenciaAnalisisService) buildCumplimiento(
	desde, hasta time.Time,
	sedeIDs []uint,
	fichaIDs []uint,
	filtros repositories.AnalisisSesionFiltros,
	sesionesPorFicha map[uint]*fichaSesionesAgrupadas,
) (dto.AnalisisCumplimientoSection, []models.FichaCaracterizacion, error) {
	fichas, err := s.fichaRepo.FindSolapandoRango(desde, hasta, sedeIDs, filtros.Jornada, false, filtros.EstadoFicha)
	if err != nil {
		return dto.AnalisisCumplimientoSection{}, nil, err
	}
	fichas = filtrarFichasPorIDs(fichas, fichaIDs)
	fichas = filtrarFichasPorTipoFormacion(fichas, filtros.TipoFormacion)
	s.precargarCalendarioFichas(fichas, desde, hasta)

	items := make([]dto.AnalisisCumplimientoFicha, 0, len(fichas))
	for i := range fichas {
		f := &fichas[i]
		entry := sesionesPorFicha[f.ID]
		totalSesiones := 0
		if entry != nil {
			totalSesiones = entry.totalSesiones
		}
		item, err := s.itemCumplimientoFicha(f, desde, hasta, fechasSesionFicha(sesionesPorFicha, f.ID), totalSesiones)
		if err != nil {
			return dto.AnalisisCumplimientoSection{}, nil, err
		}
		if item != nil {
			items = append(items, *item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].PctCumplimiento < items[j].PctCumplimiento })
	return dto.AnalisisCumplimientoSection{Items: items}, fichas, nil
}

// igualarDetalleConCumplimiento deja en A exactamente las fichas que muestra B.
// Una ficha fuera de ese filtro se quita. Si no tiene tomas, el promedio queda vacío y las sesiones en cero.
func igualarDetalleConCumplimiento(
	hora *dto.AnalisisHoraTomaSection,
	sesiones map[uint]*fichaSesionesAgrupadas,
	cumpl dto.AnalisisCumplimientoSection,
	fichas []models.FichaCaracterizacion,
) {
	if hora == nil {
		return
	}
	permitidas := make(map[uint]struct{}, len(cumpl.Items))
	for i := range cumpl.Items {
		permitidas[cumpl.Items[i].FichaID] = struct{}{}
	}
	filtradas := make([]dto.AnalisisHoraTomaPorFicha, 0, len(cumpl.Items))
	presentes := make(map[uint]struct{}, len(cumpl.Items))
	for i := range hora.DetallePorFicha {
		row := hora.DetallePorFicha[i]
		if _, ok := permitidas[row.FichaID]; !ok {
			continue
		}
		filtradas = append(filtradas, row)
		presentes[row.FichaID] = struct{}{}
	}
	estado := make(map[uint]bool, len(fichas))
	for i := range fichas {
		estado[fichas[i].ID] = fichas[i].Status
	}
	for i := range cumpl.Items {
		item := &cumpl.Items[i]
		if _, ok := presentes[item.FichaID]; ok {
			continue
		}
		filtradas = append(filtradas, dto.AnalisisHoraTomaPorFicha{
			FichaID:            item.FichaID,
			FichaNumero:        item.FichaNumero,
			ProgramaNombre:     item.ProgramaNombre,
			JornadaNombre:      item.JornadaNombre,
			FichaActiva:        estado[item.FichaID],
			PromedioHora:       "—",
			PromedioHoraSalida: "—",
			TotalSesiones:      0,
		})
	}
	sort.Slice(filtradas, func(i, j int) bool { return filtradas[i].FichaNumero < filtradas[j].FichaNumero })
	hora.DetallePorFicha = filtradas

	ingresos := make([]int, 0)
	salidas := make([]int, 0)
	total := 0
	for i := range filtradas {
		total += filtradas[i].TotalSesiones
		entrada := sesiones[filtradas[i].FichaID]
		if entrada == nil {
			continue
		}
		ingresos = append(ingresos, entrada.minutosIngreso...)
		salidas = append(salidas, entrada.minutosSalida...)
	}
	hora.TotalSesiones = total
	hora.PromedioHora = formatoHoraPromedio(ingresos)
	hora.PromedioMinutosDia = promedioMinutos(ingresos)
	hora.PromedioHoraSalida = formatoHoraPromedio(salidas)
	hora.PromedioMinutosSalida = promedioMinutos(salidas)
}

// rangoSemanaAnteriorCompleta devuelve [lunes, lunes) de la semana calendario anterior a la actual.
func rangoSemanaAnteriorCompleta(ref time.Time) (time.Time, time.Time) {
	loc := utils.AppLocation()
	ref = ref.In(loc)
	daysSinceMonday := int(ref.Weekday() - time.Monday)
	if ref.Weekday() == time.Sunday {
		daysSinceMonday = 6
	}
	mondayThisWeek := ref.AddDate(0, 0, -daysSinceMonday)
	mondayPrev := mondayThisWeek.AddDate(0, 0, -7)
	return mondayPrev, mondayThisWeek
}

// rangoSemanaElegida devuelve [lunes, lunes siguiente) de la semana pedida.
// Sin fecha, usa la semana calendario anterior a hoy.
func rangoSemanaElegida(semana string, ahora time.Time) (time.Time, time.Time, error) {
	if strings.TrimSpace(semana) == "" {
		desde, hasta := rangoSemanaAnteriorCompleta(ahora)
		return desde, hasta, nil
	}
	loc := utils.AppLocation()
	dia, err := time.ParseInLocation(time.DateOnly, strings.TrimSpace(semana), loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("semana inválida")
	}
	daysSinceMonday := int(dia.Weekday() - time.Monday)
	if dia.Weekday() == time.Sunday {
		daysSinceMonday = 6
	}
	monday := time.Date(dia.Year(), dia.Month(), dia.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, -daysSinceMonday)
	hoyLunes, _ := rangoSemanaAnteriorCompleta(ahora)
	lunesActual := hoyLunes.AddDate(0, 0, 7)
	if monday.After(lunesActual) {
		return time.Time{}, time.Time{}, fmt.Errorf("la semana todavía no existe")
	}
	return monday, monday.AddDate(0, 0, 7), nil
}

func (s *asistenciaAnalisisService) buildSemanaAnterior(
	semana string,
	sedeIDs []uint,
	jornada string,
	diaSemanaID *int,
	fichaIDs []uint,
	estadoFicha string,
	tipoFormacion string,
) (dto.AnalisisDiaSemanaSection, error) {
	loc := utils.AppLocation()
	desde, hasta, err := rangoSemanaElegida(semana, time.Now())
	if err != nil {
		return dto.AnalisisDiaSemanaSection{}, err
	}
	endDay := hasta.Add(-time.Second)

	porDia := make([]dto.AnalisisDiaSemanaFila, 0, 7)
	rankingRows := make([]dto.AnalisisDiaRanking, 0, 7)

	if material, errMat := s.materialSemanaAnterior(desde, hasta, sedeIDs, jornada, fichaIDs, estadoFicha, tipoFormacion); errMat != nil {
		return dto.AnalisisDiaSemanaSection{}, errMat
	} else if material != nil {
		for d := desde.In(loc); !d.After(endDay); d = d.AddDate(0, 0, 1) {
			diaID := int(WeekdayToDiaFormacionID(d.Weekday()))
			if diaSemanaID != nil && *diaSemanaID > 0 && diaID != *diaSemanaID {
				continue
			}
			diaRes := s.diaDesdeMaterialSemana(material, d, jornada, tipoFormacion)
			porDia = append(porDia, diaRes.filas...)
			if diaRes.ranking != nil {
				rankingRows = append(rankingRows, *diaRes.ranking)
			}
		}
		return cerrarSemanaAnterior(desde, endDay, porDia, rankingRows), nil
	}

	for d := desde.In(loc); !d.After(endDay); d = d.AddDate(0, 0, 1) {
		diaID := int(WeekdayToDiaFormacionID(d.Weekday()))
		if diaSemanaID != nil && *diaSemanaID > 0 && diaID != *diaSemanaID {
			continue
		}
		diaRes, err := s.procesarDiaSemanaAnterior(d, sedeIDs, jornada, fichaIDs, estadoFicha, tipoFormacion)
		if err != nil {
			return dto.AnalisisDiaSemanaSection{}, err
		}
		porDia = append(porDia, diaRes.filas...)
		if diaRes.ranking != nil {
			rankingRows = append(rankingRows, *diaRes.ranking)
		}
	}

	return cerrarSemanaAnterior(desde, endDay, porDia, rankingRows), nil
}

func cerrarSemanaAnterior(desde, endDay time.Time, porDia []dto.AnalisisDiaSemanaFila, rankingRows []dto.AnalisisDiaRanking) dto.AnalisisDiaSemanaSection {
	sort.Slice(porDia, func(i, j int) bool {
		if porDia[i].Fecha != porDia[j].Fecha {
			return porDia[i].Fecha < porDia[j].Fecha
		}
		return porDia[i].JornadaNombre < porDia[j].JornadaNombre
	})
	sort.Slice(rankingRows, func(i, j int) bool {
		if rankingRows[i].Vinieron != rankingRows[j].Vinieron {
			return rankingRows[i].Vinieron > rankingRows[j].Vinieron
		}
		return rankingRows[i].Pct > rankingRows[j].Pct
	})
	return dto.AnalisisDiaSemanaSection{
		SemanaDesde:       desde.Format(time.DateOnly),
		SemanaHasta:       endDay.Format(time.DateOnly),
		PorDia:            porDia,
		DiasMasAsistencia: rankingRows,
	}
}
