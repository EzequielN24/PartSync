package excel

import (
	"fmt"
	"io"
	"strings"

	"github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type MercosilParser struct{}

func NewMercosilParser() Parser {
	return &MercosilParser{}
}

func (p *MercosilParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Mercosil: %w", err)
	}
	defer f.Close()

	var repuestos []models.Repuesto

	rows, err := f.GetRows("LPG")

	if err != nil {
		return nil, fmt.Errorf("No se pudo obtener la hoja LPG: %w", err)
	}

	for i := 54; i < len(rows); i++ {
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

		repuestos = append(repuestos, models.Repuesto{
			Codigo:           codigo,
			Descripcion:      descripcion,
			Precio:           precio,
			Fecha:            fecha,
			ListaProveniente: "Mercosil",
		})

	}

	return repuestos, err

}
