package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type JuntasPampaParser struct{}

func NewJuntasPampaParser() Parser {
	return &JuntasPampaParser{}
}

func (p *JuntasPampaParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Juntas Pampa: %w", err)
	}
	defer f.Close()

	rows, err := f.GetRows("LISTA PRECIOS JUNTAS Y LOCKTOM")
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja 'LISTA PRECIOS JUNTAS Y LOCKTOM': %w", err)
	}

	var repuestos []models.Repuesto

	// Empezamos en el índice 7 (fila 8 en Excel).
	for i := 20; i < len(rows); i++ {
		row := rows[i]

		// Si la fila está vacía o no tiene suficientes columnas (hasta la G = índice 6), la saltamos.
		if len(row) < 7 {
			continue
		}

		// Ajustá estos índices (0=A, 1=B, 2=C, etc.) según las columnas reales de tu Excel.
		codigo := strings.TrimSpace(row[0])
		descripcion := strings.Join([]string{strings.TrimSpace(row[4]), strings.TrimSpace(row[5]), strings.TrimSpace(row[6])}, " - ")
		precioStr := strings.TrimSpace(row[1])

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
			ListaProveniente: "Juntas Pampa",
			Fecha:            fecha,
		})
	}

	return repuestos, nil
}
