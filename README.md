# De Rabona (Resultados y seguimiento de partidos de fútbol en tiempo real).
Les comparto De Rabona, una aplicación web full-stack monolítica con Server-Side Rendering (SSR) e interfaz reactiva que desarrollé desde cero en Go sobre entorno Linux para la gestión integral de torneos, ligas, clubes, partidos y tablas de posiciones de fútbol.

Más allá de la funcionalidad del dominio (cálculo automático de puntajes, control de inscripciones y reversión transaccional de estadísticas al eliminar encuentros o equipos), el foco principal estuvo puesto en diseñar una arquitectura en tres capas (Presentación, Lógica de Negocio y Acceso a Datos) pensada para ser modular, mantenible y adaptable:

Backend y Lógica de Negocio (Go): Desarrollado con la biblioteca estándar (net/http, database/sql), inyección de dependencias y manejo de transacciones atómicas (ACID) para asegurar la integridad de los datos en cada operación crítica.

Persistencia Desacoplada (PostgreSQL + sqlc): Consultas SQL tipadas generadas con sqlc sobre el driver pgx/v5. Al apoyarse en contratos claros e interfaces estándar de Go, la capa de datos está preparada para adaptarse a otros motores de bases de datos relacionales sin alterar la lógica de negocio.

Evolución de la Capa de Presentación — De API REST a SSR Reactivo (templ + HTMX): Gracias al bajo acoplamiento entre capas, el sistema migró desde una API REST que intercambiaba JSON hacia una arquitectura HTML-first renderizada en el servidor. Si bien conserva convenciones RESTful en sus rutas y verbos HTTP (GET, POST, DELETE), los controladores responden directamente con componentes HTML tipados en templ para que HTMX ejecute actualizaciones parciales del DOM y Out-of-Band swaps en tiempo real sin necesidad de escribir JavaScript en el cliente, acompañado por un diseño minimalista con Pico.css.

Infraestructura, Automatización y Testing (Docker + Hurl): Todo el ecosistema está contenerizado con Docker y Docker Compose, con flujos de compilación, generación de código y limpieza automática orquestados vía Makefile, además de pruebas end-to-end automatizadas con Hurl.

Seguridad y Control de Acceso: Autenticación basada en JWT almacenados en cookies HttpOnly, contraseñas protegidas con bcrypt y middlewares de autorización para diferenciar permisos de administrador y lectura de usuario.

Monitoreo y Observabilidad: Instrumentación de métricas HTTP (tasa de peticiones y latencias) mediante middleware propio en Go expuesto hacia Prometheus y visualizado en Grafana.

Nota sobre Credenciales y Entorno de Prueba: Las credenciales por defecto incluidas en el código y en la configuración de servicios (conexión a la base de datos local, clave de respaldo para la firma JWT y usuario administrador inicial admin / admin123) se mantienen visibles de forma intencional para facilitar la evaluación académica y permitir que cualquier persona pueda clonar y levantar el proyecto de manera directa sin configuraciones previas. Se trata exclusivamente de valores ficticios de desarrollo aislados en localhost (sin reutilización de claves personales), y la aplicación admite su sobrescritura mediante variables de entorno (DATABASE_URL, JWT_SECRET) para escenarios de despliegue productivo.
