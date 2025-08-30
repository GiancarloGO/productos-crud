package models

import (
	"errors"
	"sync"
)

type Producto struct {
	ID          int     `json:"id"`
	Nombre      string  `json:"nombre"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	ImagenURL   string  `json:"imagen_url"`
	CategoriaID int     `json:"categoria_id"`
}

type ProductoModel struct {
	mu        sync.RWMutex
	productos []Producto
	nextID    int
}

var ProductoRepo *ProductoModel

func init() {
	ProductoRepo = &ProductoModel{
		productos: []Producto{
			{ID: 1, Nombre: "Smartphone", Descripcion: "Teléfono inteligente última generación", Precio: 299.99, ImagenURL: "https://via.placeholder.com/300x200?text=Smartphone", CategoriaID: 1},
			{ID: 2, Nombre: "Camiseta Premium", Descripcion: "Camiseta de algodón 100% orgánico", Precio: 19.99, ImagenURL: "https://via.placeholder.com/300x200?text=Camiseta", CategoriaID: 2},
			{ID: 3, Nombre: "Lámpara LED", Descripcion: "Lámpara de mesa con tecnología LED", Precio: 49.99, ImagenURL: "https://via.placeholder.com/300x200?text=Lampara", CategoriaID: 3},
		},
		nextID: 4,
	}
}

func (pm *ProductoModel) GetAll() []Producto {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	// Crear copia para evitar modificaciones concurrentes
	productos := make([]Producto, len(pm.productos))
	copy(productos, pm.productos)
	return productos
}

func (pm *ProductoModel) GetByID(id int) (*Producto, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	for _, p := range pm.productos {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, errors.New("producto no encontrado")
}

func (pm *ProductoModel) GetByCategoria(categoriaID int) []Producto {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	var productos []Producto
	for _, p := range pm.productos {
		if p.CategoriaID == categoriaID {
			productos = append(productos, p)
		}
	}
	return productos
}

func (pm *ProductoModel) Create(producto Producto) *Producto {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	producto.ID = pm.nextID
	pm.nextID++
	pm.productos = append(pm.productos, producto)
	return &producto
}

func (pm *ProductoModel) Update(id int, producto Producto) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	for i, p := range pm.productos {
		if p.ID == id {
			producto.ID = id
			pm.productos[i] = producto
			return nil
		}
	}
	return errors.New("producto no encontrado")
}

func (pm *ProductoModel) Delete(id int) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	for i, p := range pm.productos {
		if p.ID == id {
			pm.productos = append(pm.productos[:i], pm.productos[i+1:]...)
			return nil
		}
	}
	return errors.New("producto no encontrado")
}
