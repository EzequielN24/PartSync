package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

type TodoBujeFeyParser struct{}

func NewTodoBujeFeyParser() Parser {
	return &TodoBujeFeyParser{}
}

func (p *TodoBujeFeyParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	repuestos, err := lista_todo_buje(r, fecha, "Fey")
	return repuestos, err
}
