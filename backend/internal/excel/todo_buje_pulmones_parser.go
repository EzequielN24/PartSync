package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

type TodoBujePulmonesParser struct{}

func NewTodoBujePulmonesParser() Parser {
	return &TodoBujePulmonesParser{}
}

func (p *TodoBujePulmonesParser) Parse(r io.Reader, fecha string) ([]models.Repuesto, error) {
	repuestos, err := lista_todo_buje(r, fecha, "Pulmones")
	return repuestos, err
}
