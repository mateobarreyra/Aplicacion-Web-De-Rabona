package main

import (
	"context"      // Manejo de tiempos límite (timeouts) y cancelación de peticiones
	"database/sql" // Interfaz genérica para interactuar con bases de datos relacionales
	"fmt"          // Entrada y salida de texto (impresión en consola)
	"log"          // Registro de eventos y manejo de errores críticos (Fatalf)
	"net/http"     // Creación del servidor web y enrutamiento de peticiones HTTP
	"os"           // Interacción con el sistema (lectura de variables de entorno)
	"time"         // Manejo de duraciones y fechas (los 5 segundos del timeout)

	_ "github.com/jackc/pgx/v5/stdlib" // Driver de PostgreSQL (se registra internamente)
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"DeRabona/DataBase" // Repositorio de consultas generado por sqlc
	"DeRabona/Handler"  // Capa de Presentación (Handlers HTTP)
	"DeRabona/Logic"    // Capa de Lógica de Negocio (Services)
)

func main() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:Gtr4tt44@localhost:5432/derabona_db?sslmode=disable"
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatalf("Error al abrir la conexion: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("La base de datos no esta respondiendo: %v", err)
	}
	fmt.Println("Conexion a la base de datos local exitosa.")

	// 1. Instanciamos el repositorio de sqlc
	repo := DataBase.New(db)

	// 2. Instanciamos los Services inyectándoles el repo
	equipoService := &Logic.EquiposService{Repo: repo, DB: db}
	ligaService := &Logic.LigasService{Repo: repo}
	partidoService := &Logic.PartidosService{Repo: repo, DB: db}
	tablaService := &Logic.TablaService{Repo: repo}
	authService := &Logic.AuthService{Repo: repo}

	// Crear usuario administrador inicial (admin / admin123) si aún no existe
	authService.SeedUsuarios(ctx)

	// 3. Instanciamos los Handlers inyectándoles los services correspondientes
	homeHandler := &Handler.HomeHandler{
		Ligas:    ligaService,
		Equipos:  equipoService,
		Partidos: partidoService,
		Tabla:    tablaService,
	}
	authHandler := &Handler.AuthHandler{Service: authService}
	equipoHandler := &Handler.EquiposHandler{Service: equipoService}
	ligaHandler := &Handler.LigasHandler{Service: ligaService}
	partidoHandler := &Handler.PartidosHandler{
		Service: partidoService,
		Equipos: equipoService,
		Ligas:   ligaService,
		Tabla:   tablaService,
	}
	tablaHandler := &Handler.TablaHandler{
		Service: tablaService,
		Ligas:   ligaService,
	}

	// 4. Creamos el Multiplexor (ServeMux) y configuramos las rutas
	mux := http.NewServeMux()

	// Endpoint de métricas para Prometheus
	mux.Handle("GET /metrics", promhttp.Handler())

	// Rutas públicas (Partidos y Posiciones + Login)
	mux.HandleFunc("GET /{$}", homeHandler.PublicIndex)
	mux.HandleFunc("GET /login", authHandler.LoginPage)
	mux.HandleFunc("POST /login", authHandler.LoginSubmit)
	mux.HandleFunc("POST /logout", authHandler.Logout)

	// Panel de Administración (requiere login con rol "admin")
	mux.HandleFunc("GET /admin", Handler.RequireAdmin(authService, homeHandler.AdminIndex))

	// Equipos (Creación y Borrado reactivo con HTMX - Solo Admin)
	mux.HandleFunc("POST /equipos", Handler.RequireAdmin(authService, equipoHandler.Create))
	mux.HandleFunc("DELETE /equipos/{id}", Handler.RequireAdmin(authService, equipoHandler.Delete))

	// Ligas (Creación y Borrado reactivo con HTMX - Solo Admin)
	mux.HandleFunc("POST /ligas", Handler.RequireAdmin(authService, ligaHandler.Create))
	mux.HandleFunc("DELETE /ligas/{id}", Handler.RequireAdmin(authService, ligaHandler.Delete))

	// Partidos (Creación y Borrado reactivo con HTMX - Solo Admin)
	mux.HandleFunc("POST /partidos", Handler.RequireAdmin(authService, partidoHandler.Create))
	mux.HandleFunc("DELETE /partidos/{id}", Handler.RequireAdmin(authService, partidoHandler.Delete))

	// Tabla de Posiciones (Inscripción y Borrado reactivo con HTMX - Solo Admin)
	mux.HandleFunc("POST /tabla", Handler.RequireAdmin(authService, tablaHandler.Create))
	mux.HandleFunc("DELETE /tabla/{liga_id}/{equipo_id}", Handler.RequireAdmin(authService, tablaHandler.Delete))

	// 5. Servidor de archivos estáticos
	fileServer := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	port := ":8080"
	fmt.Printf("Servidor escuchando en http://localhost%s\n", port)

	// Envolvemos todo el mux con MetricsMiddleware
	err = http.ListenAndServe(port, Handler.MetricsMiddleware(mux))
	if err != nil {
		fmt.Printf("Error al iniciar el servidor: %s\n", err)
	}
}
