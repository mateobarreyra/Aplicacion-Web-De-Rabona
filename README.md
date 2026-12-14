Monitoreo y Observabilidad (Prometheus + Grafana)

Este documento describe la arquitectura, instrumentación y visualización implementada para monitorear el rendimiento y la disponibilidad de la aplicación web De Rabona, siguiendo el estándar RED (Rate, Errors, Duration) y las métricas nativas del runtime de Go.

🏗️ Arquitectura de Monitoreo

El sistema utiliza un modelo pull-based con Prometheus y visualización en tiempo real mediante Grafana,


Aplicación Go (localhost:8080): Expone sus métricas en el endpoint /metrics mediante promhttp.Handler().

Prometheus (localhost:9090): Contenedor Docker que recolecta (scrapea) las métricas cada 15 segundos desde la aplicación anfitriona a través de host.docker.internal:8080 y las almacena en su base de datos de series temporales (TSDB).

Grafana (localhost:3000): Contenedor Docker conectado a Prometheus mediante la red interna de Compose (http://prometheus:9090), encargado de graficar las consultas PromQL en tiempo real.

📈 Métricas Instrumentadas

La instrumentación se centralizó en un único middleware HTTP (Handler/metrics_middleware.go) que envuelve el http.ServeMux principal sin acoplar lógica de monitoreo dentro de los handlers de negocio:

1. Métricas HTTP Personalizadas (Marco RED)

http_requests_total (CounterVec): Contador acumulativo de todas las peticiones HTTP procesadas.

Labels: method (GET, POST, DELETE), path (plantilla de ruta normalizada) y status (código HTTP real capturado mediante statusResponseWriter).

http_request_duration_seconds (HistogramVec): Histograma que distribuye los tiempos de respuesta en buckets predefinidos (prometheus.DefBuckets) para calcular percentiles de latencia.

Labels: method y path.

2. Control de Cardinalidad en Rutas

Para evitar la explosión de series temporales en Prometheus al recibir parámetros dinámicos (como /equipos/1, /equipos/2, /ligas/5), el middleware normaliza las rutas utilizando r.Pattern de Go (DELETE /equipos/{id}, DELETE /tabla/{liga_id}/{equipo_id}) y agrupa los recursos estáticos bajo /static/*. Asimismo, excluye el endpoint /metrics para que el propio scrapeo de Prometheus no altere el tráfico real de usuarios.

3. Métricas Nativas del Runtime de Go

Sin código adicional, el cliente oficial (prometheus/client_golang) exporta automáticamente métricas de infraestructura y ejecución:

go_goroutines: Cantidad de goroutines activas concurrentemente.

go_memstats_alloc_bytes: Memoria heap asignada en tiempo real.

process_cpu_seconds_total: Tiempo de CPU consumido por el proceso.

