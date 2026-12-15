package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type HpTrucksParser struct{}

func NewHpTrucksParser() Parser {
	return &HpTrucksParser{}
}

func (p *HpTrucksParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Hp Trucks: %w", err)
	}
	defer f.Close()

	var repuestos []models.Repuesto

	hojas := []string{"VENKA", "CLIMATIZAR", "VARIOS"}

	for _, pag := range hojas {

		rows, err := f.GetRows(pag, excelize.Options{RawCellValue: true})
		if err != nil {
			return nil, fmt.Errorf("error al leer la hoja '%s': %w", pag, err)
		}

		empiezo := 6
		columnas := 7

		switch pag {
		case "CLIMATIZAR":
			empiezo = 2
			columnas = 3
		case "VARIOS":
			empiezo = 4
			columnas = 3
		}

		for i := empiezo; i < len(rows); i++ {
			row := rows[i]

			if len(row) < columnas {
				continue
			}

			var codigo string
			var descripcion string
			var preciostr string

			if pag == "VENKA" {
				codigo_nuevo := strings.TrimSpace(row[0])
				codigo_viejo := strings.TrimSpace(row[1])
				codigo = strings.Join([]string{codigo_nuevo, codigo_viejo}, " - ")
				descripcion = strings.Join([]string{strings.TrimSpace(row[2]), strings.TrimSpace(row[3]), strings.TrimSpace(row[4]), strings.TrimSpace(row[5])}, " - ")
				preciostr = strings.TrimSpace(row[6])
			} else {
				codigo = strings.TrimSpace(row[0])
				descripcion = strings.TrimSpace(row[1])
				preciostr = strings.TrimSpace(row[2])

			}

			precio, err := parsePrecio(preciostr)
			if err != nil {
				continue
			}

			repuestos = append(repuestos, models.Repuesto{
				Codigo:           codigo,
				Descripcion:      descripcion,
				Precio:           precio,
				ListaProveniente: "Hp Trucks",
				Fecha:            fecha,
			})

		}
	}

	return repuestos, nil
}
