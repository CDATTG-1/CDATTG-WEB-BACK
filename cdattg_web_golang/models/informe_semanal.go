package models

// InformeSemanalCorreo es una dirección que recibe el informe del lunes.
// La persona lo crea, lo cambia o lo quita desde Asistencia.
//
// @author Cristian Deysdayr Jiménez
type InformeSemanalCorreo struct {
	BaseModel
	Correo string `gorm:"not null;size:180;uniqueIndex" json:"correo"`
}

func (InformeSemanalCorreo) TableName() string {
	return "informe_semanal_correos"
}

// InformeSemanalEnvio recuerda que esa semana ya salió.
// No guarda el archivo del reporte.
//
// @author Cristian Deysdayr Jiménez
type InformeSemanalEnvio struct {
	BaseModel
	SemanaLunes   string `gorm:"not null;size:10;uniqueIndex" json:"semana_lunes"`
	Destinatarios int    `gorm:"not null;default:0" json:"destinatarios"`
}

func (InformeSemanalEnvio) TableName() string {
	return "informe_semanal_envios"
}
