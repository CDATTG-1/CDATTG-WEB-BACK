/**
 * Envía un correo HTML por Brevo.
 * El remitente tiene que ser uno ya verificado en esa cuenta.
 *
 * @author Cristian Deysdayr Jiménez
 */
package utils

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/config"
)

type brevoDestino struct {
	Email string `json:"email"`
}

type brevoRemitente struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type brevoAdjunto struct {
	Content string `json:"content"`
	Name    string `json:"name"`
}

type brevoMensaje struct {
	Sender      brevoRemitente `json:"sender"`
	To          []brevoDestino `json:"to"`
	Subject     string         `json:"subject"`
	HTMLContent string         `json:"htmlContent"`
	Attachment  []brevoAdjunto `json:"attachment,omitempty"`
}

// AdjuntoCorreo es un archivo que viaja con el mensaje.
// Si el HTML usa cid:nombre, el cliente lo muestra dentro del correo.
type AdjuntoCorreo struct {
	Nombre    string
	Contenido []byte
}

// EnviarCorreoHTML manda un solo correo. El destinatario va en to.
// No sale si el aviso a instructores está apagado.
func EnviarCorreoHTML(to, subject, html string, adjuntos ...AdjuntoCorreo) error {
	cfg := config.AppConfig.Brevo
	if !cfg.Enabled || strings.TrimSpace(cfg.APIKey) == "" {
		return fmt.Errorf("el correo no está configurado")
	}
	return entregarCorreo(cfg, to, subject, html, adjuntos)
}

// EnviarCorreoInforme manda el informe semanal cuando ya hay remitente y clave.
// No enciende el aviso masivo a instructores.
func EnviarCorreoInforme(to, subject, html string, adjuntos ...AdjuntoCorreo) error {
	cfg := config.AppConfig.Brevo
	if strings.TrimSpace(cfg.APIKey) == "" || strings.TrimSpace(cfg.FromEmail) == "" {
		return fmt.Errorf("el correo no está configurado")
	}
	return entregarCorreo(cfg, to, subject, html, adjuntos)
}

func entregarCorreo(cfg config.BrevoConfig, to, subject, html string, adjuntos []AdjuntoCorreo) error {
	destino := strings.TrimSpace(to)
	remitente := strings.TrimSpace(cfg.FromEmail)
	if destino == "" {
		return fmt.Errorf("el instructor no tiene correo")
	}
	if remitente == "" {
		return fmt.Errorf("falta el remitente verificado")
	}
	nombre := strings.TrimSpace(cfg.FromName)
	if nombre == "" {
		nombre = "CDATTG"
	}

	mensaje := brevoMensaje{
		Sender:      brevoRemitente{Name: nombre, Email: remitente},
		To:          []brevoDestino{{Email: destino}},
		Subject:     subject,
		HTMLContent: html,
	}
	for _, adjunto := range adjuntos {
		if len(adjunto.Contenido) == 0 || strings.TrimSpace(adjunto.Nombre) == "" {
			continue
		}
		mensaje.Attachment = append(mensaje.Attachment, brevoAdjunto{
			Content: base64.StdEncoding.EncodeToString(adjunto.Contenido),
			Name:    adjunto.Nombre,
		})
	}
	cuerpo, err := json.Marshal(mensaje)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.brevo.com/v3/smtp/email", bytes.NewReader(cuerpo))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	cliente := &http.Client{Timeout: 20 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return fmt.Errorf("no se pudo entregar el correo: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		detalle, _ := io.ReadAll(io.LimitReader(resp.Body, 400))
		return fmt.Errorf("el correo fue rechazado (%d): %s", resp.StatusCode, strings.TrimSpace(string(detalle)))
	}
	return nil
}
