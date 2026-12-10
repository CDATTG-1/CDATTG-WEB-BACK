package database

import (
	"log"

	"github.com/sena/cdattg-web-golang/models"
)

func patchAutoMigrateLmsModels() error {
	if err := DB.AutoMigrate(
		&models.LmsCarpetaPersona{},
		&models.LmsCarpetaFicha{},
		&models.LmsActividad{},
		&models.LmsActividadArchivo{},
		&models.LmsEntrega{},
		&models.LmsEntregaArchivo{},
	); err != nil {
		return err
	}
	log.Println("Esquema: tablas LMS verificadas")
	return nil
}
