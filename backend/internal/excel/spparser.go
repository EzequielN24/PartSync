package excel

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

type SPParser struct{}

func NewSPParser() Parser {
	return &SPParser{}
}

func (p *SPParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Sp: %w", err)
	}
	defer f.Close()

	var repuestos []models.Repuesto

	re := regexp.MustCompile(`(LISTA N°\d+)`)
	hojas := f.GetSheetList()

	hojas_unidas := strings.Join(hojas, "-")

	sub := re.FindStringSubmatch(hojas_unidas)

	rows, err := f.GetRows(sub[1])
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja '%s': %w", sub[1], err)
	}

	for i := 2; i < len(rows); i++ {
		row := rows[i]

		if len(row) < 5 {
			continue
		}

		codigo := strings.TrimSpace(row[0])
		descripcion := strings.TrimSpace(row[2])
		preciostr := strings.TrimSpace(row[4])

		precio, err := parsePrecio(preciostr)
		if err != nil {
			continue
		}

		precio = precio - precio*0.26

		repuestos = append(repuestos, models.Repuesto{
			Codigo:           codigo,
			Descripcion:      descripcion,
			Precio:           precio,
			ListaProveniente: "SP",
			Fecha:            fecha,
		})

	}

	return repuestos, nil
}
