package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type EMSFParser struct{}

func NewEMSFParser() Parser {
	return &EMSFParser{}
}

func (p *EMSFParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo EMSF: %w", err)
	}
	defer f.Close()

	rows, err := f.GetRows("Lista de Precios")
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja 'Lista de Precios': %w", err)
	}

	var repuestos []models.Repuesto

	// Empezamos en el índice 7 (fila 8 en Excel).
	for i := 7; i < len(rows); i++ {
		row := rows[i]

		// Si la fila está vacía o no tiene suficientes columnas, la saltamos.
		if len(row) < 3 {
			continue
		}

		// Ajustá estos índices (0=A, 1=B, 2=C, etc.) según las columnas reales de tu Excel.
		codigo := strings.TrimSpace(row[0])
		descripcion := strings.TrimSpace(row[1])
		precioStr := strings.TrimSpace(row[2])

		if codigo == "" && descripcion == "" {
			continue
		}

		precio, err := parsePrecio(precioStr)
		if err != nil {
			// Si una fila tiene un precio inválido (ej. un subtítulo), la saltamos.
			continue
		}

		repuestos = append(repuestos, models.Repuesto{
			Codigo:           codigo,
			Descripcion:      descripcion,
			Precio:           precio,
			ListaProveniente: "EMSF",
			Fecha:            fecha,
		})
	}

	return repuestos, nil
}
