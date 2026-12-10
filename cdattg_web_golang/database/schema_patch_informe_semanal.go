/**
 * Creo las tablas del informe semanal al arrancar.
 * Producción no corre Migrate() completo. Lo usa EnsureSchemaPatches.
 *
 * @author Cristian Deysdayr Jiménez
 */
package database

import (
	"log"

	"github.com/sena/cdattg-web-golang/models"
)

// patchAutoMigrateInformeSemanal crea las listas del informe semanal al arrancar.
// Producción no corre Migrate() completo.
func patchAutoMigrateInformeSemanal() error {
	if err := DB.AutoMigrate(
		&models.InformeSemanalCorreo{},
		&models.InformeSemanalEnvio{},
	); err != nil {
		return err
	}
	log.Println("Esquema: informe semanal de asistencia verificado")
	return nil
}
