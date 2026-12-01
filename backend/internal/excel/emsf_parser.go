package excel

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/ledongthuc/pdf"
)

type EMSFParser struct{}

func NewEMSFParser() Parser {
	return &EMSFParser{}
}

// lineaEMSFRegex captura cada ítem: código, descripción (puede tener saltos de línea) y precio ($ 1.234,56).
var lineaEMSFRegex = regexp.MustCompile(`(?m)^(\d+)\s+([^$]+?)\s+\$\s*([\d.]+,\d{2})`)

func (p *EMSFParser) Parse(r io.Reader, _ string) ([]models.Repuesto, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("error al leer el PDF de EMSF: %w", err)
	}

	pdfReader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("error al abrir el PDF de EMSF: %w", err)
	}

	var repuestos []models.Repuesto
	numPages := pdfReader.NumPage()

	for pageNum := 1; pageNum <= numPages; pageNum++ {
		page := pdfReader.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}

		for _, matches := range lineaEMSFRegex.FindAllStringSubmatch(text, -1) {
			codigo := strings.TrimSpace(matches[1])
			descripcion := strings.Join(strings.Fields(matches[2]), " ")
			precioStr := strings.TrimSpace(matches[3])

			precio, err := parsePrecio(precioStr)
			if err != nil {
				continue
			}

			repuestos = append(repuestos, models.Repuesto{
				Codigo:           codigo,
				Descripcion:      descripcion,
				Precio:           precio,
				ListaProveniente: "EMSF",
			})
		}
	}

	return repuestos, nil
}
