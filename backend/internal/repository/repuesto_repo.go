package repository

import (
	"context"
	"strings"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"gorm.io/gorm"
)

// RepuestoRepository define qué operaciones de base de datos existen para los repuestos.
type RepuestoRepository interface {
	GetAll(ctx context.Context) ([]models.Repuesto, error)
	GetByID(ctx context.Context, id uint) (*models.Repuesto, error)
	Search(ctx context.Context, query string, proveedor string, page int, limit int) ([]models.Repuesto, int64, error)
	Create(ctx context.Context, repuesto *models.Repuesto) error
	ReplaceByLista(ctx context.Context, lista string, repuestos []models.Repuesto) error
	Delete(ctx context.Context, id uint) error
}

type repuestoRepo struct {
	db *gorm.DB
}

// NewRepuestoRepository crea una nueva instancia del repositorio usando GORM.
func NewRepuestoRepository(db *gorm.DB) RepuestoRepository {
	return &repuestoRepo{db: db}
}

func (r *repuestoRepo) GetAll(ctx context.Context) ([]models.Repuesto, error) {
	var repuestos []models.Repuesto
	err := r.db.WithContext(ctx).Find(&repuestos).Error
	return repuestos, err
}

func (r *repuestoRepo) GetByID(ctx context.Context, id uint) (*models.Repuesto, error) {
	var repuesto models.Repuesto
	err := r.db.WithContext(ctx).First(&repuesto, id).Error
	if err != nil {
		return nil, err
	}
	return &repuesto, nil
}

func (r *repuestoRepo) Search(ctx context.Context, query string, proveedor string, page int, limit int) ([]models.Repuesto, int64, error) {
	var repuestos []models.Repuesto
	var total int64

	// Limpiamos espacios y pasamos a minúsculas para buscar sin importar mayúsculas.
	q := "%" + strings.ToLower(strings.TrimSpace(query)) + "%"

	baseQuery := r.db.WithContext(ctx).
		Model(&models.Repuesto{}).
		Where("(LOWER(codigo) LIKE ? OR LOWER(descripcion) LIKE ?)", q, q)

	prov := strings.ToLower(strings.TrimSpace(proveedor))
	if prov != "" && prov != "todos" {
		if prov == "todo buje" {
			baseQuery = baseQuery.Where("LOWER(lista_proveniente) LIKE ?", "todo buje%")
		} else {
			baseQuery = baseQuery.Where("LOWER(lista_proveniente) = ?", prov)
		}
	}

	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := baseQuery.Limit(limit).Offset(offset).Find(&repuestos).Error; err != nil {
		return nil, 0, err
	}

	return repuestos, total, nil
}

func (r *repuestoRepo) Create(ctx context.Context, repuesto *models.Repuesto) error {
	return r.db.WithContext(ctx).Create(repuesto).Error
}

// ReplaceByLista borra los repuestos viejos de una lista e inserta los nuevos en una transacción.
func (r *repuestoRepo) ReplaceByLista(ctx context.Context, lista string, repuestos []models.Repuesto) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Borramos los repuestos anteriores de esa lista.
		err := tx.Unscoped().Where("lista_proveniente = ?", lista).Delete(&models.Repuesto{}).Error
		if err != nil {
			return err
		}

		// Si el Excel venía vacío, terminamos acá.
		if len(repuestos) == 0 {
			return nil
		}

		// 2. Insertamos los nuevos de a 500 para que SQLite sea rápido.
		return tx.CreateInBatches(repuestos, 500).Error
	})
}

func (r *repuestoRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Repuesto{}, id).Error
}
