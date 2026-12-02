package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

type TodoBujeFundicionParser struct{}

func NewTodoBujeFundicionParser() Parser {
	return &TodoBujeFundicionParser{}
}

func (p *TodoBujeFundicionParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	repuestos, err := lista_todo_buje(r, fecha, "Fundicion")
	return repuestos, err
}
