package controllers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"productos-crud/models"
	"strconv"
	"strings"
)

type ProductoController struct {
	templates *template.Template
}

func (pc *ProductoController) init() {
	if pc.templates == nil {
		pc.templates = template.Must(template.ParseGlob("views/*.html"))
	}
}

func (pc *ProductoController) Index(w http.ResponseWriter, r *http.Request) {
	pc.init()

	categoriaID := r.URL.Query().Get("categoria")
	var productos []models.Producto

	if categoriaID != "" {
		catID, err := strconv.Atoi(categoriaID)
		if err == nil {
			productos = models.ProductoRepo.GetByCategoria(catID)
		} else {
			productos = models.ProductoRepo.GetAll()
		}
	} else {
		productos = models.ProductoRepo.GetAll()
	}

	data := struct {
		Productos  []models.Producto
		Categorias []models.Categoria
	}{
		Productos:  productos,
		Categorias: models.CategoriaRepo.GetAll(),
	}

	err := pc.templates.ExecuteTemplate(w, "productos.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (pc *ProductoController) Show(w http.ResponseWriter, r *http.Request, id int) {
	pc.init()

	producto, err := models.ProductoRepo.GetByID(id)
	if err != nil {
		http.Error(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	categoria, _ := models.CategoriaRepo.GetByID(producto.CategoriaID)
	categoriaNombre := ""
	if categoria != nil {
		categoriaNombre = categoria.Nombre
	}

	data := struct {
		Producto  *models.Producto
		Categoria string
	}{
		Producto:  producto,
		Categoria: categoriaNombre,
	}

	err = pc.templates.ExecuteTemplate(w, "detalle_producto.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (pc *ProductoController) New(w http.ResponseWriter, r *http.Request) {
	pc.init()

	data := struct {
		Categorias []models.Categoria
		Producto   *models.Producto
		Editar     bool
	}{
		Categorias: models.CategoriaRepo.GetAll(),
		Producto:   nil,
		Editar:     false,
	}

	err := pc.templates.ExecuteTemplate(w, "form_producto.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (pc *ProductoController) Create(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error al parsear formulario", http.StatusBadRequest)
		return
	}

	precio, err := strconv.ParseFloat(r.FormValue("precio"), 64)
	if err != nil {
		http.Error(w, "Precio inválido", http.StatusBadRequest)
		return
	}

	categoriaID, err := strconv.Atoi(r.FormValue("categoria_id"))
	if err != nil {
		http.Error(w, "Categoría inválida", http.StatusBadRequest)
		return
	}

	producto := models.Producto{
		Nombre:      r.FormValue("nombre"),
		Descripcion: r.FormValue("descripcion"),
		Precio:      precio,
		ImagenURL:   r.FormValue("imagen_url"),
		CategoriaID: categoriaID,
	}

	models.ProductoRepo.Create(producto)
	http.Redirect(w, r, "/productos", http.StatusSeeOther)
}

func (pc *ProductoController) Edit(w http.ResponseWriter, r *http.Request, id int) {
	pc.init()

	producto, err := models.ProductoRepo.GetByID(id)
	if err != nil {
		http.Error(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	data := struct {
		Categorias []models.Categoria
		Producto   *models.Producto
		Editar     bool
	}{
		Categorias: models.CategoriaRepo.GetAll(),
		Producto:   producto,
		Editar:     true,
	}

	err = pc.templates.ExecuteTemplate(w, "form_producto.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (pc *ProductoController) Update(w http.ResponseWriter, r *http.Request, id int) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error al parsear formulario", http.StatusBadRequest)
		return
	}

	precio, err := strconv.ParseFloat(r.FormValue("precio"), 64)
	if err != nil {
		http.Error(w, "Precio inválido", http.StatusBadRequest)
		return
	}

	categoriaID, err := strconv.Atoi(r.FormValue("categoria_id"))
	if err != nil {
		http.Error(w, "Categoría inválida", http.StatusBadRequest)
		return
	}

	producto := models.Producto{
		Nombre:      r.FormValue("nombre"),
		Descripcion: r.FormValue("descripcion"),
		Precio:      precio,
		ImagenURL:   r.FormValue("imagen_url"),
		CategoriaID: categoriaID,
	}

	err = models.ProductoRepo.Update(id, producto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	http.Redirect(w, r, "/productos", http.StatusSeeOther)
}

func (pc *ProductoController) Delete(w http.ResponseWriter, r *http.Request, id int) {
	err := models.ProductoRepo.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	http.Redirect(w, r, "/productos", http.StatusSeeOther)
}

func (pc *ProductoController) HandleRoutes(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if path == "/producto/nuevo" {
		if r.Method == "GET" {
			pc.New(w, r)
		} else if r.Method == "POST" {
			pc.Create(w, r)
		}
		return
	}

	// Manejar /producto/{id} y /producto/{id}/accion
	if strings.HasPrefix(path, "/producto/") {
		segments := strings.Split(path, "/")
		if len(segments) >= 3 {
			idStr := segments[2]
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "ID inválido", http.StatusBadRequest)
				return
			}

			if len(segments) == 3 {
				// /producto/{id}
				pc.Show(w, r, id)
			} else if len(segments) == 4 {
				action := segments[3]
				switch action {
				case "editar":
					if r.Method == "GET" {
						pc.Edit(w, r, id)
					} else if r.Method == "POST" {
						pc.Update(w, r, id)
					}
				case "borrar":
					if r.Method == "POST" {
						pc.Delete(w, r, id)
					}
				}
			}
		}
		return
	}

	http.NotFound(w, r)
}

func (pc *ProductoController) APIIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	productos := models.ProductoRepo.GetAll()
	json.NewEncoder(w).Encode(productos)
}
