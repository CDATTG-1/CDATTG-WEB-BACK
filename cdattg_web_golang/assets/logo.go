// Logo del SENA que usa el correo de asistencia.
//
// @author Cristian Deysdayr Jiménez
package assets

import _ "embed"

//go:embed logo-sena.png
var LogoSenaPNG []byte

//go:embed logo-colombia.png
var logoColombiaPNG []byte

//go:embed pie-sena.png
var pieSenaPNG []byte

// LogoSena devuelve el PNG del logo institucional.
func LogoSena() []byte {
	return LogoSenaPNG
}

// LogoColombia devuelve el escudo que va en el membrete del oficio.
func LogoColombia() []byte {
	return logoColombiaPNG
}

// PieSena devuelve la franja del pie del oficio.
func PieSena() []byte {
	return pieSenaPNG
}
