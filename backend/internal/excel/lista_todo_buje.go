package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

func lista_todo_buje(r io.Reader, fecha string, lista string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("No se pudo abrir la lista de Todo buje: %w", err)
	}
	defer f.Close()

	var repuestos []models.Repuesto

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		return nil, fmt.Errorf("No se pudo obtener la hoja Sheet1: %w", err)
	}

	for i := 7; i < len(rows); i++ {
		row := rows[i]

		if len(row) < 4 {
			continue
		}

		var codigo, descripcion, preciostr string
		if lista == "CRV" || lista == "Pulmones" {
			codigo = strings.TrimSpace(row[1])
			descripcion = strings.Join([]string{strings.TrimSpace(row[2]), strings.TrimSpace(row[3])}, "-")
			preciostr = strings.TrimSpace(row[4])

		} else {
			codigo = strings.TrimSpace(row[0])
			descripcion = strings.Join([]string{strings.TrimSpace(row[1]), strings.TrimSpace(row[2])}, "-")
			preciostr = strings.TrimSpace(row[3])

		}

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
			ListaProveniente: "Todo Buje - " + lista,
		})

	}

	return repuestos, err
}
