package services

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/sena/cdattg-web-golang/models"
	"github.com/sena/cdattg-web-golang/repositories"
)

const (
	lmsMaxArchivos     = 8
	lmsMaxBytesArchivo = 10 << 20
)

var lmsExtensionesOK = map[string]bool{
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".ppt": true, ".pptx": true, ".odt": true, ".txt": true, ".zip": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
}

// LmsExtensionPermitida indica si el adjunto es un documento o imagen seguro.
func LmsExtensionPermitida(nombre string) bool {
	ext := strings.ToLower(filepath.Ext(nombre))
	return lmsExtensionesOK[ext]
}

// errTopeArchivosLMS valida existentes + nuevos contra el máximo de la publicación.
func errTopeArchivosLMS(existentes, nuevos int) error {
	if nuevos == 0 {
		return nil
	}
	if existentes+nuevos > lmsMaxArchivos {
		return fmt.Errorf("máximo %d archivos por publicación", lmsMaxArchivos)
	}
	return nil
}

func guardarArchivosActividad(
	repo repositories.LmsActividadRepository,
	userID, fichaID, actividadID uint,
	files []*multipart.FileHeader,
) error {
	if len(files) == 0 {
		return nil
	}
	if err := validarArchivosActividad(files); err != nil {
		return err
	}
	dir := RutaPublicacionLMS(fichaID, actividadID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	uid := userID
	rows := make([]*models.LmsActividadArchivo, 0, len(files))
	rutas := make([]string, 0, len(files))
	for i, header := range files {
		row, err := guardarUnArchivo(actividadID, dir, i, header)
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

func validarArchivosActividad(files []*multipart.FileHeader) error {
	if len(files) > lmsMaxArchivos {
		return fmt.Errorf("máximo %d archivos por publicación", lmsMaxArchivos)
	}
	for _, header := range files {
		if header == nil {
			return fmt.Errorf("archivo inválido")
		}
		if header.Size > lmsMaxBytesArchivo {
			return fmt.Errorf("el archivo %s supera 10 MB", header.Filename)
		}
		if !LmsExtensionPermitida(header.Filename) {
			return fmt.Errorf("tipo de archivo no permitido: %s", header.Filename)
		}
	}
	return nil
}

func guardarUnArchivo(
	actividadID uint,
	dir string,
	indice int,
	header *multipart.FileHeader,
) (*models.LmsActividadArchivo, error) {
	src, err := header.Open()
	if err != nil {
		return nil, err
	}
	nombre := fmt.Sprintf("%d_%d_%s", time.Now().UnixNano(), indice, SanitizarNombreCarpeta(header.Filename))
	ruta := path.Join(dir, nombre)
	tamano, err := escribirArchivoLMS(ruta, src)
	closeErr := src.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		_ = os.Remove(ruta)
		return nil, closeErr
	}
	row := &models.LmsActividadArchivo{
		ActividadID:    actividadID,
		NombreOriginal: header.Filename,
		RutaRelativa:   ruta,
		Mime:           header.Header.Get("Content-Type"),
		Tamano:         tamano,
	}
	return row, nil
}

func escribirArchivoLMS(ruta string, src io.Reader) (int64, error) {
	dst, err := os.OpenFile(ruta, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return 0, err
	}
	tamano, copyErr := io.Copy(dst, io.LimitReader(src, lmsMaxBytesArchivo+1))
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(ruta)
		return 0, copyErr
	}
	if tamano > lmsMaxBytesArchivo {
		_ = os.Remove(ruta)
		return 0, fmt.Errorf("el archivo supera 10 MB")
	}
	if closeErr != nil {
		_ = os.Remove(ruta)
		return 0, closeErr
	}
	return tamano, nil
}

func borrarArchivosLMS(rutas []string) {
	for _, ruta := range rutas {
		_ = os.Remove(ruta)
	}
}
