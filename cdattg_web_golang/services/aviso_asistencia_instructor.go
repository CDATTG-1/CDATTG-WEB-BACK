/**
 * Un correo por instructor con las fichas en las que hoy debía
 * tomar asistencia y no lo hizo. No avisa de fichas inactivas
 * ni de días que no le corresponden.
 *
 * @author Cristian Deysdayr Jiménez
 */
package services

import (
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/assets"
	"github.com/sena/cdattg-web-golang/config"
	"github.com/sena/cdattg-web-golang/database"
	"github.com/sena/cdattg-web-golang/repositories"
	"github.com/sena/cdattg-web-golang/utils"
)

const asuntoAvisoAsistencia = "Fichas sin asistencia tomada"

// enlaceAsistenciaPublica abre la toma de asistencia ya desplegada.
const enlaceAsistenciaPublica = "https://cdattg.vercel.app/asistencia/fichas"

// nombreCentro es el nombre institucional que usa el sistema.
const nombreCentro = "Centro de Desarrollo Agroindustrial Turístico y Tecnológico del Guaviare"

const nombreSistema = "CDATTG Web"
const logoCorreoCID = "logo-sena.png"

type fichaEnAviso struct {
	Numero   string
	Programa string
	Sede     string
	Jornada  string
	Fechas   []string
}

type avisoInstructor struct {
	InstructorID uint
	Nombre       string
	Documento    string
	Correo       string
	Fichas       []fichaEnAviso
}

type correoInstructor struct {
	InstructorID uint
	Correo       string
}

// EnviarAvisoAsistenciaDelDia manda el resumen de hoy.
// Devuelve cuántos correos salieron.
func EnviarAvisoAsistenciaDelDia(hoy string) (int, error) {
	if config.AppConfig == nil || !config.AppConfig.Brevo.Enabled {
		return 0, fmt.Errorf("el aviso de asistencia está apagado")
	}
	if _, err := time.Parse(time.DateOnly, hoy); err != nil {
		return 0, fmt.Errorf("fecha inválida")
	}
	filas, err := NewCasosBienestarCalculator().ListSesionesSinAsistenciaTomada(nil, hoy, hoy)
	if err != nil {
		return 0, err
	}
	correos, err := correosDeInstructores(idsInstructor(filas))
	if err != nil {
		return 0, err
	}
	avisos := agruparAvisos(filas, correos, config.AppConfig.Brevo.SoloDocumento)
	enviados := 0
	for _, aviso := range avisos {
		pagina := htmlAvisoAsistencia(aviso, hoy, config.AppConfig.Brevo.EnlaceAsistencia)
		err := utils.EnviarCorreoHTML(aviso.Correo, asuntoAvisoAsistencia, pagina, utils.AdjuntoCorreo{
			Nombre:    logoCorreoCID,
			Contenido: assets.LogoSena(),
		})
		if err != nil {
			return enviados, fmt.Errorf("%s: %w", aviso.Documento, err)
		}
		enviados++
	}
	return enviados, nil
}

func idsInstructor(filas []repositories.SesionSinAsistenciaTomadaRow) []uint {
	vistos := map[uint]struct{}{}
	var ids []uint
	for _, fila := range filas {
		if fila.InstructorID == 0 {
			continue
		}
		if _, ok := vistos[fila.InstructorID]; ok {
			continue
		}
		vistos[fila.InstructorID] = struct{}{}
		ids = append(ids, fila.InstructorID)
	}
	return ids
}

func correosDeInstructores(ids []uint) (map[uint]string, error) {
	out := map[uint]string{}
	if len(ids) == 0 || database.GetDB() == nil {
		return out, nil
	}
	var rows []correoInstructor
	err := database.GetDB().Raw(`
		SELECT i.id AS instructor_id, LOWER(BTRIM(COALESCE(p.email, ''))) AS correo
		FROM instructors i
		INNER JOIN personas p ON p.id = i.persona_id
		WHERE i.id IN ?
	`, ids).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.InstructorID] = row.Correo
	}
	return out, nil
}

func agruparAvisos(
	filas []repositories.SesionSinAsistenciaTomadaRow,
	correos map[uint]string,
	soloDocumento string,
) []avisoInstructor {
	solo := strings.TrimSpace(soloDocumento)
	porInstructor := map[uint]*avisoInstructor{}
	orden := []uint{}

	for _, fila := range filas {
		if solo != "" && strings.TrimSpace(fila.NumeroDocumento) != solo {
			continue
		}
		correo := strings.TrimSpace(correos[fila.InstructorID])
		if correo == "" || fila.FichaNumero == "" {
			continue
		}
		aviso := porInstructor[fila.InstructorID]
		if aviso == nil {
			aviso = &avisoInstructor{
				InstructorID: fila.InstructorID,
				Nombre:       strings.TrimSpace(fila.InstructorNombre),
				Documento:    strings.TrimSpace(fila.NumeroDocumento),
				Correo:       correo,
			}
			porInstructor[fila.InstructorID] = aviso
			orden = append(orden, fila.InstructorID)
		}
		sumarFicha(aviso, fila)
	}

	out := make([]avisoInstructor, 0, len(orden))
	for _, id := range orden {
		aviso := porInstructor[id]
		sort.Slice(aviso.Fichas, func(i, j int) bool {
			return aviso.Fichas[i].Numero < aviso.Fichas[j].Numero
		})
		out = append(out, *aviso)
	}
	return out
}

func sumarFicha(aviso *avisoInstructor, fila repositories.SesionSinAsistenciaTomadaRow) {
	fecha := fila.Fecha.Format("02/01/2006")
	for i := range aviso.Fichas {
		if aviso.Fichas[i].Numero != fila.FichaNumero {
			continue
		}
		for _, ya := range aviso.Fichas[i].Fechas {
			if ya == fecha {
				return
			}
		}
		aviso.Fichas[i].Fechas = append(aviso.Fichas[i].Fechas, fecha)
		return
	}
	aviso.Fichas = append(aviso.Fichas, fichaEnAviso{
		Numero:   fila.FichaNumero,
		Programa: strings.TrimSpace(fila.ProgramaNombre),
		Sede:     strings.TrimSpace(fila.SedeNombre),
		Jornada:  strings.TrimSpace(fila.JornadaNombre),
		Fechas:   []string{fecha},
	})
}

func htmlAvisoAsistencia(aviso avisoInstructor, hoy, enlace string) string {
	nombre := aviso.Nombre
	if nombre == "" {
		nombre = "instructor"
	}
	fechaTexto := hoy
	if t, err := time.Parse(time.DateOnly, hoy); err == nil {
		fechaTexto = t.Format("02/01/2006")
	}
	enlace = strings.TrimSpace(enlace)
	if enlace == "" {
		enlace = enlaceAsistenciaPublica
	}
	cantidad := "1 ficha"
	if n := len(aviso.Fichas); n != 1 {
		cantidad = fmt.Sprintf("%d fichas", n)
	}

	var fichas strings.Builder
	for _, ficha := range aviso.Fichas {
		programa := ficha.Programa
		if programa == "" {
			programa = "Programa sin nombre"
		}
		fichas.WriteString(`<tr>
            <td style="padding:12px 14px;border-bottom:1px solid #e5e7eb;font-size:14px;font-weight:700;color:#075985;white-space:nowrap;">` + html.EscapeString(ficha.Numero) + `</td>
            <td style="padding:12px 14px;border-bottom:1px solid #e5e7eb;font-size:13px;line-height:1.4;color:#111827;">` + html.EscapeString(programa) + `</td>
            <td style="padding:12px 14px;border-bottom:1px solid #e5e7eb;font-size:13px;line-height:1.4;color:#4b5563;">` + html.EscapeString(unirDetalle(ficha.Sede, ficha.Jornada)) + `</td>
            <td style="padding:12px 14px;border-bottom:1px solid #e5e7eb;font-size:13px;line-height:1.4;color:#4b5563;white-space:nowrap;">` + html.EscapeString(strings.Join(ficha.Fechas, ", ")) + `</td>
          </tr>`)
	}

	return `<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>Asistencia sin registrar</title>
</head>
<body style="margin:0;padding:0;background:#f0f9ff;font-family:Segoe UI,Arial,sans-serif;">
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="background:#f0f9ff;padding:32px 16px;">
    <tr><td align="center">
      <table role="presentation" width="640" cellspacing="0" cellpadding="0" style="max-width:640px;background:#ffffff;border:1px solid #e5e7eb;border-radius:16px;overflow:hidden;">
        <tr><td style="padding:28px 28px 20px;">
          <table role="presentation" width="100%" cellspacing="0" cellpadding="0">
            <tr>
              <td width="84" valign="middle" style="width:84px;">
                <img src="cid:` + logoCorreoCID + `" alt="SENA" width="72" height="72" style="display:block;width:72px;height:72px;border:0;">
              </td>
              <td valign="middle" style="padding-left:8px;">
                <p style="margin:0;font-size:22px;line-height:1.2;font-weight:800;color:#111827;">` + nombreSistema + `</p>
                <p style="margin:6px 0 0;font-size:14px;line-height:1.4;font-weight:600;color:#075985;">` + nombreCentro + `</p>
                <p style="margin:6px 0 0;font-size:12px;line-height:1.4;color:#6b7280;">Sistema de Gestión SENA</p>
              </td>
            </tr>
          </table>
        </td></tr>
        <tr><td style="height:4px;background:#075985;font-size:0;line-height:0;">&nbsp;</td></tr>
        <tr><td style="padding:26px 28px 0;">
          <h1 style="margin:0;font-size:22px;line-height:1.3;font-weight:800;color:#111827;">Asistencia sin registrar</h1>
          <p style="margin:8px 0 0;font-size:14px;line-height:1.4;font-weight:600;color:#075985;">` + html.EscapeString(fechaTexto) + ` · ` + html.EscapeString(cantidad) + `</p>
          <p style="margin:16px 0 0;font-size:15px;line-height:1.55;color:#374151;">Hola, ` + html.EscapeString(nombre) + `.</p>
          <p style="margin:8px 0 0;font-size:15px;line-height:1.55;color:#4b5563;">Hoy estas fichas tenían formación y la asistencia no quedó registrada. Este aviso reúne solo las que te correspondían.</p>
        </td></tr>
        <tr><td align="center" style="padding:22px 28px 8px;">
          <table role="presentation" cellspacing="0" cellpadding="0">
            <tr><td align="center" style="border-radius:8px;background:#075985;">
              <a href="` + html.EscapeString(enlace) + `" style="display:inline-block;padding:12px 26px;font-size:15px;font-weight:700;color:#ffffff;text-decoration:none;">Tomar asistencia</a>
            </td></tr>
          </table>
          <p style="margin:10px 0 0;font-size:12px;color:#6b7280;">Acceso rápido a la asistencia</p>
        </td></tr>
        <tr><td style="padding:18px 28px 8px;">
          <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="border:1px solid #e5e7eb;border-radius:12px;border-collapse:separate;overflow:hidden;">
            <tr style="background:#f0f9ff;">
              <th align="left" style="padding:10px 14px;font-size:12px;font-weight:700;color:#075985;">Ficha</th>
              <th align="left" style="padding:10px 14px;font-size:12px;font-weight:700;color:#075985;">Programa</th>
              <th align="left" style="padding:10px 14px;font-size:12px;font-weight:700;color:#075985;">Sede</th>
              <th align="left" style="padding:10px 14px;font-size:12px;font-weight:700;color:#075985;">Fecha</th>
            </tr>
            ` + fichas.String() + `
          </table>
        </td></tr>
        <tr><td style="padding:4px 28px 22px;font-size:13px;line-height:1.5;color:#6b7280;">
          Las fichas que no tenían clase hoy no aparecen aquí.
        </td></tr>
        <tr><td style="padding:16px 28px;background:#f9fafb;border-top:1px solid #e5e7eb;font-size:12px;line-height:1.5;color:#6b7280;">
          ` + nombreCentro + `<br>Sistema de Gestión SENA
        </td></tr>
      </table>
    </td></tr>
  </table>
</body>
</html>`
}

func unirDetalle(partes ...string) string {
	limpios := make([]string, 0, len(partes))
	for _, parte := range partes {
		parte = strings.TrimSpace(parte)
		if parte != "" {
			limpios = append(limpios, parte)
		}
	}
	return strings.Join(limpios, " · ")
}
