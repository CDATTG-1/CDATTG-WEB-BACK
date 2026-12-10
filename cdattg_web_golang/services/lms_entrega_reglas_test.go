package services

import (
	"bytes"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"
)

func TestErrTopeArchivosEntrega(t *testing.T) {
	for _, tt := range []struct {
		name       string
		existentes int
		nuevos     int
		wantErr    bool
	}{
		{name: "permite ocho archivos", existentes: 0, nuevos: 8},
		{name: "permite anexar hasta ocho", existentes: 7, nuevos: 1},
		{name: "no requiere archivo nuevo para reenviar borrador", existentes: 2, nuevos: 0},
		{name: "rechaza noveno archivo", existentes: 8, nuevos: 1, wantErr: true},
		{name: "rechaza lote que supera el limite", existentes: 3, nuevos: 6, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := errTopeArchivosEntrega(tt.existentes, tt.nuevos)
			if (err != nil) != tt.wantErr {
				t.Fatalf("errTopeArchivosEntrega() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLectorPdfEntregaLMS(t *testing.T) {
	for _, tt := range []struct {
		name     string
		filename string
		content  string
		wantErr  error
	}{
		{name: "pdf valido", filename: "evidencia.PDF", content: "%PDF-1.7\ncontenido"},
		{name: "extension no permitida", filename: "evidencia.docx", content: "%PDF-1.7", wantErr: errSoloPdf},
		{name: "contenido no es pdf", filename: "evidencia.pdf", content: "PK\x03\x04", wantErr: errPdfInvalido},
		{name: "cabecera truncada", filename: "evidencia.pdf", content: "%PD", wantErr: errPdfInvalido},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reader, err := LectorPdfEntregaLMS(tt.filename, strings.NewReader(tt.content))
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Fatalf("LectorPdfEntregaLMS() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("LectorPdfEntregaLMS() error = %v", err)
			}
			var got bytes.Buffer
			if _, err := got.ReadFrom(reader); err != nil {
				t.Fatalf("leyendo PDF validado: %v", err)
			}
			if got.String() != tt.content {
				t.Fatalf("contenido devuelto = %q, want %q", got.String(), tt.content)
			}
		})
	}
}

func TestValidarArchivosEntregaAplicaLimiteAntesDeAbrir(t *testing.T) {
	archivoGrande := &multipart.FileHeader{Filename: "grande.pdf", Size: lmsMaxBytesArchivo + 1}
	if err := validarArchivosEntrega([]*multipart.FileHeader{archivoGrande}); err == nil {
		t.Fatal("se esperaba rechazo de archivo mayor a 10 MB")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="archivos"; filename="nueve.pdf"`)
	header.Set("Content-Type", "application/pdf")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("%PDF-1.7")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	form, err := multipart.NewReader(&body, writer.Boundary()).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	defer form.RemoveAll()
	files := make([]*multipart.FileHeader, lmsMaxArchivos+1)
	for i := range files {
		files[i] = form.File["archivos"][0]
	}
	if err := validarArchivosEntrega(files); err == nil {
		t.Fatal("se esperaba rechazo de más de ocho archivos")
	}
}
