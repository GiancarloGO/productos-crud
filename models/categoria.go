package models

import (
	"errors"
	"sync"
)

type Categoria struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
}

type CategoriaModel struct {
	mu         sync.RWMutex
	categorias []Categoria
	nextID     int
}

var CategoriaRepo *CategoriaModel

func init() {
	CategoriaRepo = &CategoriaModel{
		categorias: []Categoria{
			{ID: 1, Nombre: "Electrónicos"},
			{ID: 2, Nombre: "Ropa"},
			{ID: 3, Nombre: "Hogar"},
			{ID: 4, Nombre: "Deportes"},
			{ID: 5, Nombre: "Libros"},
		},
		nextID: 6,
	}
}

func (cm *CategoriaModel) GetAll() []Categoria {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	categorias := make([]Categoria, len(cm.categorias))
	copy(categorias, cm.categorias)
	return categorias
}

func (cm *CategoriaModel) GetByID(id int) (*Categoria, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for _, c := range cm.categorias {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, errors.New("categoría no encontrada")
}

func (cm *CategoriaModel) Create(categoria Categoria) *Categoria {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	categoria.ID = cm.nextID
	cm.nextID++
	cm.categorias = append(cm.categorias, categoria)
	return &categoria
}

func (cm *CategoriaModel) Update(id int, categoria Categoria) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for i, c := range cm.categorias {
		if c.ID == id {
			categoria.ID = id
			cm.categorias[i] = categoria
			return nil
		}
	}
	return errors.New("categoría no encontrada")
}

func (cm *CategoriaModel) Delete(id int) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for i, c := range cm.categorias {
		if c.ID == id {
			cm.categorias = append(cm.categorias[:i], cm.categorias[i+1:]...)
			return nil
		}
	}
	return errors.New("categoría no encontrada")
}
