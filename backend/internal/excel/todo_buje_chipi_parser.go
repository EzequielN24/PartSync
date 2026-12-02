package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

type TodoBujeChipiParser struct{}

func NewTodoBujeChipiParser() Parser {
	return &TodoBujeChipiParser{}
}

func (p *TodoBujeChipiParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	repuestos, err := lista_todo_buje(r, fecha, "Chipi")
	return repuestos, err
}
