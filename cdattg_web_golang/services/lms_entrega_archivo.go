package services

import (
	"fmt"
	"mime/multipart"
	"os"
	"path"
	"time"

	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
)

var errEntregaSinArchivo = fmt.Errorf("adjunte al menos un archivo")

func errTopeArchivosEntrega(existentes, nuevos int) error {
	if nuevos == 0 || existentes+nuevos <= lmsMaxArchivos {
		return nil
	}
	return fmt.Errorf("máximo %d archivos por entrega", lmsMaxArchivos)
}

func guardarArchivosEntrega(
	repo repositories.LmsEntregaRepository,
	userID, fichaID, actividadID, aprendizID, entregaID uint,
	files []*multipart.FileHeader,
) error {
	if len(files) == 0 {
		return errEntregaSinArchivo
	}
	if err := validarArchivosEntrega(files); err != nil {
		return err
	}
	dir := RutaEntregaLMS(fichaID, actividadID, aprendizID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	uid := userID
	rows := make([]*models.LmsEntregaArchivo, 0, len(files))
	rutas := make([]string, 0, len(files))
	for i, header := range files {
		row, err := guardarUnArchivoEntrega(entregaID, dir, i, header)
		if err != nil {
			borrarArchivosLMS(rutas)
			return err
		}
		row.UserCreateID = &uid
		rows = append(rows, row)
		rutas = append(rutas, row.RutaRelativa)
	}
	if err := repo.CreateArchivos(rows); err != nil {
		borrarArchivosLMS(rutas)
		return err
	}
	return nil
}

func validarArchivosEntrega(files []*multipart.FileHeader) error {
	if len(files) > lmsMaxArchivos {
		return fmt.Errorf("máximo %d archivos por entrega", lmsMaxArchivos)
	}
	for _, header := range files {
		if header == nil {
			return fmt.Errorf("archivo inválido")
		}
		if header.Size > lmsMaxBytesArchivo {
			return fmt.Errorf("el archivo %s supera 10 MB", header.Filename)
		}
		src, err := header.Open()
		if err != nil {
			return err
		}
		_, pdfErr := LectorPdfEntregaLMS(header.Filename, src)
		closeErr := src.Close()
		if pdfErr != nil {
			return pdfErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func guardarUnArchivoEntrega(
	entregaID uint,
	dir string,
	indice int,
	header *multipart.FileHeader,
) (*models.LmsEntregaArchivo, error) {
	src, err := header.Open()
	if err != nil {
		return nil, err
	}
	lector, errPdf := LectorPdfEntregaLMS(header.Filename, src)
	if errPdf != nil {
		_ = src.Close()
		return nil, errPdf
	}
	nombre := fmt.Sprintf("%d_%d_%s", time.Now().UnixNano(), indice, SanitizarNombreCarpeta(header.Filename))
	ruta := path.Join(dir, nombre)
	tamano, err := escribirArchivoLMS(ruta, lector)
	closeErr := src.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		_ = os.Remove(ruta)
		return nil, closeErr
	}
	row := &models.LmsEntregaArchivo{
		EntregaID:      entregaID,
		NombreOriginal: header.Filename,
		RutaRelativa:   ruta,
		Mime:           "application/pdf",
		Tamano:         tamano,
	}
	return row, nil
}
