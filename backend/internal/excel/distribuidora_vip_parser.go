package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type DistribuidoraVipParser struct{}

func NewDistribuidoraVipParser() Parser {
	return &DistribuidoraVipParser{}
}

func (p *DistribuidoraVipParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Distribuidora Vip: %w", err)
	}
	defer f.Close()

	paginas := []string{"Acc Vip", "Bepo", "Fabbof", "American Glass", "Fra", "Fitam"}
	var repuestos []models.Repuesto

	for _, pag := range paginas {
		rows, err := f.GetRows(string(pag))
		if err != nil {
			return nil, fmt.Errorf("error al leer la hoja '%s': %w", string(pag), err)
		}

		// Empezamos en el índice 7 (fila 8 en Excel).
		for i := 11; i < len(rows); i++ {
			row := rows[i]

			// Si la fila está vacía o no tiene suficientes columnas (hasta la G = índice 6), la saltamos.
			if len(row) < 4 {
				continue
			}

			// Ajustá estos índices (0=A, 1=B, 2=C, etc.) según las columnas reales de tu Excel.
			codigo := strings.TrimSpace(row[0])
			descripcion := strings.Join([]string{strings.TrimSpace(row[1]), strings.TrimSpace(row[2])}, " - ")
			precioStr := strings.TrimSpace(row[3])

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
				ListaProveniente: "Distribuidora Vip",
				Fecha:            fecha,
			})
		}
	}

	return repuestos, nil
}
