package service

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/EzequielN24/PartSync/backend/internal/excel"
	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"github.com/EzequielN24/PartSync/backend/internal/repository"
)

type RepuestoService interface {
	Buscar(ctx context.Context, query string) ([]models.Repuesto, error)
	ObtenerTodos(ctx context.Context) ([]models.Repuesto, error)
	ObtenerPorID(ctx context.Context, id uint) (*models.Repuesto, error)
	ImportarLista(ctx context.Context, proveedor string, fecha string, file io.Reader) (int, error)
}

type repuestoService struct {
	repo    repository.RepuestoRepository
	parsers map[string]excel.Parser
}

func NewRepuestoService(repo repository.RepuestoRepository, parsers map[string]excel.Parser) RepuestoService {
	return &repuestoService{
		repo:    repo,
		parsers: parsers,
	}
}

func (s *repuestoService) Buscar(ctx context.Context, query string) ([]models.Repuesto, error) {
	if strings.TrimSpace(query) == "" {
		return []models.Repuesto{}, nil
	}
	return s.repo.Search(ctx, query)
}

func (s *repuestoService) ObtenerTodos(ctx context.Context) ([]models.Repuesto, error) {
	return s.repo.GetAll(ctx)
}

func (s *repuestoService) ObtenerPorID(ctx context.Context, id uint) (*models.Repuesto, error) {
	return s.repo.GetByID(ctx, id)
}

// ImportarLista elige el parser según el proveedor, lee el Excel y reemplaza la lista en la BD.
func (s *repuestoService) ImportarLista(ctx context.Context, proveedor string, fecha string, file io.Reader) (int, error) {
	key := strings.ToUpper(strings.TrimSpace(proveedor))
	parser, ok := s.parsers[key]
	if !ok {
		return 0, fmt.Errorf("proveedor no soportado: %s", proveedor)
	}

	repuestos, err := parser.Parse(file, fecha)
	if err != nil {
		return 0, fmt.Errorf("error al procesar el Excel de %s: %w", key, err)
	}

	if err := s.repo.ReplaceByLista(ctx, key, repuestos); err != nil {
		return 0, fmt.Errorf("error al guardar los repuestos de %s: %w", key, err)
	}

	return len(repuestos), nil
}
