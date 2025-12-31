# 🎯 ProgressTrack

> 📖 **Español** | **[English](./README.md)**

**ProgressTrack** es una aplicación CLI moderna y colorida que te permite trackear tu progreso en cualquier tipo de contenido: videojuegos, anime, libros, películas, series y manga. Mantén un historial completo de tus avances, organiza tu backlog y nunca olvides dónde dejaste esa serie o ese libro.

## ✨ Características

### Características Principales
- 🎮 **Soporte multi-tipo**: Trackea juegos, anime, libros, películas, series y manga
- 📂 **Categorías flexibles**: Organiza por consola, plataforma de streaming, género, etc.
- 🎯 **Tracking de progreso**: Registra tus avances como commits de Git
- 📊 **Estados inteligentes**: Automáticamente usa "playing", "watching", "reading" según el tipo
- 📚 **Historial completo**: Revisa todo tu progreso con el comando `log`
- 🔍 **IDs únicos por tipo**: Diferencia fácilmente entre anime #1, libro #1, juego #1
- 💾 **Almacenamiento configurable**: Ubicación personalizable vía variable de entorno

### UI e Interfaz
- 🖥️ **TUI Interactiva**: Hermosa interfaz de terminal para navegar y gestionar tu contenido
- 🎨 **Interfaz colorida con Nerd Fonts**: Colores e iconos específicos por tipo
- 🔍 **Búsqueda poderosa**: Filtrado local y búsqueda global entre todos los items
- ⚡ **Atajos de teclado**: Navegación rápida con teclas estilo vim (j/k, /)
- 🎭 **Iconos inteligentes**: Visualización clara con iconos específicos para cada tipo y estado

### Características CLI
- ⚡ **Comandos cortos**: Aliases y flags cortos para escribir menos (-i, -t, -m, -d)
- ✏️ **Editar items**: Modifica cualquier campo sin perder el historial de progreso
- 🗑️ **Eliminación segura**: Elimina items y categorías con confirmación
- 🔬 **Modo dry-run**: Previsualiza cambios antes de aplicarlos (--dry-run)
- 📝 **Operaciones por lotes**: Gestiona múltiples items eficientemente

## 🚀 Instalación

### Método 1: Script de instalación automática (Recomendado)

```bash
# Clonar el repositorio
git clone https://github.com/abravon/progresstrack.git
cd progresstrack

# Ejecutar el instalador interactivo
./install.sh
```

El script te preguntará:
1. **Instalación global** (requiere sudo) → `/usr/local/bin/ptrack`
2. **Instalación de usuario** (sin sudo) → `~/.local/bin/ptrack`
3. **Solo compilar** (no instalar)

### Método 2: Usando Makefile

```bash
# Ver todas las opciones
make help

# Compilar el binario
make build

# Instalar globalmente (requiere sudo)
make install

# Instalar para el usuario actual (sin sudo)
make install-user

# Desinstalar
make uninstall        # instalación global
make uninstall-user   # instalación de usuario
```

### Método 3: Manual

```bash
# Clonar el repositorio
git clone https://github.com/abravon/progresstrack.git
cd progresstrack

# Compilar
go build -o ptrack ./cmd/ptrack

# Instalar manualmente
sudo mv ptrack /usr/local/bin/  # global
# O
mkdir -p ~/.local/bin && mv ptrack ~/.local/bin/  # usuario
```

### Configurar PATH (si instalaste en ~/.local/bin)

Agrega esta línea a tu `~/.bashrc`, `~/.zshrc`, o equivalente:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Luego recarga tu shell:

```bash
source ~/.bashrc  # o source ~/.zshrc
```

## 🎨 Interfaz Colorida

ProgressTrack incluye una hermosa interfaz con:
- **Colores por tipo**: Anime (Rosa), Libros (Verde), Juegos (Azul), Películas (Amarillo), Series (Púrpura), Manga (Rojo)
- **Iconos Nerd Font**:
  - Estados:  playing,  watching,  reading, 󰃰 backlog,  completed,  abandoned
  - Tipos:  games,  anime,  books, 󰿎 movies, 󰃽 series,  manga
- **Separadores visuales**: ═ para secciones principales, ─ para subsecciones
- **IDs destacados**: En rosa/bold para fácil identificación

---

## 🖥️ TUI Interactiva (Interfaz de Usuario en Terminal)

Inicia la interfaz interactiva con:

```bash
ptrack ui
```

### Navegación y Características

La TUI proporciona una hermosa interfaz manejada por teclado para gestionar todo tu contenido:

**Pantalla Principal (Dashboard)**
- Ver resumen de todos los tipos de contenido con conteos
- Presiona teclas numéricas (1-6) para ver cada tipo
- Presiona `C` para ver todas las categorías
- Presiona `/` para iniciar **búsqueda global** entre todos los items
- Presiona `N` para crear un nuevo item
- Presiona `Q` para salir

**Pantallas de Lista por Tipo** (Anime, Juegos, Libros, etc.)
- Navega todos los items de un tipo específico
- Presiona `/` para **filtrar la lista actual** (búsqueda en tiempo real)
- Presiona `N` para crear un nuevo item
- Presiona `↑/↓` o `j/k` para navegar
- Presiona `Enter` para ver detalles del item
- Presiona `ESC` para regresar al dashboard

**Pantalla de Detalles del Item**
- Ver información completa del item e historial de progreso
- Presiona `P` para agregar entrada de progreso
- Presiona `S` para cambiar estado
- Presiona `E` para editar campos del item
- Presiona `D` para eliminar item (con confirmación)
- Presiona `ESC` para regresar a la lista

**Pantalla de Categorías**
- Ver todas las categorías agrupadas por tipo
- Presiona `N` para crear una nueva categoría
- Presiona `↑/↓` o `j/k` para navegar
- Presiona `Enter` para ver detalles de la categoría
- Presiona `ESC` para regresar al dashboard

**Pantalla de Detalle de Categoría**
- Ver todos los items en una categoría específica
- Presiona `/` para **filtrar items** en esta categoría
- Presiona `N` para crear un nuevo item (categoría pre-llenada)
- Presiona `↑/↓` o `j/k` para navegar
- Presiona `Enter` para ver detalles del item
- Presiona `ESC` para regresar a la lista de categorías

### Modos de Búsqueda

**Búsqueda Local** (Listas de Tipos y Detalles de Categoría)
- Presiona `/` para activar
- Escribe para filtrar la vista actual en tiempo real
- Búsqueda sin distinción de mayúsculas en título, categoría y tipo
- Presiona `ESC` para limpiar búsqueda

**Búsqueda Global** (Desde Dashboard)
- Presiona `/` desde el dashboard
- Busca entre TODOS los items de TODOS los tipos
- Los resultados muestran icono de tipo, estado y categoría
- Presiona `↑/↓` para navegar resultados
- Presiona `Enter` para ver item seleccionado
- Presiona `ESC` para regresar al dashboard

### Resumen de Atajos de Teclado

| Tecla | Acción | Disponible Desde |
|-------|--------|------------------|
| `↑/↓` o `j/k` | Navegar listas | Todas las pantallas de lista |
| `Enter` | Seleccionar/Ver | Todas las pantallas de lista |
| `ESC` | Regresar | Todas las pantallas |
| `Q` | Salir | Dashboard |
| `1-6` | Ir a tipo | Dashboard |
| `C` | Ver categorías | Dashboard |
| `/` | Buscar/Filtrar | Dashboard, listas, categorías |
| `N` | Crear nuevo item/categoría | Dashboard, listas, categorías |
| `P` | Agregar progreso | Detalles del item |
| `S` | Cambiar estado | Detalles del item |
| `E` | Editar item | Detalles del item |
| `D` | Eliminar item | Detalles del item |

### Formularios Interactivos

**Agregar Item**: Asistente de dos pasos
1. Seleccionar tipo de item (game, anime, book, movie, series, manga)
2. Llenar detalles (título, categoría, campos específicos del tipo)
- Navegar campos con `↑/↓`
- Editar campo con `Enter`
- Guardar con `Ctrl+S`
- Cancelar con `ESC`

**Editar Item**: Formulario pre-poblado
- Todos los campos muestran valores actuales
- Modifica solo lo que necesites
- Los cambios se resaltan
- Guardar con `Ctrl+S`

**Agregar Progreso**: Formulario de entrada rápida
- Mensaje (requerido)
- Detalles (opcional)
- Auto-timestamp en cada entrada

---

## 📖 Guía de Uso

### Flujo básico

1. **Crear categorías** (plataformas, géneros, servicios de streaming)
2. **Agregar items** (juegos, anime, libros, etc.) a tus categorías
3. **Cambiar estados** cuando empieces, completes o abandones
4. **Registrar progreso** como commits de Git usando el ID del item

---

## 🎮 Ejemplos por Tipo

### 🎌 Anime

```bash
# 1. Crear categoría de anime
ptrack add category "Crunchyroll" --type anime
ptrack add category "Netflix Anime" --type anime

# 2. Agregar un anime
ptrack add item "Demon Slayer" \
  -c "Netflix Anime" \
  -t anime \
  --studio "ufotable" \
  --episodes 26 \
  --year 2019 \
  --season 1

# 3. Cambiar estado a "watching"
ptrack status "Demon Slayer" --set watching

# 4. Registrar progreso (usando ID y tipo)
ptrack list anime  # Ver el ID del item
ptrack add progress --id 1 --type anime \
  -m "Episodio 19: Hinokami Kagura" \
  -d "Tanjiro despierta la técnica de su padre. Animación increíble!"

# También puedes usar el título directamente
ptrack add progress "Demon Slayer" \
  -m "Episodio 20: Continúa la batalla"

# 5. Ver historial (con flags cortos)
ptrack log -t anime -i 1
ptrack log "Demon Slayer"  # o por título
```

### 🎮 Videojuegos

```bash
# 1. Crear categoría
ptrack add category "Nintendo Switch" --type gaming
ptrack add category "PlayStation 5" --type gaming

# 2. Agregar un juego
ptrack add item "Metroid Prime" \
  -c "Nintendo Switch" \
  -t game \
  --platform "Switch"

# 3. Cambiar estado
ptrack status "Metroid Prime" --set playing

# 4. Registrar progreso con flags cortos
ptrack list games  # Ver ID
ptrack add progress -i 1 -t game \
  -m "Desbloqueé el Morph Ball" \
  -d "Exploré las Chozo Ruins"

# 5. Ver historial
ptrack log -i 1 -t game
```

### 📚 Libros

```bash
# 1. Crear categoría
ptrack add category "Fantasy" --type reading

# 2. Agregar un libro
ptrack add item "El Archivo de las Tormentas" \
  -c "Fantasy" \
  -t book \
  --author "Brandon Sanderson" \
  --pages 1187

# 3. Estado
ptrack status "El Archivo de las Tormentas" --set reading

# 4. Progreso
ptrack add progress -i 1 -t book \
  -m "Capítulo 25: La decisión de Dalinar" \
  -d "Página 567. Dalinar toma una decisión importante"

# 5. Ver historial
ptrack log -t book -i 1
```

### 📺 Series

```bash
# 1. Crear categoría
ptrack add category "Netflix" --type watching

# 2. Agregar serie
ptrack add item "Breaking Bad" \
  -c "Netflix" \
  -t series \
  --episodes 62

# 3. Estado
ptrack st "Breaking Bad" -s watching  # usando alias corto

# 4. Trackear episodios
ptrack add p "Breaking Bad" \
  -m "S01E01: Pilot" \
  -d "Impresionante inicio"  # usando alias corto
```

### 📖 Manga

```bash
# 1. Crear categoría
ptrack add category "Manga Shonen" --type manga

# 2. Agregar manga
ptrack add item "Gachiakuta" \
  -c "Manga Shonen" \
  -t manga \
  --volumes 10 \
  --chapters 50

# 3. Estado
ptrack status "Gachiakuta" --set reading

# 4. Progreso
ptrack add progress -i 1 -t manga \
  -m "Capítulo 20: Batalla épica" \
  -d "Increíble desarrollo del personaje"
```

---

## 📋 Comandos Disponibles

### Gestión de Categorías

```bash
# Agregar categoría
ptrack add category <nombre> --type <tipo>
ptrack add cat <nombre> -t <tipo>    # alias corto

# Tipos disponibles:
# - gaming   (consolas, plataforas de juegos)
# - anime    (servicios de streaming, estudios)
# - reading  (géneros literarios)
# - watching (plataformas de video)
# - manga    (géneros de manga)

# Listar categorías
ptrack list categories
ptrack list categories --type anime  # filtrar por tipo
```

### Gestión de Items

```bash
# Agregar item
ptrack add item <título> -c <categoría> -t <tipo> [opciones]
ptrack add i <título> -c <categoría> -t <tipo>  # alias corto

# Tipos de items:
# - game     (videojuegos)
# - anime    (series anime)
# - book     (libros)
# - movie    (películas)
# - series   (series de TV)
# - manga    (manga japonés)

# Campos específicos por tipo:
# Anime:   --studio, --episodes, --season, --year
# Books:   --author, --pages, --isbn
# Games:   --platform, --release-year
# Movies:  --director, --duration
# Series:  --director, --episodes
# Manga:   --volumes, --chapters

# Listar items
ptrack list items
ptrack list items --type anime       # filtrar por tipo
ptrack list items --status watching  # filtrar por estado

# Listar por tipo específico
ptrack list anime
ptrack list books
ptrack list games
ptrack list movies
ptrack list series
ptrack list manga

# Listar todo
ptrack list --all
ptrack ls --all
```

### Estados y Progreso

```bash
# Ver estado actual
ptrack status <item>

# Cambiar estado
ptrack status <item> --set <estado>
ptrack st <item> -s <estado>   # alias corto

# Estados disponibles:
# Universal:
#   - backlog      (pendiente)
#   - in-progress  (en progreso)
#   - completed    (completado)
#   - abandoned    (abandonado)
#
# Aliases por tipo:
#   - playing      (games → in-progress)
#   - reading      (books/manga → in-progress)
#   - watching     (anime/movies/series → in-progress)

# Agregar progreso (usando ID y tipo - recomendado)
ptrack add progress --id <id> --type <tipo> -m "mensaje"
ptrack add progress -i <id> -t <tipo> -m "mensaje" -d "detalles"
ptrack add p -i <id> -t <tipo> -m "mensaje"  # ultra corto

# Agregar progreso (usando título)
ptrack add progress <item> -m "mensaje"
ptrack add progress <item> -m "mensaje" -d "detalles"

# Ver historial (usando ID y tipo)
ptrack log --id <id> --type <tipo>
ptrack log -i <id> -t <tipo>  # flags cortos
ptrack h -i <id> -t <tipo>    # alias corto

# Ver historial (usando título)
ptrack log <item>
ptrack h <item>
```

### Editar y Eliminar

```bash
# Editar un item (por título)
ptrack edit item "Fire Force" --studio "David Production"
ptrack edit item "Fire Force" --new-title "Enen no Shouboutai"
ptrack edit item "Fire Force" --category "Netflix Anime"

# Editar un item (por ID y tipo)
ptrack edit item --id 3 --type anime --episodes 48 --season 2
ptrack edit item -i 3 -t anime --studio "Nuevo Estudio"

# Cambiar tipo de item (con advertencia)
ptrack edit item --id 3 --type anime --new-type series

# Flags de edición disponibles (varía según el tipo):
# Todos los items: --new-title, --category
# Anime:           --studio, --episodes, --season, --year
# Libros:          --author, --pages, --isbn
# Juegos:          --platform, --release-year
# Películas:       --director, --duration
# Series:          --director, --episodes
# Manga:           --volumes, --chapters

# Eliminar un item (por título)
ptrack delete item "Nombre del Juego"
ptrack rm item "Nombre del Juego"  # alias corto

# Eliminar un item (por ID y tipo)
ptrack delete item --id 3 --type game
ptrack del item -i 3 -t game  # alias corto

# Eliminar una categoría (debe estar vacía)
ptrack delete category "Categoría Vieja"
ptrack rm cat "Categoría Vieja"  # alias corto

# Eliminar una entrada de progreso
ptrack delete progress <progress-id>

# Saltar confirmación con --force
ptrack delete item "Nombre del Juego" --force
ptrack delete item "Nombre del Juego" -f  # alias corto

# Previsualizar cambios con --dry-run (funciona con edit, delete, status)
ptrack edit item --id 3 -t anime --episodes 48 --dry-run
ptrack delete item "Nombre del Juego" --dry-run
ptrack status "Nombre del Juego" --set completed --dry-run
```

### Comandos Legacy (Retrocompatibles)

```bash
# Estos comandos siguen funcionando para retrocompatibilidad:
ptrack add console "Nintendo Switch"
ptrack add game "Zelda" --console "Nintendo Switch"
ptrack list consoles
ptrack list games
```

---

## ⚡ Flags Cortos (Shortcuts)

```bash
# Comandos
add      → (no hay alias corto)
list     → ls, l
status   → st, s
log      → h, history
edit     → (no hay alias corto)
delete   → rm, del, remove

# Subcomandos
category → cat, c
item     → i
progress → p, commit

# Flags
--id       → -i
--type     → -t
--message  → -m
--details  → -d
--category → -c
--set      → -s
--force    → -f
--dry-run  → (no hay alias corto)

# Ejemplos ultra-cortos
ptrack add cat "PS5" -t gaming
ptrack add i "Zelda" -c "PS5" -t game
ptrack st "Zelda" -s playing
ptrack add p -i 1 -t game -m "Boss defeated"
ptrack h -i 1 -t game
```

---

## 💾 Almacenamiento de Datos

### Ubicación predeterminada

```
~/.progresstrack/data.json
```

### Ubicación personalizada

Puedes configurar una ubicación personalizada usando la variable de entorno:

```bash
# En tu .bashrc, .zshrc, o similar:
export PROGRESSTRACK_DB="/ruta/personalizada"

# O usar directamente:
PROGRESSTRACK_DB=/ruta/personalizada ptrack list --all
```

### Estructura del archivo

```json
{
  "categories": [...],
  "items": [...],
  "progresses": [...]
}
```

---

## 🆔 Sistema de IDs

ProgressTrack usa IDs únicos **por tipo**:
- Anime #1, #2, #3...
- Books #1, #2, #3...
- Games #1, #2, #3...

Esto facilita referenciar items sin escribir títulos completos:

```bash
# Ver qué ID tiene cada item
ptrack list anime    # muestra [1], [2], etc.
ptrack list books    # muestra [1], [2], etc.

# Usar el ID para agregar progreso
ptrack add progress -i 1 -t anime -m "Episodio nuevo"
ptrack add progress -i 1 -t book -m "Capítulo nuevo"

# Ambos son ID #1, pero de diferentes tipos
```

---

## 🎨 Ejemplos de Salida

### Listar Anime

```
🎌 Your Anime

════════════════════════════════════════════════════════════════════════════════

[1]   Gachiakuta Crunchyroll Bones 2/12 eps
[2]   Demon Slayer Netflix Anime ufotable 26 eps

════════════════════════════════════════════════════════════════════════════════
  Total: 2 anime
```

### Ver Progreso

```
󰄉  Progress Log

════════════════════════════════════════════════════════════════════════════════

   Gachiakuta
  Status:  watching

────────────────────────────────────────────────────────────────────────────────

   2025-12-23 13:50:47
  Episodio 4: Revel en casa y consiguió arreglarla
────────────────────────────────────────────────────────────────────────────────

   2025-12-23 12:34:26
  Capitulo 3: Comienza bueno, pelea épica
────────────────────────────────────────────────────────────────────────────────

  Total entries: 2
```

### Listar Todo

```
🌟 All Your Content

════════════════════════════════════════════════════════════════════════════════

🎌 Anime (2)
────────────────────────────────────────────────────────────────────────────────
  [1]   Gachiakuta                          📂 Crunchyroll
  [2]   Demon Slayer                        📂 Netflix Anime

🎮 Games (4)
────────────────────────────────────────────────────────────────────────────────
  [1]   Metroid Prime                       📂 Nintendo Switch
  [2] 󰃰  God of War Ragnarök                 📂 PlayStation 5
  [3] 󰃰  Starfield                           📂 Xbox Series X

📚 Books (1)
────────────────────────────────────────────────────────────────────────────────
  [1]   El Archivo de las Tormentas         📂 Fantasy

════════════════════════════════════════════════════════════════════════════════

  📊 Total: 7 item(s)
```

---

## 🛠️ Requisitos

- Go 1.21 o superior
- Terminal con soporte para:
  - Colores ANSI
  - Nerd Fonts (para mejores iconos, opcional)

### Instalación de Nerd Fonts (Opcional)

Para ver todos los iconos correctamente, instala una Nerd Font en tu terminal:

1. Descarga una fuente de [Nerd Fonts](https://www.nerdfonts.com/)
2. Instálala en tu sistema
3. Configura tu terminal para usarla

Fuentes recomendadas:
- FiraCode Nerd Font
- JetBrains Mono Nerd Font
- Hack Nerd Font

---

## 📄 Licencia

MIT License - ve el archivo [LICENSE](LICENSE) para más detalles.

## 👤 Autor

**abravon**

- GitHub: [@abravon](https://github.com/abravon)

---

¿Disfrutas ProgressTrack? Dale una ⭐ al repo!
