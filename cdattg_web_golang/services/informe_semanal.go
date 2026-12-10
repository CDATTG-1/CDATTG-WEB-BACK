package services

import (
	"fmt"
	"html"
	"log"
	"net/mail"
	"sort"
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/assets"
	"github.com/sena/cdattg-web-golang/config"
	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

const (
	bandaTomaron = "tomaron"
	bandaMejorar = "mejorar"
	bandaCasiNo  = "casi_no"
)

// ErrCorreoInvalido sale cuando la dirección no se puede usar.
var ErrCorreoInvalido = fmt.Errorf("escribe un correo válido")

type InformeSemanalFicha struct {
	Numero  string  `json:"numero"`
	Jornada string  `json:"jornada"`
	Pct     float64 `json:"pct"`
}

type InformeSemanalGrupo struct {
	Programa string                `json:"programa"`
	Fichas   []InformeSemanalFicha `json:"fichas"`
}

type InformeSemanalCorreoDTO struct {
	ID     uint   `json:"id"`
	Correo string `json:"correo"`
}

// InformeSemanal es el cumplimiento de la semana anterior, de lunes a sábado.
type InformeSemanal struct {
	Desde        string                    `json:"desde"`
	Hasta        string                    `json:"hasta"`
	TotalActivas int                       `json:"total_activas"`
	Tomaron      []InformeSemanalGrupo     `json:"tomaron"`
	Mejorar      []InformeSemanalGrupo     `json:"mejorar"`
	CasiNo       []InformeSemanalGrupo     `json:"casi_no"`
	Correos      []InformeSemanalCorreoDTO `json:"correos"`
	CorreoListo  bool                      `json:"correo_listo"`
	UltimoEnvio  *string                   `json:"ultimo_envio"`
}

type InformeSemanalService interface {
	Consultar() (*InformeSemanal, error)
	CrearCorreo(correo string) (*InformeSemanalCorreoDTO, error)
	ActualizarCorreo(id uint, correo string) (*InformeSemanalCorreoDTO, error)
	EliminarCorreo(id uint) error
	EnviarSiToca(ahora time.Time) error
}

type informeSemanalService struct {
	analisis AsistenciaAnalisisService
	repo     repositories.InformeSemanalRepository
}

func NewInformeSemanalService() InformeSemanalService {
	return &informeSemanalService{
		analisis: NewAsistenciaAnalisisService(),
		repo:     repositories.NewInformeSemanalRepository(),
	}
}

func (s *informeSemanalService) Consultar() (*InformeSemanal, error) {
	informe, err := s.armar(time.Now())
	if err != nil {
		return nil, err
	}
	correos, err := s.repo.ListarCorreos()
	if err != nil {
		return nil, err
	}
	informe.Correos = correosDTO(correos)
	informe.CorreoListo = remitenteInformeListo()
	ultimo, err := s.repo.UltimoEnvio()
	if err != nil {
		return nil, err
	}
	if ultimo != nil {
		marca := ultimo.CreatedAt.In(utils.AppLocation()).Format("2006-01-02 15:04")
		informe.UltimoEnvio = &marca
	}
	return informe, nil
}

func (s *informeSemanalService) CrearCorreo(correo string) (*InformeSemanalCorreoDTO, error) {
	limpio, ok := normalizarCorreo(correo)
	if !ok {
		return nil, ErrCorreoInvalido
	}
	fila, err := s.repo.CrearCorreo(limpio)
	if err != nil {
		return nil, err
	}
	return &InformeSemanalCorreoDTO{ID: fila.ID, Correo: fila.Correo}, nil
}

func (s *informeSemanalService) ActualizarCorreo(id uint, correo string) (*InformeSemanalCorreoDTO, error) {
	limpio, ok := normalizarCorreo(correo)
	if !ok {
		return nil, ErrCorreoInvalido
	}
	fila, err := s.repo.ActualizarCorreo(id, limpio)
	if err != nil {
		return nil, err
	}
	return &InformeSemanalCorreoDTO{ID: fila.ID, Correo: fila.Correo}, nil
}

func (s *informeSemanalService) EliminarCorreo(id uint) error {
	return s.repo.EliminarCorreo(id)
}

// EnviarSiToca manda el informe el lunes a las 8:30, hora de Bogotá.
// Si el servicio despertó más tarde ese mismo lunes, lo manda una sola vez.
func (s *informeSemanalService) EnviarSiToca(ahora time.Time) error {
	if !tocaEnviarInforme(ahora) {
		return nil
	}
	lunes, _ := semanaAnteriorLunesSabado(ahora)
	clave := lunes.Format(time.DateOnly)
	reservado, err := s.repo.ReservarEnvio(clave)
	if err != nil || !reservado {
		return err
	}
	correos, err := s.repo.ListarCorreos()
	if err != nil {
		_ = s.repo.SoltarEnvio(clave)
		return err
	}
	if len(correos) == 0 || !remitenteInformeListo() {
		_ = s.repo.SoltarEnvio(clave)
		return nil
	}
	enviados, err := s.enviarInforme(correos, ahora)
	if err != nil || enviados == 0 {
		_ = s.repo.SoltarEnvio(clave)
		return err
	}
	return s.repo.CerrarEnvio(clave, enviados)
}

func (s *informeSemanalService) enviarInforme(correos []models.InformeSemanalCorreo, ahora time.Time) (int, error) {
	informe, err := s.armar(ahora)
	if err != nil {
		return 0, err
	}
	archivo, nombre, err := oficioCumplimientoPDF(informe, ahora)
	if err != nil {
		return 0, err
	}
	pagina := htmlInformeSemanal(informe)
	enviados := 0
	var ultimo error
	for _, correo := range correos {
		errEnvio := utils.EnviarCorreoInforme(correo.Correo, "Informe semanal de toma de asistencia", pagina, utils.AdjuntoCorreo{
			Nombre:    "logo-sena.png",
			Contenido: assets.LogoSena(),
		}, utils.AdjuntoCorreo{
			Nombre:    nombre,
			Contenido: archivo,
		})
		if errEnvio != nil {
			ultimo = errEnvio
			log.Printf("informe semanal: no salió a %s: %v", correo.Correo, errEnvio)
			continue
		}
		enviados++
	}
	if enviados == 0 {
		return 0, ultimo
	}
	log.Printf("informe semanal: %s al %s, %d fichas, pdf %s, %d correos", informe.Desde, informe.Hasta, informe.TotalActivas, nombre, enviados)
	return enviados, nil
}

func (s *informeSemanalService) armar(ahora time.Time) (*InformeSemanal, error) {
	lunes, sabado := semanaAnteriorLunesSabado(ahora)
	resp, err := s.analisis.GetAnalisis(0, []string{"SUPER ADMINISTRADOR"}, AsistenciaAnalisisParams{
		FechaDesde:  lunes.Format(time.DateOnly),
		FechaHasta:  sabado.Format(time.DateOnly),
		EstadoFicha: "activas",
	})
	if err != nil {
		return nil, err
	}
	informe := &InformeSemanal{
		Desde:        lunes.Format(time.DateOnly),
		Hasta:        sabado.Format(time.DateOnly),
		TotalActivas: len(resp.Cumplimiento.Items),
		Tomaron:      []InformeSemanalGrupo{},
		Mejorar:      []InformeSemanalGrupo{},
		CasiNo:       []InformeSemanalGrupo{},
	}
	porBanda := map[string][]fichaParaGrupo{
		bandaTomaron: {},
		bandaMejorar: {},
		bandaCasiNo:  {},
	}
	for _, item := range resp.Cumplimiento.Items {
		banda := bandaCumplimiento(item.PctCumplimiento)
		porBanda[banda] = append(porBanda[banda], fichaParaGrupo{
			numero:   item.FichaNumero,
			programa: item.ProgramaNombre,
			jornada:  item.JornadaNombre,
			pct:      item.PctCumplimiento,
		})
	}
	informe.Tomaron = agruparInforme(porBanda[bandaTomaron])
	informe.Mejorar = agruparInforme(porBanda[bandaMejorar])
	informe.CasiNo = agruparInforme(porBanda[bandaCasiNo])
	return informe, nil
}

type fichaParaGrupo struct {
	numero   string
	programa string
	jornada  string
	pct      float64
}

func bandaCumplimiento(pct float64) string {
	if pct >= 80 {
		return bandaTomaron
	}
	if pct > 60 {
		return bandaMejorar
	}
	return bandaCasiNo
}

func agruparInforme(fichas []fichaParaGrupo) []InformeSemanalGrupo {
	grupos := map[string]*InformeSemanalGrupo{}
	orden := make([]string, 0)
	for _, ficha := range fichas {
		nombre := strings.TrimSpace(ficha.programa)
		if nombre == "" {
			nombre = "Programa sin nombre"
		}
		clave := strings.ToLower(nombre)
		grupo := grupos[clave]
		if grupo == nil {
			grupo = &InformeSemanalGrupo{Programa: nombre, Fichas: []InformeSemanalFicha{}}
			grupos[clave] = grupo
			orden = append(orden, clave)
		}
		jornada := strings.TrimSpace(ficha.jornada)
		if jornada == "" {
			jornada = "Sin jornada"
		}
		grupo.Fichas = append(grupo.Fichas, InformeSemanalFicha{
			Numero:  ficha.numero,
			Jornada: jornada,
			Pct:     ficha.pct,
		})
	}
	sort.Slice(orden, func(i, j int) bool { return orden[i] < orden[j] })
	salida := make([]InformeSemanalGrupo, 0, len(orden))
	for _, clave := range orden {
		grupo := grupos[clave]
		sort.Slice(grupo.Fichas, func(i, j int) bool { return grupo.Fichas[i].Numero < grupo.Fichas[j].Numero })
		salida = append(salida, *grupo)
	}
	return salida
}

func semanaAnteriorLunesSabado(ahora time.Time) (time.Time, time.Time) {
	ahora = ahora.In(utils.AppLocation())
	dia := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())
	delta := int(dia.Weekday() - time.Monday)
	if dia.Weekday() == time.Sunday {
		delta = 6
	}
	lunesEsta := dia.AddDate(0, 0, -delta)
	lunes := lunesEsta.AddDate(0, 0, -7)
	return lunes, lunes.AddDate(0, 0, 5)
}

func tocaEnviarInforme(ahora time.Time) bool {
	ahora = ahora.In(utils.AppLocation())
	if ahora.Weekday() != time.Monday {
		return false
	}
	return ahora.Hour()*60+ahora.Minute() >= 8*60+30
}

func normalizarCorreo(correo string) (string, bool) {
	limpio := strings.ToLower(strings.TrimSpace(correo))
	direccion, err := mail.ParseAddress(limpio)
	if err != nil {
		return "", false
	}
	partes := strings.Split(direccion.Address, "@")
	if len(partes) != 2 || partes[0] == "" || !strings.Contains(partes[1], ".") {
		return "", false
	}
	return direccion.Address, true
}

func remitenteInformeListo() bool {
	if config.AppConfig == nil {
		return false
	}
	cfg := config.AppConfig.Brevo
	return strings.TrimSpace(cfg.APIKey) != "" && strings.TrimSpace(cfg.FromEmail) != ""
}

func correosDTO(filas []models.InformeSemanalCorreo) []InformeSemanalCorreoDTO {
	salida := make([]InformeSemanalCorreoDTO, 0, len(filas))
	for _, fila := range filas {
		salida = append(salida, InformeSemanalCorreoDTO{ID: fila.ID, Correo: fila.Correo})
	}
	return salida
}

func htmlInformeSemanal(informe *InformeSemanal) string {
	periodo := html.EscapeString(fechaCorta(informe.Desde) + " al " + fechaCorta(informe.Hasta))
	return `<!DOCTYPE html>
<html lang="es"><body style="margin:0;padding:24px;background:#f8fafc;font-family:Segoe UI,Arial,sans-serif;">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr><td align="center">
<table role="presentation" width="640" cellspacing="0" cellpadding="0" style="max-width:640px;background:#ffffff;border:1px solid #e5e7eb;border-radius:16px;">
<tr><td style="padding:24px;">
<img src="cid:logo-sena.png" alt="SENA" width="72" height="72" style="display:block;width:72px;height:72px;border:0;">
<p style="margin:12px 0 0;font-size:22px;font-weight:800;color:#111827;">Informe semanal de toma de asistencia</p>
<p style="margin:6px 0 0;font-size:14px;color:#075985;">Centro de Desarrollo Agroindustrial Turístico y Tecnológico del Guaviare</p>
<p style="margin:16px 0 0;font-size:15px;line-height:1.55;color:#374151;">Adjunto el oficio PDF del ` + periodo + `, el mismo que se descarga en el sistema. El archivo no queda guardado en el servidor.</p>
</td></tr></table></td></tr></table></body></html>`
}

// IniciarRelojInformeSemanal revisa cada minuto si ya son las 8:30 del lunes.
func IniciarRelojInformeSemanal() {
	servicio := NewInformeSemanalService()
	go func() {
		revisar := func() {
			if err := servicio.EnviarSiToca(time.Now()); err != nil {
				log.Printf("informe semanal: %v", err)
			}
		}
		revisar()
		reloj := time.NewTicker(time.Minute)
		defer reloj.Stop()
		for range reloj.C {
			revisar()
		}
	}()
}
