// Logo del SENA que usa el correo de asistencia.
//
// @author Cristian Deysdayr Jiménez
package assets

import _ "embed"

//go:embed logo-sena.png
var LogoSenaPNG []byte

// LogoSena devuelve el PNG del logo institucional.
func LogoSena() []byte {
	return LogoSenaPNG
}
