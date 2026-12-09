/**
 * Envía el aviso del día a los instructores.
 * No hace nada mientras BREVO_ENABLED no esté en true.
 *
 * @author Cristian Deysdayr Jiménez
 */
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/sena/cdattg-web-golang/config"
	"github.com/sena/cdattg-web-golang/database"
	"github.com/sena/cdattg-web-golang/services"
)

func main() {
	config.LoadConfig()
	if !config.AppConfig.Brevo.Enabled {
		fmt.Println("El aviso de asistencia está apagado. Se enciende con BREVO_ENABLED=true cuando la cuenta de coordinación esté lista.")
		return
	}
	if err := database.Initialize(); err != nil {
		fmt.Println("No se pudo abrir la base local:", err.Error())
		os.Exit(1)
	}
	zona, err := time.LoadLocation("America/Bogota")
	if err != nil {
		zona = time.FixedZone("COT", -5*60*60)
	}
	hoy := time.Now().In(zona).Format(time.DateOnly)
	enviados, err := services.EnviarAvisoAsistenciaDelDia(hoy)
	if err != nil {
		fmt.Printf("Se enviaron %d. Error: %s\n", enviados, err.Error())
		os.Exit(1)
	}
	fmt.Printf("Avisos enviados: %d. Día: %s\n", enviados, hoy)
}
