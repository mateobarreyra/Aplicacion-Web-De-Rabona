Actualización: Interfaz Reactiva (HTMX) y Control de Acceso por Roles

Este documento detalla las modificaciones realizadas sobre la arquitectura en tres capas (`DataBase`, `Logic`, `Handler`/`Views`) de **De Rabona** para incorporar interactividad sin recarga de página mediante **HTMX**, autenticación segura con **JWT y bcrypt**, y la separación entre una portada pública de solo lectura y un panel privado de administración.

---

Resumen de Modificaciones

### 1. Interfaz Reactiva sin Recarga de Página (HTMX + `templ`)
Se reemplazó el flujo tradicional de envío de formularios con redirección completa (*Post/Redirect/Get*) por actualizaciones parciales del DOM:
* **Creación y consulta parcial (`hx-post`, `hx-get`):** Al crear ligas, equipos, partidos o inscripciones, los handlers devuelven únicamente el fragmento HTML de la tabla actualizada (`hx-target` + `hx-swap="outerHTML"`) y resetean el formulario automáticamente.
* **Borrado reactivo (`hx-delete`):** Cada fila incorpora botones que envían peticiones `DELETE` a endpoints RESTful (`/ligas/{id}`, `/equipos/{id}`, `/partidos/{id}`, `/tabla/{liga_id}/{equipo_id}`) y eliminan el elemento `<tr>` correspondiente del DOM al recibir `200 OK`.
* **Sincronización Out-of-Band (`hx-swap-oob="true"`):** Al crear o eliminar ligas y equipos, se actualizan en simultáneo todos los selectores (`<select>`) dependientes; al registrar o borrar partidos finalizados, se refresca automáticamente la tabla de posiciones y las alertas de validación.

### 2. Autenticación y Control de Acceso (`JWT` + `bcrypt`)
Se implementó un sistema de seguridad *stateless* adaptado a aplicaciones Server-Side Rendering:
* **Almacenamiento seguro de credenciales:** Nueva tabla `usuarios` en PostgreSQL (`schema.sql`) y consultas tipadas en `sqlc` (`queries.sql`). Las contraseñas se almacenan exclusivamente mediante hash **bcrypt** (`Logic/auth_service.go`).
* **Tokens JWT en Cookies `HttpOnly`:** Al iniciar sesión, el servidor firma un token **JWT (`HS256`)** con los *claims* `username` y `rol`, enviándolo en una cookie con atributos `HttpOnly` y `SameSite=Lax`. El navegador adjunta la credencial automáticamente en cada petición estándar o de HTMX, mitigando ataques XSS y CSRF sin requerir JavaScript en el cliente.
* **Middleware de autorización (`RequireAdmin`):** Intercepta todas las vistas administrativas y operaciones de escritura/borrado (`POST` y `DELETE`), verificando la firma del token y exigiendo `rol == "admin"`. Soporta redirecciones tanto tradicionales (`303 See Other`) como asíncronas mediante la cabecera `HX-Redirect`.
* **Usuario inicial automático (`SeedUsuarios`):** Al iniciar el servidor, se crea automáticamente una cuenta administradora por defecto si aún no existe en la base de datos.

### 3. Separación en Dos Vistas: Portada Pública vs. Panel Admin
Se dividió la interfaz en dos experiencias independientes:
* **Vista Pública (`GET /`):** Página de solo lectura (`PublicPage`, `PublicPartidoList`, `PublicTablaList`) donde los visitantes visualizan únicamente los partidos de la jornada y las tablas de posiciones (con filtro por liga vía HTMX), sin formularios de edición, botones de borrado ni enlaces visibles hacia el panel administrativo.
* **Panel de Administración (`GET /admin`):** Accesible únicamente tras autenticarse en `/login`. Concentra la gestión completa de ligas, equipos, partidos e inscripciones, junto con el cierre de sesión (`POST /logout`).
## Cómo probar las funcionalidades

### 1. Iniciar la aplicación
Con PostgreSQL activo en local, ejecutar desde la raíz del proyecto:

## Cómo probar las funcionalidades

### 1. Iniciar la aplicación
Con PostgreSQL activo en local, ejecutar desde la raíz del proyecto:

```bash
make db-schema   # Solo la primera vez para crear las tablas
make run-app     # Levanta el servidor en http://localhost:8080```

2. Vista Pública vs. Panel de Administración
Portada Pública (http://localhost:8080/): Acceso libre de solo lectura. Muestra los partidos de la jornada y las tablas de posiciones (filtrables por liga sin recargar), sin formularios ni enlaces visibles hacia /admin.

Panel Admin (http://localhost:8080/admin): Accesible únicamente tras autenticarse en /login. Concentra el alta y baja de ligas, equipos, partidos e inscripciones.

3. Autenticación y Control de Acceso (JWT + bcrypt)
Protección de rutas: Entrar a http://localhost:8080/admin sin haber iniciado sesión redirige automáticamente a /login (tanto en navegación estándar como en peticiones HTMX).

Sesión stateless: Al ingresar con admin / admin123, el servidor genera un token JWT dentro de una cookie HttpOnly (SameSite=Lax). En PostgreSQL las claves se guardan hasheadas con bcrypt.

Cierre de sesión: El botón Cerrar sesión (POST /logout) elimina la cookie y bloquea nuevamente el acceso al panel.

4. Interfaz Reactiva sin Recarga (HTMX + templ)
Dentro de /admin, todas las operaciones actualizan la pantalla de forma parcial:

Creación parcial (hx-post): Al cargar una liga, equipo, partido o inscripción, solo se reemplaza la tabla afectada y se vacía el formulario.

Sincronización en vivo (hx-swap-oob): Crear o eliminar ligas y equipos actualiza al instante todos los selectores (<select>); registrar o borrar partidos finalizados recalcula automáticamente la tabla de posiciones.

Borrado reactivo (hx-delete): Eliminar un registro quita únicamente esa fila (<tr>) del DOM sin refrescar la página.
