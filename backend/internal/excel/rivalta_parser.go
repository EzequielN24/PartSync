package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type RivaltaParser struct{}

func NewRivaltaParser() Parser {
	return &RivaltaParser{}
}

func (p *RivaltaParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Rivalta: %w", err)
	}
	defer f.Close()

	paginas := []string{"Mercedes Benz", "Scania", "Iveco", "FORD- VW"}
	var repuestos []models.Repuesto

	//Primero vamos a obtener todos los precios para despues obtener la descripcion
	//Esta lista tiene 5 columnas con los precios, donde la ultima no tiene la misma log que las demas

	rows, err := f.GetRows("PRECIOS $")
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja 'PRECIOS $': %w", err)
	}

	precios := make(map[string]float64)
	// Índices de inicio de cada uno de los 5 bloques (código en col, precio en col+2).
	bloques := []int{0, 4, 8, 12, 16}

	for i := 5; i < len(rows); i++ {
		row := rows[i]

		for _, col := range bloques {
			// excelize recorta las celdas vacías al final de cada fila,
			// así que verificamos que existan tanto el código (col) como el precio (col+2).
			if len(row) <= col+2 {
				break
			}

			codigo := strings.TrimSpace(row[col])
			precioStr := strings.TrimSpace(row[col+2])
			if codigo == "" || precioStr == "" {
				continue
			}

			precio, err := parsePrecio(precioStr)
			if err != nil {
				// Si esta celda tiene un precio inválido (ej. un subtítulo), saltamos solo este bloque.
				continue
			}
			precios[codigo] = precio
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

			// Si la fila está vacía o no tiene suficientes columnas (hasta la G = índice 6), la saltamos.
			if len(row) < 7 {
				continue
			}

			// Ajustá estos índices (0=A, 1=B, 2=C, etc.) según las columnas reales de tu Excel.
			codigo := strings.TrimSpace(row[1])
			descripcion := strings.Join([]string{strings.TrimSpace(row[2]), strings.TrimSpace(row[5])}, " - ")

			if codigo == "" && descripcion == "" {
				continue
			}

			repuestos = append(repuestos, models.Repuesto{
				Codigo:           codigo,
				Descripcion:      descripcion,
				Precio:           precios[codigo],
				ListaProveniente: "Rivalta",
				Fecha:            fecha,
			})
		}
	}

	return repuestos, nil
}
