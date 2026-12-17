package Handler

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"DeRabona/DataBase"
	"DeRabona/Logic"
	"DeRabona/Views"
)

const maxEscudoSize = 2 << 20 // 2 MB

var extensionesEscudo = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

type EquiposHandler struct {
	Service *Logic.EquiposService
}

func guardarEscudo(r *http.Request, equipoNombre string) (string, error) {
	file, _, err := r.FormFile("escudo")
	if err == http.ErrMissingFile {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("error leyendo archivo: %w", err)
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("error leyendo encabezado: %w", err)
	}

	mime := http.DetectContentType(buf[:n])
	ext, ok := extensionesEscudo[mime]
	if !ok {
		return "", fmt.Errorf("formato no permitido (%s): usá PNG, JPG o WEBP", mime)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("error rebobinando archivo: %w", err)
	}

	if err := os.MkdirAll(filepath.Join("static", "uploads", "escudos"), 0o755); err != nil {
		return "", fmt.Errorf("error creando directorio de escudos: %w", err)
	}

	slug := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(equipoNombre), " ", "-"))
	filename := fmt.Sprintf("%s-%d%s", slug, time.Now().UnixNano(), ext)
	dstPath := filepath.Join("static", "uploads", "escudos", filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("error creando archivo: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(file, maxEscudoSize)); err != nil {
		return "", fmt.Errorf("error guardando archivo: %w", err)
	}

	return "/static/uploads/escudos/" + filename, nil
}

// Create atiende POST /equipos: crea el equipo (con escudo opcional), consulta la lista actualizada
// y devuelve el fragmento HTML de la lista de equipos (más los selectores OOB) para HTMX.
func (h *EquiposHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := r.ParseMultipartForm(maxEscudoSize); err != nil {
		http.Error(w, "formulario inválido o archivo mayor a 2 MB", http.StatusBadRequest)
		return
	}

	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if nombre == "" {
		http.Error(w, "el nombre del equipo es obligatorio", http.StatusBadRequest)
		return
	}

	escudoURL, err := guardarEscudo(r, nombre)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = h.Service.Repo.CreateEquipo(ctx, DataBase.CreateEquipoParams{
		Nombre:    nombre,
		EscudoUrl: escudoURL,
	})
	if err != nil {
		log.Printf("crear equipo: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	equipos, err := h.Service.ListEquipos(ctx)
	if err != nil {
		log.Printf("listar equipos tras crear: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := Views.EquipoListConOOB(equipos).Render(ctx, w); err != nil {
		log.Printf("renderizar EquipoList: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

// Delete atiende DELETE /equipos/{id}: obtiene el ID de la URL, elimina el equipo
// y devuelve una respuesta vacía con 200 OK para que HTMX quite la fila del DOM.
func (h *EquiposHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	if idStr == "" {
		idStr = r.FormValue("id")
	}
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	if err := h.Service.DeleteEquipo(ctx, int32(id)); err != nil {
		log.Printf("eliminar equipo: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		equipos, err := h.Service.ListEquipos(ctx)
		if err != nil {
			log.Printf("listar equipos tras eliminar: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if err := Views.SelectsEquiposOOB(equipos).Render(ctx, w); err != nil {
			log.Printf("renderizar SelectsEquiposOOB: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}
