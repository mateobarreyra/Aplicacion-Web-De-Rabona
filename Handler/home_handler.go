package Handler

import (
	"log"
	"net/http"
	"strconv"

	"DeRabona/DataBase"
	"DeRabona/Logic"
	"DeRabona/Views"
)

// HomeHandler atiende tanto la portada pública (/) como el panel de administración (/admin).
type HomeHandler struct {
	Ligas    *Logic.LigasService
	Equipos  *Logic.EquiposService
	Partidos *Logic.PartidosService
	Tabla    *Logic.TablaService
}

// PublicIndex atiende GET /: muestra solo los partidos del día y la tabla de posiciones (solo lectura).
func (h *HomeHandler) PublicIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ligas, err := h.Ligas.ListLigas(ctx)
	if err != nil {
		log.Printf("listar ligas: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	var ligaSeleccionada int32
	var tabla []DataBase.GetTablaPorLigaRow
	if v := r.URL.Query().Get("liga_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil || id <= 0 {
			http.Error(w, "liga_id inválido", http.StatusBadRequest)
			return
		}
		ligaSeleccionada = int32(id)
	} else if len(ligas) > 0 {
		// En la portada pública mostramos por defecto la primera liga disponible
		ligaSeleccionada = ligas[0].ID
	}

	if ligaSeleccionada > 0 {
		tabla, err = h.Tabla.ObtenerTabla(ctx, ligaSeleccionada)
		if err != nil {
			log.Printf("obtener tabla pública de liga %d: %v", ligaSeleccionada, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	// Si el filtro de liga viene por HTMX desde la vista pública, devolvemos solo PublicTablaList
	if r.Header.Get("HX-Request") == "true" {
		if err := Views.PublicTablaList(ligas, tabla, ligaSeleccionada).Render(ctx, w); err != nil {
			log.Printf("renderizar fragmento tabla pública: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	equipos, err := h.Equipos.ListEquipos(ctx)
	if err != nil {
		log.Printf("listar equipos: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	partidos, err := h.Partidos.ListPartidos(ctx)
	if err != nil {
		log.Printf("listar partidos: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := Views.PublicPage(ligas, equipos, partidos, tabla, ligaSeleccionada).Render(ctx, w); err != nil {
		log.Printf("renderizar vista pública: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

// AdminIndex atiende GET /admin: panel completo de administración tras iniciar sesión.
func (h *HomeHandler) AdminIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ligas, err := h.Ligas.ListLigas(ctx)
	if err != nil {
		log.Printf("listar ligas: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	var ligaSeleccionada int32
	var tabla []DataBase.GetTablaPorLigaRow
	if v := r.URL.Query().Get("liga_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil || id <= 0 {
			http.Error(w, "liga_id inválido", http.StatusBadRequest)
			return
		}
		ligaSeleccionada = int32(id)

		tabla, err = h.Tabla.ObtenerTabla(ctx, ligaSeleccionada)
		if err != nil {
			log.Printf("obtener tabla de liga %d: %v", ligaSeleccionada, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := Views.TablaList(ligas, tabla, ligaSeleccionada).Render(ctx, w); err != nil {
			log.Printf("renderizar fragmento tabla: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	equipos, err := h.Equipos.ListEquipos(ctx)
	if err != nil {
		log.Printf("listar equipos: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	partidos, err := h.Partidos.ListPartidos(ctx)
	if err != nil {
		log.Printf("listar partidos: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	claims := UsuarioFromContext(ctx)
	username := "admin"
	if claims != nil {
		username = claims.Username
	}

	errorMsg := r.URL.Query().Get("error")

	if err := Views.AdminPage(username, ligas, equipos, partidos, tabla, ligaSeleccionada, errorMsg).Render(ctx, w); err != nil {
		log.Printf("renderizar admin: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
