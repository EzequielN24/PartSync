package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type TodoBujeElasticosParser struct{}

func NewTodoBujeElasticosParser() Parser {
	return &TodoBujeElasticosParser{}
}

func (p *TodoBujeElasticosParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("No se pudo abrir la lista de Todo buje: %w", err)
	}
	defer f.Close()

	var repuestos []models.Repuesto

	rows, err := f.GetRows("Hoja1")
	if err != nil {
		return nil, fmt.Errorf("No se pudo obtener la hoja Sheet1: %w", err)
	}

	for i := 24; i < len(rows); i++ {
		row := rows[i]

		if len(row) < 3 {
			continue
		}

		codigo := strings.TrimSpace(row[0])
		descripcion := strings.TrimSpace(row[1])
		preciostr := strings.TrimSpace(row[2])

		if codigo == "" && descripcion == "" {
			continue
		}

		precio, err := parsePrecio(preciostr)
		if err != nil {
			continue
		}

		repuestos = append(repuestos, models.Repuesto{
			Codigo:           codigo,
			Descripcion:      descripcion,
			Precio:           precio,
			Fecha:            fecha,
			ListaProveniente: "Todo Buje - Elasticos",
		})

	}

	return repuestos, err
}
