package excel

import (
	"fmt"
	"io"
	"strings"

	"github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type KorperParser struct{}

func NewKorperParser() Parser {
	return &KorperParser{}
}

func (p *KorperParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Korper: %w", err)
	}

	var repuestos []models.Repuesto

	hoja := f.GetSheetName(0)

	rows, err := f.GetRows(hoja)
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja '%s': %w", hoja, err)
	}

	for i := 0; i < len(rows); i++ {
		row := rows[i]

		if len(row) < 7 {
			continue
		}

		codigo := strings.TrimSpace(row[1])
		descripcion := strings.TrimSpace(row[3])
		preciostr := strings.TrimSpace(row[5])

		precio, err := parsePrecio(preciostr)
		if err != nil {
			continue
		}

		repuestos = append(repuestos, models.Repuesto{
			Codigo:           codigo,
			Descripcion:      descripcion,
			Precio:           precio,
			Fecha:            fecha,
			ListaProveniente: "Korper",
		})

	}

	return repuestos, err

}
