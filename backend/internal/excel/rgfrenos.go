package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type RgFrenosParser struct{}

func NewRgFrenosParser() Parser {
	return &RgFrenosParser{}
}

func (p *RgFrenosParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Rg Frenos: %w", err)
	}
	defer f.Close()

	var repuestos []models.Repuesto

	rows, err := f.GetRows("Hoja1")
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja 'Hoja1': %w", err)
	}

	for i := 3; i < len(rows); i++ {
		row := rows[i]

		if len(row) < 3 {
			continue
		}

		codigo := strings.TrimSpace(row[0])
		descripcion := strings.TrimSpace(row[1])
		preciostr := strings.TrimSpace(row[2])

		precio, err := parsePrecio(preciostr)
		if err != nil {
			continue
		}

		precio = precio - precio*0.45

		repuestos = append(repuestos, models.Repuesto{
			Codigo:           codigo,
			Descripcion:      descripcion,
			Precio:           precio,
			ListaProveniente: "Rg Frenos",
			Fecha:            fecha,
		})

	}

	return repuestos, nil
}
