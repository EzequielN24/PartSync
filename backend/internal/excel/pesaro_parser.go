package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type PesaroParser struct{}

func NewPesaroParser() Parser {
	return &PesaroParser{}
}

func (p *PesaroParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Pesaro: %w", err)
	}
	defer f.Close()

	paginas := []string{"MB", "SCANIA", "IVECO", "VOLVO", "FORD-VW-GM", "AUTOPARTES CAMION"}
	var repuestos []models.Repuesto

	//Primero vamos a obtener todos los precios para despues obtener la descripcion
	//Esta lista tiene 2 columnas con los precios, donde la primera  la misma log que las demas

	rows, err := f.GetRows("PRECIOS")
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja 'PRECIOS': %w", err)
	}

	precios := make(map[string]float64)

	for i := 4; i < len(rows); i++ {
		row := rows[i]

		if len(row) > 2 {
			codigo := strings.TrimSpace(row[0])
			precioStr := strings.TrimSpace(row[2])
			if codigo != "" && precioStr != "" {
				if precio, err := parsePrecio(precioStr); err == nil {
					precios[codigo] = precio
				}
			}
		}

		if len(row) > 6 {
			codigo := strings.TrimSpace(row[4])
			precioStr := strings.TrimSpace(row[6])
			if codigo != "" && precioStr != "" {
				if precio, err := parsePrecio(precioStr); err == nil {
					precios[codigo] = precio
				}
			}
		}
	}

	for _, pag := range paginas {
		rows, err := f.GetRows(string(pag))
		if err != nil {
			return nil, fmt.Errorf("error al leer la hoja '%s': %w", string(pag), err)
		}

		// Empezamos en el índice 7 (fila 8 en Excel).
		for i := 11; i < len(rows); i++ {
			row := rows[i]

			// Solo necesitamos hasta la columna E (índice 4); si faltan columnas de descripción, la saltamos.
			if len(row) < 5 {
				continue
			}

			// Ajustá estos índices (0=A, 1=B, 2=C, etc.) según las columnas reales de tu Excel.
			codigo := strings.TrimSpace(row[1])
			descripcion := strings.Join([]string{strings.TrimSpace(row[2]), strings.TrimSpace(row[4])}, " - ")

			if codigo == "" && descripcion == "" {
				continue
			}

			repuestos = append(repuestos, models.Repuesto{
				Codigo:           codigo,
				Descripcion:      descripcion,
				Precio:           precios[codigo],
				ListaProveniente: "Pesaro",
				Fecha:            fecha,
			})
		}
	}

	return repuestos, nil
}
