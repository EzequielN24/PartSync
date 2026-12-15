package excel

import (
	"fmt"
	"io"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

const (
	bmrSheetName = "Lista de Precios"
	bmrMaxRows   = 1000
)

var seccionesPermitidasBMR = map[string]bool{
	"AUDI-SEAT-DODGE-VOLKSWAGEN":         true,
	"BEDFORD - GM - CHEVROLET":           true,
	"CUMMINS":                            true,
	"DEUTZ":                              true,
	"FIAT (AGRO)":                        true,
	"CAMIONES FIAT":                      true,
	"FORD":                               true,
	"CAMIONES RENAULT":                   true,
	"JOHN DEERE":                         true,
	"MERCEDES BENZ":                      true,
	"MWM":                                true,
	"NEW HOLLAND":                        true,
	"LINEA VEHICULAR Y AGRICOLA PERKINS": true,
	"CAMIONES SCANIA":                    true,
	"VOLVO":                              true,
	"ZANELLO":                            true,
}

type BMRParser struct{}

// NewBMRParser crea un parser para la lista de precios de BMR.
func NewBMRParser() Parser {
	return &BMRParser{}
}

func (p *BMRParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo BMR: %w", err)
	}
	defer f.Close()

	rows, err := f.GetRows(bmrSheetName, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("error al leer la hoja '%s': %w", bmrSheetName, err)
	}

	limit := len(rows)
	if limit > bmrMaxRows {
		limit = bmrMaxRows
	}

	var repuestos []models.Repuesto
	enSeccion := false

	for i := 0; i < limit; i++ {
		row := rows[i]

		if titulo, ok := detectarDivisorBMR(row); ok {
			enSeccion = seccionesPermitidasBMR[titulo]
			continue
		}

		if !enSeccion || len(row) < 4 {
			continue
		}

		codigo := strings.TrimSpace(row[0])
		descripcion := "BOMBA AGUA " + strings.TrimSpace(strings.ReplaceAll(row[2], "_x000D_", ""))
		preciostr := strings.TrimSpace(row[3])
		if codigo == "" || descripcion == "" {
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
			ListaProveniente: "BMR",
			Fecha:            fecha,
		})
	}

	return repuestos, nil
}

func detectarDivisorBMR(row []string) (string, bool) {
	if len(row) < 3 {
		return "", false
	}
	if strings.TrimSpace(row[0]) != "" || strings.TrimSpace(row[1]) != "" {
		return "", false
	}
	titulo := strings.TrimSpace(row[2])
	if titulo == "" {
		return "", false
	}
	if len(row) >= 4 && strings.TrimSpace(row[3]) != "" {
		return "", false
	}
	return titulo, true
}
