package excel

import (
	"io"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
)

// Parser define el contrato que debe cumplir cualquier lector de Excel de un proveedor.
type Parser interface {
	Parse(r io.Reader, fecha string) ([]models.Repuesto, error)
}
