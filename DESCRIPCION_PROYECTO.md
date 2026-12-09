# geekit — Descripción del Proyecto

## 1. Visión General

**geekit** es una aplicación web inspirada en *Letterboxd*, pero enfocada en el universo de la música. Además de permitir que cada persona registre, puntúe y reseñe lo que escucha en su propio muro, busca convertirse en un espacio para **aprender sobre historia y cultura musical**, explorando el trasfondo detrás de cada artista, álbum y canción.

---

## 2. Funcionalidades Principales

### 2.1. Exploración de Artistas
Cada artista cuenta con un perfil detallado donde los usuarios pueden descubrir:
- Su **estilo musical** y evolución sonora.
- Su **historia y trayectoria**.
- **Decisiones artísticas** clave que marcaron su carrera.
- Su discografía (álbumes y canciones).

### 2.2. Contexto Integral de Obras (Álbumes y Canciones)
Para cada obra musical (ya sea un álbum completo o una canción individual), la plataforma reúne los factores que influenciaron su proceso creativo:
1. **Momento histórico y sociocultural:** el contexto político, social, cultural y musical de la época en que nació la obra.
2. **Contexto personal, producción y *fun facts*:** situaciones de la vida de los artistas y productores involucrados durante el momento de creación, junto con datos curiosos (*fun facts*) relacionados con la obra, incluso si no fueron determinantes en el proceso creativo.
3. **Explicación de la letra:** análisis, significado, referencias e interpretaciones disponibles de la letra (cuando exista información en internet o aportes documentados).

### 2.3. Muro Personal y Reseñas (Estilo Letterboxd)
El núcleo interactivo de la aplicación gira en torno a la experiencia personal de escucha:
- Cada usuario cuenta con su **propio muro**.
- Puede registrar álbumes o canciones que haya escuchado, con la posibilidad de **diferenciar y filtrar claramente entre álbumes y canciones** dentro del muro.
- Puede asignar una **puntuación** a cada obra y, de manera opcional, escribir una **review** personal.

### 2.4. Comunidad y Comentarios Públicos
- Cada usuario puede dejar **comentarios públicos** tanto en perfiles de **artistas** como en **álbumes** y **canciones**, fomentando la conversación y el intercambio de perspectivas sobre la música.

---

## 3. Stack Tecnológico

- **Frontend:** React + TypeScript (Vite, CSS Modules y variables CSS).
- **Backend:** Go (Golang) con `net/http` estándar (routing moderno de Go 1.22+) o router ligero como `chi`.
- **Base de Datos:** PostgreSQL 16 (orquestado localmente mediante Docker Compose).
- **Acceso a Datos y Migraciones:** Driver `pgx/v5` + migraciones SQL versionadas (`goose` o `golang-migrate`), con opción de `sqlc` para generar código Go tipado a partir de SQL puro.
- **Seguridad y Autenticación:** JSON Web Tokens (`golang-jwt/jwt/v5`) y hashing de contraseñas con `golang.org/x/crypto` (`bcrypt` o `argon2id`).
- **Validación:** Validación explícita de payloads en structs de entrada (manual o con `go-playground/validator`).

---

## 4. Arquitectura y Patrones en Go Idiomático

Para lograr una implementación limpia, extensible y fiel a la filosofía de Go (composición e interfaces en lugar de herencia), el backend se organiza por capas y aplica patrones idiomáticos donde aportan valor real:

- **Arquitectura en Capas (`Handler → Service → Repository`):** separa el transporte HTTP (`handler`), la lógica de negocio (`service`) y el acceso a PostgreSQL (`repository`), desacoplados mediante **interfaces pequeñas definidas en el lado del consumidor**.
- **Composición e Interfaces (equivalente idiomático a Template Method / Factory Method):**
  - El flujo de carga/enriquecimiento de fichas de obras (`ALBUM` vs. `SONG`) comparte una estructura común (obtener obra, adjuntar contexto histórico, contexto personal/*fun facts* y métricas) delegando los detalles específicos a implementaciones de una interfaz según el tipo de obra.
  - Funciones constructoras (`New...`) e interfaces para resolver operaciones polimórficas (por ejemplo, comentarios o entradas de muro asociadas a un artista, álbum o canción).
- **Query Builder / Functional Options (Builder):** construcción paso a paso de consultas SQL dinámicas y parametrizadas con `pgx` (filtros combinables por artista, década, género, puntuación mínima, búsqueda por texto y ordenamiento) y ensamblado limpio de DTOs de respuesta enriquecidos.
- **Strategy mediante Interfaces o Tipos de Función:** permite intercambiar algoritmos sin modificar los consumidores, por ejemplo para ordenar el muro personal, calcular promedios/rankings o integrar distintas fuentes externas de información musical y de letras.
- **Middleware Chain (`func(http.Handler) http.Handler`):** encadena responsabilidades transversales de forma declarativa en `net/http` / `chi`: logging, CORS, recuperación de *panics*, autenticación JWT, autorización de recursos y manejo centralizado de errores JSON.

---

## 5. Seguridad con JWT

La seguridad de la aplicación estará basada en **JWT (JSON Web Tokens)** siguiendo buenas prácticas:

- **Registro y autenticación:** contraseñas almacenadas de forma segura mediante hashing fuerte (`bcrypt` o `argon2id` con `golang.org/x/crypto`).
- **Gestión de tokens:** emisión de *Access Tokens* firmados (`golang-jwt/jwt/v5`) con expiración corta y soporte recomendado para *Refresh Tokens* (idealmente en cookies `HttpOnly`, `Secure` y `SameSite`) para mantener sesiones seguras.
- **Rutas protegidas y autorización:** middleware HTTP de verificación de JWT para acciones autenticadas (puntuar obras, publicar reseñas en el muro, comentar) y control de propiedad para garantizar que cada usuario solo pueda editar o eliminar su propio contenido.
- **Validación de entrada:** decodificación estricta de JSON (`encoding/json`) y validación de payloads antes de ejecutar la lógica de negocio.

---

## 6. Modelo de Dominio Conceptual

Para evitar columnas nulas en reseñas, contextos y comentarios, las obras musicales se modelan mediante una entidad base **`Work`** (`type: ALBUM | SONG`) vinculada 1:1 con los detalles propios de cada formato. De forma inicial, las principales entidades del sistema a modelar en PostgreSQL (mediante migraciones SQL y structs en Go) serán:

- **`User`:** credenciales, perfil público y relación con su muro, reseñas y comentarios.
- **`Artist`:** nombre, estilo, biografía/historia, decisiones artísticas.
- **`Work` (Obra):** entidad unificadora con `type` (`ALBUM` | `SONG`), título, fecha de lanzamiento, portada, artistas y productores. Permite referenciar obras de forma limpia sin claves foráneas nulas y diferenciar álbumes de canciones en el muro.
- **`Album`:** detalles específicos vinculados 1:1 a una `Work` de tipo `ALBUM` (tipo de lanzamiento, lista de temas/canciones asociadas).
- **`Song`:** detalles específicos vinculados 1:1 a una `Work` de tipo `SONG` (duración, número de pista, álbum padre opcional para sencillos, explicación de letra).
- **`HistoricalContext` / `CreativeContext`:** momento histórico/sociocultural y vivencias de artistas/productores asociadas a una `Work`.
- **`FunFact`:** curiosidades vinculadas a una `Work` o `Artist`.
- **`Review` (Entrada de Muro):** puntuación obligatoria, texto de reseña opcional, fecha de escucha y referencia única a `Work` (lo que permite filtrar fácilmente el muro por álbumes o canciones).
- **`Comment`:** comentarios públicos asociados a una `Work` o a un `Artist`.

---

## 7. Estructura Inicial del Proyecto

```text
geekit/
├── backend/                # API REST en Go (net/http / chi + pgx + migraciones SQL)
│   ├── cmd/api/            # Punto de entrada (main.go) y wiring de dependencias
│   ├── internal/           # Código privado de la aplicación (handler, service, repository, domain, middleware)
│   └── migrations/         # Migraciones SQL versionadas para PostgreSQL
├── frontend/               # Aplicación SPA en React + TypeScript
├── docker-compose.yml      # Servicio de PostgreSQL 16 para desarrollo
├── DESCRIPCION_PROYECTO.md # Descripción funcional y técnica del proyecto
└── README.md               # Presentación breve del repositorio
```

---

## 8. Roadmap de Implementación

El desarrollo seguirá una estrategia de **esquema completo + cortes verticales (*vertical slices*)**: se define primero el modelo de datos global en PostgreSQL con datos de prueba reales, y luego se construye funcionalidad por funcionalidad atravesando todas las capas (`Repository → Service → Handler → Ruta → Frontend`), en lugar de crear todos los repositorios vacíos por adelantado.

### Fase 0: Base Técnica e Infraestructura
- Levantar PostgreSQL localmente con [docker-compose.yml](file:///home/mmaglione/Documents/geekit/docker-compose.yml), inicializar el módulo Go (`go mod init`) y estructurar `cmd/api` e `internal/`.
- Configurar migraciones SQL (`goose` o `golang-migrate`), lectura de variables de entorno, recarga automática en desarrollo (ej. `air`) y middleware centralizado de logging, CORS y errores JSON.

### Fase 1: Esquema de Dominio, Seed y Autenticación JWT
- Definir las migraciones SQL completas adoptando la entidad base `Work` (`ALBUM` | `SONG`) para evitar columnas nulas y facilitar la diferenciación en el muro.
- Crear un comando/script de *seed* en Go (o SQL) con artistas, álbumes, canciones, contextos históricos, *fun facts* y explicaciones de letras reales para probar y diseñar sobre datos concretos.
- Implementar el primer corte vertical: registro, login (`/auth/register`, `/auth/login`, `/auth/me`) y middleware de autenticación/autorización con JWT.

### Fase 2: Catálogo y Ficha Cultural de Obras (Solo Lectura)
- Endpoints de exploración de artistas, álbumes y canciones, incluyendo su contexto histórico/sociocultural, vivencias, *fun facts* y explicación de letra.
- Aplicación de patrones idiomáticos:
  - **Query Builder SQL:** construcción dinámica y segura de consultas parametrizadas en `pgx` (artista, década, estilo, tipo de obra `ALBUM`/`SONG`, ordenamiento).
  - **Composición e Interfaces:** armado estandarizado de la ficha enriquecida de una `Work`, delegando detalles específicos según sea álbum o canción.

### Fase 3: Frontend Artesanal (Base Visual y Catálogo)
- Base en `frontend/` con Vite + React + TypeScript, utilizando **CSS Modules** y un archivo de *design tokens* (`tokens.css` con variables CSS) sin librerías externas de UI, para priorizar el aprendizaje de CSS moderno (Grid, Flexbox, tipografía editorial, responsive).
- Conectar las primeras vistas reales contra la API en Go: exploración de artistas, fichas de álbumes/canciones y flujo de login/registro.

### Fase 4: Muro Personal y Reseñas (Núcleo *Letterboxd*)
- Corte vertical de `Review`: crear, editar y eliminar puntuaciones y reseñas opcionales sobre una `Work`, validando propiedad mediante JWT.
- Vista del muro del usuario con pestañas/filtros diferenciados para **Álbumes** y **Canciones**.
- Uso de interfaces/funciones tipo **Strategy** para ordenar y filtrar entradas del muro o calcular estadísticas de escucha.

### Fase 5: Comunidad (Comentarios Públicos)
- Corte vertical de `Comment` en perfiles de `Artist` y en fichas de `Work` (álbumes y canciones).
- Resolución polimórfica mediante interfaces y constructores en Go para unificar la creación y consulta de comentarios según la entidad objetivo.

### Fase 6: Curación de Contenido y Pulido
- Endpoints protegidos por rol (`ADMIN` / curador en JWT) para cargar y editar artistas, obras, contextos históricos, *fun facts* y letras sin depender del *seed*.
- Pulido visual del frontend artesanal, estados vacíos, microinteracciones CSS y alineación estricta de contratos JSON entre los structs de Go y las interfaces TypeScript del frontend (opcionalmente con especificación OpenAPI).
