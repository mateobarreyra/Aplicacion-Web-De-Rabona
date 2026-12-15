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

Capturas de Pantalla de La Pagina Web:

<img width="1887" height="942" alt="Captura de pantalla de 2026-12-15 18-42-57" src="https://github.com/user-attachments/assets/fa8b573c-6e3c-43ad-991c-462c4fbe1678" />

<img width="1898" height="933" alt="Captura de pantalla de 2026-12-15 18-43-21" src="https://github.com/user-attachments/assets/fbcdf873-db0f-4272-ad9b-b786b3bf7af2" />

<img width="1892" height="922" alt="Captura de pantalla de 2026-12-15 18-43-45" src="https://github.com/user-attachments/assets/1db83b78-9a3d-493a-9798-030206428ad0" />

<img width="1896" height="931" alt="Captura de pantalla de 2026-12-15 18-44-02" src="https://github.com/user-attachments/assets/b2f7df65-3f54-4137-a614-f0158a3b719a" />



