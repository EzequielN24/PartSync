package models

import (
	"gorm.io/gorm"
)

type Repuesto struct {
	gorm.Model
	Codigo           string  `json:"codigo"`
	Descripcion      string  `json:"descripcion"`
	Precio           float64 `json:"precio"`
	ListaProveniente string  `json:"listaproveniente"`
	Fecha            string  `json:"fecha_modificacion"`
}
