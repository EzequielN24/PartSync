package excel

import (
	"strconv"
	"strings"
)

func parsePrecio(s string) (float64, error) {
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.TrimSpace(s)

	lastDot := strings.LastIndex(s, ".")
	lastComma := strings.LastIndex(s, ",")

	if lastComma > lastDot {
		if lastDot != -1 {
			// Formato argentino con miles y decimales: 138.724,49 -> sacamos puntos y cambiamos coma por punto
			s = strings.ReplaceAll(s, ".", "")
			s = strings.ReplaceAll(s, ",", ".")
		} else {
			// Solo tiene comas (sin punto): si hay más de una coma (1,250,000) o
			// exactamente 3 dígitos después de la coma (93,348), es separador de miles (excelize US format).
			digitsAfterComma := len(s) - lastComma - 1
			if strings.Count(s, ",") > 1 || digitsAfterComma == 3 {
				s = strings.ReplaceAll(s, ",", "")
			} else {
				s = strings.ReplaceAll(s, ",", ".")
			}
		}
	} else if lastDot > lastComma {
		if lastComma != -1 {
			// Formato inglés con miles y decimales: 138,724.49 -> sacamos comas
			s = strings.ReplaceAll(s, ",", "")
		} else {
			// Solo tiene puntos (sin coma): si hay más de un punto (1.250.000) o
			// exactamente 3 dígitos después del punto (93.348), es separador de miles.
			digitsAfterDot := len(s) - lastDot - 1
			if strings.Count(s, ".") > 1 || digitsAfterDot == 3 {
				s = strings.ReplaceAll(s, ".", "")
			}
		}
	}

	return strconv.ParseFloat(s, 64)
}
