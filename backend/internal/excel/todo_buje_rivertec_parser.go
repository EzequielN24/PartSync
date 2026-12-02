package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

type TodoBujeRivertecParser struct{}

func NewTodoBujeRivertecParser() Parser {
	return &TodoBujeRivertecParser{}
}

func (p *TodoBujeRivertecParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	repuestos, err := lista_todo_buje(r, fecha, "Rivertec")
	return repuestos, err
}
