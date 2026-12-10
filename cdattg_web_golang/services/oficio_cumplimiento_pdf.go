package services

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf/v2"
	"github.com/sena/cdattg-web-golang/assets"
	"github.com/sena/cdattg-web-golang/utils"
)

const (
	oficioAncho   = 215.9
	oficioAlto    = 330.2
	oficioMargen  = 30.0
	oficioPieTope = 42.0
	verdeR        = 57
	verdeG        = 169
	verdeB        = 0
)

// oficioCumplimientoPDF arma el mismo GD-F-008 que se descarga en la pantalla.
// El archivo queda en memoria. No se guarda en el servidor.
func oficioCumplimientoPDF(informe *InformeSemanal, ahora time.Time) ([]byte, string, error) {
	pdf := gofpdf.NewCustom(&gofpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           gofpdf.SizeType{Wd: oficioAncho, Ht: oficioAlto},
	})
	pdf.SetCompression(false)
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetMargins(oficioMargen, 8, oficioMargen)
	pdf.AddPage()
	pdf.SetFont("Arial", "", 11)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	doc := &oficioDoc{pdf: pdf, tr: tr}
	if err := doc.registrarMembrete(); err != nil {
		return nil, "", err
	}
	ancho := oficioAncho - oficioMargen*2
	y := doc.membrete()
	fecha := ahora.In(utils.AppLocation())
	doc.textoDerecha(11, "", encabezadoOficio(fecha), y)
	y += 12

	doc.texto(10, "B", "Para:", oficioMargen, y)
	doc.texto(11, "B", "COORDINACIÓN ACADÉMICA", oficioMargen+16, y)
	y += 5
	doc.texto(10, "", centroOficio, oficioMargen+16, y)
	y += 8

	asunto := doc.cortar(10, "B", "Asunto: Informe de cumplimiento de la toma de asistencia por programa.", ancho)
	y = doc.asegurar(y, float64(len(asunto))*5)
	y = doc.lineas(10, "B", asunto, oficioMargen, y, 5)
	y += 6
	doc.texto(11, "", "Cordial saludo.", oficioMargen, y)
	y += 8

	periodo := fmt.Sprintf("del %s al %s", fechaCorta(informe.Desde), fechaCorta(informe.Hasta))
	for _, parrafo := range parrafosOficio(informe.TotalActivas, periodo) {
		lineas := doc.cortar(11, "", parrafo, ancho)
		alto := float64(len(lineas))*5.2 + 4
		y = doc.asegurar(y, alto)
		y = doc.justificado(11, lineas, oficioMargen, y, ancho, 5.2)
		y += 4
	}

	secciones := []struct {
		titulo string
		grupos []InformeSemanalGrupo
	}{
		{tituloGrupoOficio("tomaron", informe.Tomaron), informe.Tomaron},
		{tituloGrupoOficio("mejorar", informe.Mejorar), informe.Mejorar},
		{tituloGrupoOficio("casi_no", informe.CasiNo), informe.CasiNo},
	}
	for _, seccion := range secciones {
		y = doc.asegurar(y, 12)
		titulo := doc.cortar(11, "B", seccion.titulo, ancho)
		y = doc.lineas(11, "B", titulo, oficioMargen, y, 5)
		y += 3
		if len(seccion.grupos) == 0 {
			y = doc.asegurar(y, 8)
			doc.texto(10, "I", "Ningún programa en este grupo.", oficioMargen, y)
			y += 8
			continue
		}
		for _, grupo := range seccion.grupos {
			y = doc.asegurar(y, 8)
			encabezado := fmt.Sprintf("%s — %d %s", grupo.Programa, len(grupo.Fichas), palabraFichas(len(grupo.Fichas)))
			lineasPrograma := doc.cortar(10, "B", encabezado, ancho)
			y = doc.lineas(10, "B", lineasPrograma, oficioMargen, y, 4.6)
			y += 1
			for _, ficha := range grupo.Fichas {
				y = doc.asegurar(y, 5)
				detalle := fmt.Sprintf("Ficha %s · %s · %s%%", ficha.Numero, ficha.Jornada, pctOficio(ficha.Pct))
				doc.texto(10, "", detalle, oficioMargen+4, y)
				y += 4.6
			}
			y += 2
		}
		y += 2
	}

	y = doc.asegurar(y, 52)
	y += 4
	doc.texto(11, "", "Atentamente,", oficioMargen, y)
	y += 18
	doc.pdf.SetDrawColor(80, 80, 80)
	doc.pdf.SetLineWidth(0.2)
	doc.pdf.Line(oficioMargen, y, oficioMargen+80, y)
	y += 6
	firma := doc.cortar(11, "B", "Coordinación Académica", ancho)
	y = doc.lineas(11, "B", firma, oficioMargen, y, 5)
	doc.texto(10, "", centroOficio, oficioMargen, y)

	paginas := doc.pdf.PageCount()
	for i := 1; i <= paginas; i++ {
		doc.pdf.SetPage(i)
		doc.pie()
	}
	if err := doc.pdf.Error(); err != nil {
		return nil, "", err
	}
	var salida bytes.Buffer
	if err := doc.pdf.Output(&salida); err != nil {
		return nil, "", err
	}
	nombre := "oficio_cumplimiento_toma_asistencia_" + fecha.Format(time.DateOnly) + ".pdf"
	return salida.Bytes(), nombre, nil
}

const centroOficio = "Centro de Desarrollo Agroindustrial Turístico y Tecnológico del Guaviare"

type oficioDoc struct {
	pdf *gofpdf.Fpdf
	tr  func(string) string
}

func (d *oficioDoc) registrarMembrete() error {
	opciones := gofpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
	d.pdf.RegisterImageOptionsReader("logo-colombia", opciones, bytes.NewReader(assets.LogoColombia()))
	d.pdf.RegisterImageOptionsReader("logo-sena", opciones, bytes.NewReader(assets.LogoSena()))
	d.pdf.RegisterImageOptionsReader("pie-sena", opciones, bytes.NewReader(assets.PieSena()))
	return d.pdf.Error()
}

func (d *oficioDoc) membrete() float64 {
	colombia := tamanoLogo(assets.LogoColombia(), 52, 16)
	sena := tamanoLogo(assets.LogoSena(), 26, 26)
	d.pdf.ImageOptions("logo-colombia", oficioMargen, 12, colombia.w, colombia.h, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	d.pdf.ImageOptions("logo-sena", oficioAncho-oficioMargen-sena.w, 8, sena.w, sena.h, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	abajo := 12 + colombia.h
	if 8+sena.h > abajo {
		abajo = 8 + sena.h
	}
	abajo += 4
	d.pdf.SetDrawColor(verdeR, verdeG, verdeB)
	d.pdf.SetLineWidth(0.45)
	d.pdf.Line(oficioMargen, abajo, oficioAncho-oficioMargen, abajo)
	return abajo + 10
}

func (d *oficioDoc) pie() {
	linea := oficioAlto - 36
	d.pdf.SetDrawColor(verdeR, verdeG, verdeB)
	d.pdf.SetLineWidth(0.35)
	d.pdf.Line(oficioMargen, linea, oficioAncho-oficioMargen, linea)
	pie := tamanoLogo(assets.PieSena(), 42, 11)
	d.pdf.ImageOptions("pie-sena", (oficioAncho-pie.w)/2, linea+2, pie.w, pie.h, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	d.pdf.SetFont("Arial", "", 7.5)
	d.pdf.SetTextColor(verdeR, verdeG, verdeB)
	d.pdf.SetXY(oficioMargen, oficioAlto-12)
	d.pdf.CellFormat(oficioAncho-oficioMargen*2, 4, d.tr(centroOficio), "", 0, "C", false, 0, "")
	d.pdf.SetXY(oficioMargen, oficioAlto-7.5)
	d.pdf.CellFormat(oficioAncho-oficioMargen*2, 4, d.tr("Dirección Carrera 19c No. 16-48, Ciudad San José. — PBX 57 601 5461500"), "", 0, "C", false, 0, "")
	d.pdf.TransformBegin()
	d.pdf.TransformRotate(90, oficioAncho-8, oficioAlto/2)
	d.pdf.Text(oficioAncho-8, oficioAlto/2, d.tr("GD-F-008 V.07"))
	d.pdf.TransformEnd()
}

func (d *oficioDoc) cortar(tam float64, estilo, texto string, ancho float64) []string {
	d.pdf.SetFont("Arial", estilo, tam)
	partes := d.pdf.SplitLines([]byte(d.tr(texto)), ancho)
	lineas := make([]string, 0, len(partes))
	for _, parte := range partes {
		lineas = append(lineas, string(parte))
	}
	return lineas
}

func (d *oficioDoc) lineas(tam float64, estilo string, lineas []string, x, y, salto float64) float64 {
	for _, linea := range lineas {
		y = d.asegurar(y, salto)
		d.textoYaTraducido(tam, estilo, linea, x, y)
		y += salto
	}
	return y
}

func (d *oficioDoc) justificado(tam float64, lineas []string, x, y, ancho, salto float64) float64 {
	d.pdf.SetFont("Arial", "", tam)
	for i, linea := range lineas {
		y = d.asegurar(y, salto)
		if i == len(lineas)-1 || !strings.Contains(linea, " ") {
			d.textoYaTraducido(tam, "", linea, x, y)
		} else {
			d.repartir(linea, x, y, ancho)
		}
		y += salto
	}
	return y
}

func (d *oficioDoc) repartir(linea string, x, y, ancho float64) {
	palabras := strings.Fields(linea)
	if len(palabras) < 2 {
		d.pdf.Text(x, y, linea)
		return
	}
	ocupado := 0.0
	for _, palabra := range palabras {
		ocupado += d.pdf.GetStringWidth(palabra)
	}
	hueco := (ancho - ocupado) / float64(len(palabras)-1)
	cursor := x
	for _, palabra := range palabras {
		d.pdf.SetTextColor(40, 40, 40)
		d.pdf.Text(cursor, y, palabra)
		cursor += d.pdf.GetStringWidth(palabra) + hueco
	}
}

func (d *oficioDoc) texto(tam float64, estilo, texto string, x, y float64) {
	d.textoYaTraducido(tam, estilo, d.tr(texto), x, y)
}

func (d *oficioDoc) textoYaTraducido(tam float64, estilo, texto string, x, y float64) {
	d.pdf.SetFont("Arial", estilo, tam)
	d.pdf.SetTextColor(40, 40, 40)
	d.pdf.Text(x, y, texto)
}

func (d *oficioDoc) textoDerecha(tam float64, estilo, texto string, y float64) {
	d.pdf.SetFont("Arial", estilo, tam)
	d.pdf.SetTextColor(40, 40, 40)
	ancho := d.pdf.GetStringWidth(d.tr(texto))
	d.pdf.Text(oficioAncho-oficioMargen-ancho, y, d.tr(texto))
}

func (d *oficioDoc) asegurar(y, alto float64) float64 {
	if y+alto <= oficioAlto-oficioPieTope {
		return y
	}
	d.pdf.AddPage()
	return d.membrete()
}

type tamano struct{ w, h float64 }

func tamanoLogo(contenido []byte, maxW, maxH float64) tamano {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(contenido))
	if err != nil || cfg.Width == 0 || cfg.Height == 0 {
		return tamano{w: maxW, h: maxH}
	}
	ratio := float64(cfg.Width) / float64(cfg.Height)
	w := maxW
	h := w / ratio
	if h > maxH {
		h = maxH
		w = h * ratio
	}
	return tamano{w: w, h: h}
}

func encabezadoOficio(fecha time.Time) string {
	meses := []string{"", "enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
	return fmt.Sprintf("San José del Guaviare, %d de %s de %d", fecha.Day(), meses[fecha.Month()], fecha.Year())
}

func fechaCorta(iso string) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return t.Format("02/01/2006")
}

func parrafosOficio(total int, periodo string) []string {
	return []string{
		fmt.Sprintf("Por medio del presente oficio me permito informar el cumplimiento de la toma de asistencia por programa, %s. El total de fichas activas consideradas es %d.", periodo, total),
		"El porcentaje corresponde a los días de formación en los que sí se registró la toma. Con 80% o más, tomaron asistencia. Entre 61% y 79%, les falta mejorar. De 0% a 60%, casi no toman asistencia. Un programa puede aparecer en más de un grupo cuando sus fichas quedan en porcentajes distintos.",
	}
}

func tituloGrupoOficio(banda string, grupos []InformeSemanalGrupo) string {
	fichas := 0
	for _, grupo := range grupos {
		fichas += len(grupo.Fichas)
	}
	switch banda {
	case "tomaron":
		return fmt.Sprintf("Programas que tomaron asistencia (80%% o más) — %d fichas", fichas)
	case "mejorar":
		return fmt.Sprintf("Programas a los que les falta mejorar (61%% a 79%%) — %d fichas", fichas)
	default:
		return fmt.Sprintf("Programas que casi no toman asistencia (0%% a 60%%) — %d fichas", fichas)
	}
}

func palabraFichas(n int) string {
	if n == 1 {
		return "ficha"
	}
	return "fichas"
}

func pctOficio(pct float64) string {
	if math.Abs(pct-math.Round(pct)) < 0.05 {
		return strconv.FormatFloat(math.Round(pct), 'f', 0, 64)
	}
	return strconv.FormatFloat(pct, 'f', 1, 64)
}
