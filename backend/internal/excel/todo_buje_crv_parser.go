package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

type TodoBujeCRVParser struct{}

func NewTodoBujeCRVParser() Parser {
	return &TodoBujeCRVParser{}
}

func (p *TodoBujeCRVParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	repuestos, err := lista_todo_buje(r, fecha, "CRV")
	return repuestos, err
}
