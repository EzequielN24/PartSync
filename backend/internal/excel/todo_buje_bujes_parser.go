package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

type TodoBujeBujesParser struct{}

func NewTodoBujeBujesParser() Parser {
	return &TodoBujeBujesParser{}
}

func (p *TodoBujeBujesParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	repuestos, err := lista_todo_buje(r, fecha, "Bujes")
	return repuestos, err
}
