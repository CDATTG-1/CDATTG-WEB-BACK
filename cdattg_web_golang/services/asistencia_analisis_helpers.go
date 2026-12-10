package services

import (
	"math"
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/dto"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

type cumplimientoDiasResult struct {
	programados int
	conSesion   int
	detalle     []dto.AnalisisCumplimientoDia
	resumen     dto.AnalisisCumplimientoResumen
}

type semanaDiaResult struct {
	filas   []dto.AnalisisDiaSemanaFila
	ranking *dto.AnalisisDiaRanking
}

// fichaSesionesAgrupadas fuente única de conteo de sesiones (bloques A y B).
type fichaSesionesAgrupadas struct {
	numero         string
	programa       string
	jornada        string
	activa         bool
	totalSesiones  int
	fechas         map[string]struct{}
	minutosIngreso []int
	minutosSalida  []int
}

func minutosDeHora(t *time.Time, loc *time.Location) (int, bool) {
	if t == nil {
		return 0, false
	}
	local := t.In(loc)
	return local.Hour()*60 + local.Minute(), true
}

func agruparSesionesPorFicha(rows []repositories.SesionDetalleRow, loc *time.Location) map[uint]*fichaSesionesAgrupadas {
	out := make(map[uint]*fichaSesionesAgrupadas)
	for i := range rows {
		row := &rows[i]
		entry := out[row.FichaID]
		if entry == nil {
			entry = &fichaSesionesAgrupadas{
				numero:   row.FichaNumero,
				programa: row.ProgramaNombre,
				jornada:  row.JornadaNombre,
				activa:   row.FichaActiva,
				fechas:   make(map[string]struct{}),
			}
			out[row.FichaID] = entry
		}
		entry.totalSesiones++
		fechaKey := row.Fecha.In(loc).Format(time.DateOnly)
		entry.fechas[fechaKey] = struct{}{}
		if m, ok := minutosDeHora(row.PrimeraHora, loc); ok {
			entry.minutosIngreso = append(entry.minutosIngreso, m)
		}
		if m, ok := minutosDeHora(row.UltimaHora, loc); ok {
			entry.minutosSalida = append(entry.minutosSalida, m)
		}
	}
	return out
}

func fechasSesionFicha(agrupado map[uint]*fichaSesionesAgrupadas, fichaID uint) map[string]struct{} {
	entry := agrupado[fichaID]
	if entry == nil {
		return map[string]struct{}{}
	}
	out := make(map[string]struct{}, len(entry.fechas))
	for k := range entry.fechas {
		out[k] = struct{}{}
	}
	return out
}

func filtrarFichasPorIDs(fichas []models.FichaCaracterizacion, fichaIDs []uint) []models.FichaCaracterizacion {
	if len(fichaIDs) == 0 {
		return fichas
	}
	permitidos := make(map[uint]struct{}, len(fichaIDs))
	for _, id := range fichaIDs {
		permitidos[id] = struct{}{}
	}
	out := make([]models.FichaCaracterizacion, 0, len(fichaIDs))
	for i := range fichas {
		if _, ok := permitidos[fichas[i].ID]; ok {
			out = append(out, fichas[i])
		}
	}
	return out
}

func filtrarFichasPorTipoFormacion(fichas []models.FichaCaracterizacion, tipoFormacion string) []models.FichaCaracterizacion {
	tipo := strings.TrimSpace(tipoFormacion)
	if tipo == "" {
		return fichas
	}
	out := make([]models.FichaCaracterizacion, 0, len(fichas))
	for i := range fichas {
		if tipoFormacionEfectivo(fichas[i].TipoFormacion) == tipo {
			out = append(out, fichas[i])
		}
	}
	return out
}

func fichaPasaFiltroIDs(fichaID uint, fichaIDs []uint) bool {
	if len(fichaIDs) == 0 {
		return true
	}
	for _, id := range fichaIDs {
		if id == fichaID {
			return true
		}
	}
	return false
}

func sedeIDUnica(sedeIDs []uint) *uint {
	if len(sedeIDs) != 1 {
		return nil
	}
	return &sedeIDs[0]
}

// fichaExistiaElDia dice si la ficha ya tenía fecha o ya estaba registrada ese día.
func fichaExistiaElDia(f models.FichaCaracterizacion, dia time.Time) bool {
	inicio, ok := inicioVidaFicha(f)
	if !ok {
		return true
	}
	diaCivil := fechaCalendario(dia).Format(time.DateOnly)
	if diaCivil < inicio {
		return false
	}
	if f.FechaFin != nil && !f.FechaFin.IsZero() && diaCivil > fechaCalendario(*f.FechaFin).Format(time.DateOnly) {
		return false
	}
	if f.FechaInactivacion != nil && !f.FechaInactivacion.IsZero() && diaCivil > fechaCalendario(*f.FechaInactivacion).Format(time.DateOnly) {
		return false
	}
	return true
}

func inicioVidaFicha(f models.FichaCaracterizacion) (string, bool) {
	if f.FechaInicio != nil && !f.FechaInicio.IsZero() {
		return fechaCalendario(*f.FechaInicio).Format(time.DateOnly), true
	}
	if f.CreatedAt.IsZero() {
		return "", false
	}
	enBogota := f.CreatedAt.In(utils.AppLocation())
	return enBogota.Format(time.DateOnly), true
}

func fichaPasaFiltrosAnalisis(
	f *models.FichaCaracterizacion,
	d time.Time,
	fichaIDs []uint,
	jornada string,
	tipoFormacion string,
	s *asistenciaAnalisisService,
) bool {
	if f == nil || !fichaExistiaElDia(*f, d) {
		return false
	}
	if !fichaPasaFiltroIDs(f.ID, fichaIDs) {
		return false
	}
	if jornada != "" && (f.Jornada == nil || f.Jornada.Nombre != jornada) {
		return false
	}
	if tipo := strings.TrimSpace(tipoFormacion); tipo != "" && tipoFormacionEfectivo(f.TipoFormacion) != tipo {
		return false
	}
	return s.fichaTieneFormacionEnDia(f, d)
}

func nombresFichaCumplimiento(f *models.FichaCaracterizacion) (programa, jornada, sede string) {
	programa = models.NombreProgramaDisplay(f)
	if f != nil && f.Jornada != nil {
		jornada = f.Jornada.Nombre
	}
	if f != nil && f.Sede != nil {
		sede = f.Sede.Nombre
	}
	return programa, jornada, sede
}

func actualizarResumenCumplimientoDia(resumen *dto.AnalisisCumplimientoResumen, programado, tieneSesion, sinFormacion bool) {
	if sinFormacion {
		resumen.DiasSinFormacion++
		return
	}
	switch {
	case programado && tieneSesion:
		resumen.DiasCumplidos++
	case programado && !tieneSesion:
		resumen.DiasSinToma++
	case !programado && tieneSesion:
		resumen.SesionesFueraProgramacion++
	}
}

func entradaCumplimientoDia(d time.Time, loc *time.Location, programado, tieneSesion, sinFormacion bool, observacion string) dto.AnalisisCumplimientoDia {
	diaID := int(WeekdayToDiaFormacionID(d.Weekday()))
	return dto.AnalisisCumplimientoDia{
		Fecha:        d.In(loc).Format(time.DateOnly),
		DiaSemana:    nombresDiaSemana[diaID],
		Programado:   programado,
		TieneSesion:  tieneSesion,
		SinFormacion: sinFormacion,
		Observacion:  observacion,
	}
}

func (s *asistenciaAnalisisService) diaHubieraSidoFormacion(f *models.FichaCaracterizacion, d time.Time) bool {
	if f == nil || s.calendario.EsDiaFestivoColombia(d) {
		return false
	}
	if f.SedeID != nil && *f.SedeID > 0 && s.calendario.EsDiaSinFormacionSede(*f.SedeID, d) {
		return false
	}
	diaID := WeekdayToDiaFormacionID(d.Weekday())
	return len(s.horarioSvc.bloquesDiaFicha(f, diaID)) > 0
}

func (s *asistenciaAnalisisService) acumularDiaCumplimiento(
	f *models.FichaCaracterizacion,
	d time.Time,
	loc *time.Location,
	sesiones map[string]struct{},
	out *cumplimientoDiasResult,
) {
	key := d.In(loc).Format(time.DateOnly)
	_, tieneSesion := sesiones[key]

	if ok, motivo := s.calendario.MotivoDiaSinFormacionFicha(f.ID, d); ok {
		hubieraFormacion := s.diaHubieraSidoFormacion(f, d)
		if hubieraFormacion || tieneSesion {
			out.detalle = append(out.detalle, entradaCumplimientoDia(d, loc, false, tieneSesion, true, motivo))
			actualizarResumenCumplimientoDia(&out.resumen, false, tieneSesion, true)
		}
		return
	}

	programado := s.fichaTieneFormacionEnDia(f, d)
	if programado || tieneSesion {
		out.detalle = append(out.detalle, entradaCumplimientoDia(d, loc, programado, tieneSesion, false, ""))
		actualizarResumenCumplimientoDia(&out.resumen, programado, tieneSesion, false)
	}
	if !programado {
		return
	}
	out.programados++
	if tieneSesion {
		out.conSesion++
	}
}

func (s *asistenciaAnalisisService) calcularCumplimientoDias(
	f *models.FichaCaracterizacion,
	start, end time.Time,
	sesiones map[string]struct{},
) cumplimientoDiasResult {
	loc := utils.AppLocation()
	out := cumplimientoDiasResult{detalle: make([]dto.AnalisisCumplimientoDia, 0)}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		s.acumularDiaCumplimiento(f, d, loc, sesiones, &out)
	}
	return out
}

// aplicarDiasDeVidaEnCumplimiento deja en la tabla los días de formación de toda
// la vida de la ficha. El detalle día a día sigue siendo el del período filtrado.
func (s *asistenciaAnalisisService) aplicarDiasDeVidaEnCumplimiento(
	sec *dto.AnalisisCumplimientoSection,
	fichas []models.FichaCaracterizacion,
	sesiones map[uint]*fichaSesionesAgrupadas,
	hoy, tope time.Time,
) {
	s.precargarCalendarioDeVida(fichas, sec, hoy, tope)
	aplicarTotalesDeFormacion(sec, fichas, sesiones, hoy, tope, s.fichaTieneFormacionEnDia)
}

func (s *asistenciaAnalisisService) precargarCalendarioDeVida(
	fichas []models.FichaCaracterizacion,
	sec *dto.AnalisisCumplimientoSection,
	hoy, tope time.Time,
) {
	if s == nil || sec == nil {
		return
	}
	porID := indexarFichas(fichas)
	var desde, hasta time.Time
	hay := false
	for i := range sec.Items {
		f := porID[sec.Items[i].FichaID]
		if f == nil {
			continue
		}
		inicio, fin, ok := rangoVidaFicha(*f, hoy, tope)
		if !ok {
			continue
		}
		if !hay || inicio.Before(desde) {
			desde = inicio
		}
		if !hay || fin.After(hasta) {
			hasta = fin
		}
		hay = true
	}
	if !hay {
		return
	}
	s.precargarCalendarioFichas(fichas, desde, hasta.AddDate(0, 0, 1))
}

func aplicarTotalesDeFormacion(
	sec *dto.AnalisisCumplimientoSection,
	fichas []models.FichaCaracterizacion,
	sesiones map[uint]*fichaSesionesAgrupadas,
	hoy, tope time.Time,
	esFormacion func(*models.FichaCaracterizacion, time.Time) bool,
) {
	if sec == nil {
		return
	}
	porID := indexarFichas(fichas)
	for i := range sec.Items {
		item := &sec.Items[i]
		f := porID[item.FichaID]
		if f == nil {
			continue
		}
		inicio, fin, ok := rangoVidaFicha(*f, hoy, tope)
		if !ok {
			item.DiasProgramados = 0
			item.DiasConSesion = 0
			item.PctCumplimiento = 0
			continue
		}
		item.DiasProgramados = diasDeFormacion(inicio, fin, f, esFormacion)
		item.DiasConSesion = diasConAsistencia(sesiones[item.FichaID], inicio.Format(time.DateOnly), fin.Format(time.DateOnly))
		item.PctCumplimiento = porcentajeDias(item.DiasConSesion, item.DiasProgramados)
	}
}

func indexarFichas(fichas []models.FichaCaracterizacion) map[uint]*models.FichaCaracterizacion {
	porID := make(map[uint]*models.FichaCaracterizacion, len(fichas))
	for i := range fichas {
		porID[fichas[i].ID] = &fichas[i]
	}
	return porID
}

func rangoVidaFicha(f models.FichaCaracterizacion, hoy, tope time.Time) (time.Time, time.Time, bool) {
	inicioTxt, ok := inicioVidaFicha(f)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	loc := utils.AppLocation()
	inicio, errInicio := time.ParseInLocation(time.DateOnly, inicioTxt, loc)
	fin, errFin := time.ParseInLocation(time.DateOnly, finVidaFicha(f, hoy, tope), loc)
	if errInicio != nil || errFin != nil || fin.Before(inicio) {
		return time.Time{}, time.Time{}, false
	}
	return inicio, fin, true
}

// diasDeFormacion cuenta solo los días en los que la ficha tiene clase.
// Un sábado o un festivo no entra.
func diasDeFormacion(
	inicio, fin time.Time,
	f *models.FichaCaracterizacion,
	esFormacion func(*models.FichaCaracterizacion, time.Time) bool,
) int {
	if esFormacion == nil || f == nil || fin.Before(inicio) {
		return 0
	}
	total := 0
	for d := inicio; !d.After(fin); d = d.AddDate(0, 0, 1) {
		if esFormacion(f, d) {
			total++
		}
	}
	return total
}

func finVidaFicha(f models.FichaCaracterizacion, hoy, tope time.Time) string {
	fin := hoy.In(utils.AppLocation()).Format(time.DateOnly)
	if !tope.IsZero() {
		if candidato := tope.In(utils.AppLocation()).Format(time.DateOnly); candidato < fin {
			fin = candidato
		}
	}
	if f.FechaFin != nil && !f.FechaFin.IsZero() {
		if candidato := fechaCalendario(*f.FechaFin).Format(time.DateOnly); candidato < fin {
			fin = candidato
		}
	}
	if f.FechaInactivacion != nil && !f.FechaInactivacion.IsZero() {
		if candidato := fechaCalendario(*f.FechaInactivacion).Format(time.DateOnly); candidato < fin {
			fin = candidato
		}
	}
	return fin
}

func diasConAsistencia(entrada *fichaSesionesAgrupadas, desde, hasta string) int {
	if entrada == nil {
		return 0
	}
	total := 0
	for fecha := range entrada.fechas {
		if fecha >= desde && fecha <= hasta {
			total++
		}
	}
	return total
}

func porcentajeDias(conSesion, dias int) float64 {
	if dias <= 0 {
		return 0
	}
	return math.Round(float64(conSesion)/float64(dias)*1000) / 10
}

func (s *asistenciaAnalisisService) itemCumplimientoFicha(
	f *models.FichaCaracterizacion,
	desde, hasta time.Time,
	sesiones map[string]struct{},
	totalSesiones int,
) (*dto.AnalisisCumplimientoFicha, error) {
	start, end := rangoDiasFichaEnConsulta(f, desde, hasta)
	if end.Before(start) {
		return nil, nil
	}
	dias := s.calcularCumplimientoDias(f, start, end, sesiones)
	if dias.programados == 0 && dias.resumen.DiasSinFormacion == 0 {
		return nil, nil
	}
	prog, jornada, sede := nombresFichaCumplimiento(f)
	pct := 0.0
	if dias.programados > 0 {
		pct = math.Round(float64(dias.conSesion)/float64(dias.programados)*1000) / 10
	}
	return &dto.AnalisisCumplimientoFicha{
		FichaID:         f.ID,
		FichaNumero:     f.Ficha,
		ProgramaNombre:  prog,
		JornadaNombre:   jornada,
		SedeNombre:      sede,
		DiasProgramados: dias.programados,
		DiasConSesion:   dias.conSesion,
		TotalSesiones:   totalSesiones,
		PctCumplimiento: pct,
		ResumenDetalle:  dias.resumen,
		DetalleDias:     dias.detalle,
	}, nil
}

func mapVinieronPorFicha(rows []repositories.DashboardFichaRow) map[uint]int {
	out := make(map[uint]int, len(rows))
	for _, row := range rows {
		out[row.FichaID] = row.CantidadVinieron
	}
	return out
}

func agregarPorJornadaSemana(
	fichas []models.FichaCaracterizacion,
	d time.Time,
	fichaIDs []uint,
	filtros repositories.AnalisisSesionFiltros,
	s *asistenciaAnalisisService,
	visibles map[uint]int,
	vinieron map[uint]int,
) map[string]struct{ esperados, vinieron int } {
	agg := make(map[string]struct{ esperados, vinieron int })
	for i := range fichas {
		f := &fichas[i]
		if !fichaPasaFiltrosAnalisis(f, d, fichaIDs, filtros.Jornada, filtros.TipoFormacion, s) {
			continue
		}
		esp := visibles[f.ID]
		if esp == 0 {
			continue
		}
		jornadaNombre := ""
		if f.Jornada != nil {
			jornadaNombre = f.Jornada.Nombre
		}
		entry := agg[jornadaNombre]
		entry.esperados += esp
		entry.vinieron += vinieron[f.ID]
		agg[jornadaNombre] = entry
	}
	return agg
}

func filasDesdeAggSemana(fechaStr string, diaID int, agg map[string]struct{ esperados, vinieron int }) (filas []dto.AnalisisDiaSemanaFila, esperados, vinieron int) {
	filas = make([]dto.AnalisisDiaSemanaFila, 0, len(agg))
	for jornadaNombre, v := range agg {
		pct := 0.0
		if v.esperados > 0 {
			pct = math.Round(float64(v.vinieron)/float64(v.esperados)*1000) / 10
		}
		filas = append(filas, dto.AnalisisDiaSemanaFila{
			Fecha:         fechaStr,
			DiaSemanaID:   diaID,
			DiaSemana:     nombresDiaSemana[diaID],
			JornadaNombre: jornadaNombre,
			Esperados:     v.esperados,
			Vinieron:      v.vinieron,
			Pct:           pct,
		})
		esperados += v.esperados
		vinieron += v.vinieron
	}
	return filas, esperados, vinieron
}

func (s *asistenciaAnalisisService) precargarCalendarioFichas(fichas []models.FichaCaracterizacion, desde, hasta time.Time) {
	if len(fichas) == 0 {
		return
	}
	fin := hasta.Add(-time.Second)
	if fin.Before(desde) {
		fin = desde
	}
	_ = s.calendario.PrecargarFestivosEnRango(desde, fin)
	ids := make([]uint, 0, len(fichas))
	sedes := make([]uint, 0)
	vista := make(map[uint]struct{})
	for i := range fichas {
		ids = append(ids, fichas[i].ID)
		if fichas[i].SedeID == nil || *fichas[i].SedeID == 0 {
			continue
		}
		if _, ya := vista[*fichas[i].SedeID]; ya {
			continue
		}
		vista[*fichas[i].SedeID] = struct{}{}
		sedes = append(sedes, *fichas[i].SedeID)
	}
	_ = s.calendario.PrecargarSinFormacionSedes(sedes, desde, fin)
	_ = s.calendario.PrecargarSinFormacionFichas(ids, desde, fin)
}

type materialSemana struct {
	activas  bool
	fichas   []models.FichaCaracterizacion
	visibles map[uint]int
	vinieron map[string]map[uint]int
}

func (s *asistenciaAnalisisService) materialSemanaAnterior(
	desde, hasta time.Time,
	sedeIDs []uint,
	jornada string,
	fichaIDs []uint,
	estadoFicha, tipoFormacion string,
) (*materialSemana, error) {
	lector, ok := s.asistRepo.(vinieronRangoReader)
	if !ok {
		return nil, nil
	}
	activas := strings.EqualFold(strings.TrimSpace(estadoFicha), "activas") || strings.TrimSpace(estadoFicha) == ""
	var fichas []models.FichaCaracterizacion
	var err error
	if activas {
		origen, puede := s.fichaRepo.(fichaDesdeReader)
		if !puede {
			return nil, nil
		}
		fichas, err = origen.FindActivasDesde(desde, sedeIDUnica(sedeIDs))
	} else {
		fichas, err = s.fichaRepo.FindSolapandoRango(desde, hasta, sedeIDs, jornada, false, estadoFicha)
	}
	if err != nil {
		return nil, err
	}
	fichas = filtrarFichasPorSedes(fichas, sedeIDs)
	fichas = filtrarFichasPorIDs(fichas, fichaIDs)
	fichas = filtrarFichasPorTipoFormacion(fichas, tipoFormacion)
	s.precargarCalendarioFichas(fichas, desde, hasta)
	ids := make([]uint, len(fichas))
	for i := range fichas {
		ids[i] = fichas[i].ID
	}
	visibles, err := s.aprendizRepo.CountVisiblesAsistenciaByFichaIDs(ids)
	if err != nil {
		return nil, err
	}
	vinieron, err := lector.VinieronPorFichaEntre(desde, hasta, sedeIDs)
	if err != nil {
		return nil, err
	}
	return &materialSemana{activas: activas, fichas: fichas, visibles: visibles, vinieron: vinieron}, nil
}

func (s *asistenciaAnalisisService) diaDesdeMaterialSemana(m *materialSemana, d time.Time, jornada, tipoFormacion string) semanaDiaResult {
	diaID := int(WeekdayToDiaFormacionID(d.Weekday()))
	fechaStr := d.Format(time.DateOnly)
	delDia := make([]models.FichaCaracterizacion, 0)
	for i := range m.fichas {
		f := m.fichas[i]
		if m.activas && (!fichaTieneDia(f, uint(diaID)) || !fichaVigenteElDia(f, d)) {
			continue
		}
		delDia = append(delDia, f)
	}
	agg := agregarPorJornadaSemana(delDia, d, nil, repositories.AnalisisSesionFiltros{
		Jornada:       jornada,
		TipoFormacion: tipoFormacion,
	}, s, m.visibles, m.vinieron[fechaStr])
	filas, diaEsp, diaVin := filasDesdeAggSemana(fechaStr, diaID, agg)
	if diaEsp == 0 {
		return semanaDiaResult{filas: filas}
	}
	pctDia := math.Round(float64(diaVin)/float64(diaEsp)*1000) / 10
	return semanaDiaResult{
		filas: filas,
		ranking: &dto.AnalisisDiaRanking{
			Fecha:       fechaStr,
			DiaSemanaID: diaID,
			DiaSemana:   nombresDiaSemana[diaID],
			Vinieron:    diaVin,
			Pct:         pctDia,
		},
	}
}

func (s *asistenciaAnalisisService) procesarDiaSemanaAnterior(
	d time.Time,
	sedeIDs []uint,
	jornada string,
	fichaIDs []uint,
	estadoFicha string,
	tipoFormacion string,
) (semanaDiaResult, error) {
	diaID := int(WeekdayToDiaFormacionID(d.Weekday()))
	fechaStr := d.Format(time.DateOnly)

	var fichas []models.FichaCaracterizacion
	var err error
	if strings.EqualFold(strings.TrimSpace(estadoFicha), "activas") || strings.TrimSpace(estadoFicha) == "" {
		fichas, err = s.fichaRepo.FindActivasParaFechaConJornada(d, sedeIDUnica(sedeIDs))
	} else {
		fichas, err = s.fichaRepo.FindSolapandoRango(d, d.Add(24*time.Hour), sedeIDs, jornada, false, estadoFicha)
	}
	if err != nil {
		return semanaDiaResult{}, err
	}
	fichas = filtrarFichasPorSedes(fichas, sedeIDs)
	fichas = filtrarFichasPorIDs(fichas, fichaIDs)
	fichas = filtrarFichasPorTipoFormacion(fichas, tipoFormacion)

	fichaIDsDia := make([]uint, 0, len(fichas))
	for i := range fichas {
		if fichaPasaFiltrosAnalisis(&fichas[i], d, nil, jornada, tipoFormacion, s) {
			fichaIDsDia = append(fichaIDsDia, fichas[i].ID)
		}
	}
	if len(fichaIDsDia) == 0 {
		return semanaDiaResult{}, nil
	}

	visibles, err := s.aprendizRepo.CountVisiblesAsistenciaByFichaIDs(fichaIDsDia)
	if err != nil {
		return semanaDiaResult{}, err
	}
	_, porFichaDia, err := s.asistRepo.GetDashboardResumen(sedeIDUnica(sedeIDs), fechaStr)
	if err != nil {
		return semanaDiaResult{}, err
	}

	agg := agregarPorJornadaSemana(fichas, d, nil, repositories.AnalisisSesionFiltros{
		Jornada:       jornada,
		TipoFormacion: tipoFormacion,
	}, s, visibles, mapVinieronPorFicha(porFichaDia))
	filas, diaEsp, diaVin := filasDesdeAggSemana(fechaStr, diaID, agg)
	if diaEsp == 0 {
		return semanaDiaResult{filas: filas}, nil
	}
	pctDia := math.Round(float64(diaVin)/float64(diaEsp)*1000) / 10
	return semanaDiaResult{
		filas: filas,
		ranking: &dto.AnalisisDiaRanking{
			Fecha:       fechaStr,
			DiaSemanaID: diaID,
			DiaSemana:   nombresDiaSemana[diaID],
			Vinieron:    diaVin,
			Pct:         pctDia,
		},
	}, nil
}
