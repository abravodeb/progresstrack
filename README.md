# 🎯 ProgressTrack

> 📖 **[Español](./README_es.md)** | **English**

**ProgressTrack** is a modern, colorful CLI application that lets you track your progress across any type of content: video games, anime, books, movies, TV series, and manga. Keep a complete history of your progress, organize your backlog, and never forget where you left off on that series or book.

## ✨ Features

### Core Features
- 🎮 **Multi-type support**: Track games, anime, books, movies, TV series, and manga
- 📂 **Flexible categories**: Organize by console, streaming platform, genre, etc.
- 🎯 **Progress tracking**: Record your progress like Git commits
- 📊 **Smart statuses**: Automatically uses "playing", "watching", "reading" based on type
- 📚 **Complete history**: Review all your progress with the `log` command
- 🔍 **Unique IDs per type**: Easily differentiate between anime #1, book #1, game #1
- 💾 **Configurable storage**: Customizable location via environment variable

### UI & Interface
- 🖥️ **Interactive TUI**: Beautiful terminal UI for browsing and managing your content
- 🎨 **Colorful interface with Nerd Fonts**: Type-specific colors and icons
- 🔍 **Powerful search**: Local filtering and global search across all items
- ⚡ **Keyboard shortcuts**: Fast navigation with vim-style keys (j/k, /)
- 🎭 **Smart icons**: Clear visualization with specific icons for each type and status

### CLI Features
- ⚡ **Short commands**: Aliases and short flags for less typing (-i, -t, -m, -d)
- ✏️ **Edit items**: Modify any field without losing progress history
- 🗑️ **Safe deletion**: Delete items and categories with confirmation
- 🔬 **Dry-run mode**: Preview changes before applying them (--dry-run)
- 📝 **Batch operations**: Manage multiple items efficiently

## 🚀 Installation

### Method 1: Automatic Installation Script (Recommended)

```bash
# Clone the repository
git clone https://github.com/abravon/progresstrack.git
cd progresstrack

# Run the interactive installer
./install.sh
```

The script will ask you:
1. **Global installation** (requires sudo) → `/usr/local/bin/ptrack`
2. **User installation** (no sudo) → `~/.local/bin/ptrack`
3. **Just compile** (don't install)

### Method 2: Using Makefile

```bash
# See all options
make help

# Compile the binary
make build

# Install globally (requires sudo)
make install

# Install for current user (no sudo)
make install-user

# Uninstall
make uninstall        # global installation
make uninstall-user   # user installation
```

### Method 3: Manual

```bash
# Clone the repository
git clone https://github.com/abravon/progresstrack.git
cd progresstrack

# Compile
go build -o ptrack ./cmd/ptrack

# Install manually
sudo mv ptrack /usr/local/bin/  # global
# Or
mkdir -p ~/.local/bin && mv ptrack ~/.local/bin/  # user
```

### Configure PATH (if installed in ~/.local/bin)

Add this line to your `~/.bashrc`, `~/.zshrc`, or equivalent:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Then reload your shell:

```bash
source ~/.bashrc  # or source ~/.zshrc
```

## 🎨 Colorful Interface

ProgressTrack includes a beautiful interface with:
- **Colors by type**: Anime (Pink), Books (Green), Games (Blue), Movies (Yellow), Series (Purple), Manga (Red)
- **Nerd Font icons**:
  - Status:  playing,  watching,  reading, 󰃰 backlog,  completed,  abandoned
  - Types:  games,  anime,  books, 󰿎 movies, 󰃽 series,  manga
- **Visual separators**: ═ for main sections, ─ for subsections
- **Highlighted IDs**: In pink/bold for easy identification

---

## 🖥️ Interactive TUI (Terminal User Interface)

Launch the interactive UI with:

```bash
ptrack ui
```

### Navigation & Features

The TUI provides a beautiful, keyboard-driven interface for managing all your content:

**Dashboard Screen**
- View summary of all content types with counts
- Press number keys (1-6) to view each type
- Press `C` to view all categories
- Press `/` to start **global search** across all items
- Press `N` to create a new item
- Press `Q` to quit

**Type List Screens** (Anime, Games, Books, etc.)
- Browse all items of a specific type
- Press `/` to **filter current list** (search as you type)
- Press `N` to create a new item
- Press `↑/↓` or `j/k` to navigate
- Press `Enter` to view item details
- Press `ESC` to return to dashboard

**Item Detail Screen**
- View complete item information and progress history
- Press `P` to add progress entry
- Press `S` to change status
- Press `E` to edit item fields
- Press `D` to delete item (with confirmation)
- Press `ESC` to return to list

**Categories Screen**
- View all categories grouped by type
- Press `N` to create a new category
- Press `↑/↓` or `j/k` to navigate
- Press `Enter` to view category details
- Press `ESC` to return to dashboard

**Category Detail Screen**
- View all items in a specific category
- Press `/` to **filter items** in this category
- Press `N` to create a new item (category pre-filled)
- Press `↑/↓` or `j/k` to navigate
- Press `Enter` to view item details
- Press `ESC` to return to categories list

### Search Modes

**Local Search** (Type Lists & Category Details)
- Press `/` to activate
- Type to filter current view in real-time
- Case-insensitive matching on title, category, and type
- Press `ESC` to clear search

**Global Search** (From Dashboard)
- Press `/` from dashboard
- Search across ALL items of ALL types
- Results show type icon, status, and category
- Press `↑/↓` to navigate results
- Press `Enter` to view selected item
- Press `ESC` to return to dashboard

### Keyboard Shortcuts Summary

| Key | Action | Available From |
|-----|--------|----------------|
| `↑/↓` or `j/k` | Navigate lists | All list screens |
| `Enter` | Select/View | All list screens |
| `ESC` | Go back | All screens |
| `Q` | Quit | Dashboard |
| `1-6` | Jump to type | Dashboard |
| `C` | View categories | Dashboard |
| `/` | Search/Filter | Dashboard, lists, categories |
| `N` | Create new item/category | Dashboard, lists, categories |
| `P` | Add progress | Item detail |
| `S` | Change status | Item detail |
| `E` | Edit item | Item detail |
| `D` | Delete item | Item detail |

### Interactive Forms

**Add Item**: Two-step wizard
1. Select item type (game, anime, book, movie, series, manga)
2. Fill in details (title, category, type-specific fields)
- Navigate fields with `↑/↓`
- Edit field with `Enter`
- Save with `Ctrl+S`
- Cancel with `ESC`

**Edit Item**: Pre-populated form
- All fields show current values
- Modify only what you need
- Changes are highlighted
- Save with `Ctrl+S`

**Add Progress**: Quick entry form
- Message (required)
- Details (optional)
- Auto-timestamps each entry

---

## 📖 Usage Guide

### Basic workflow

1. **Create categories** (platforms, genres, streaming services)
2. **Add items** (games, anime, books, etc.) to your categories
3. **Change statuses** when you start, complete, or abandon
4. **Record progress** like Git commits using the item ID

---

## 🎮 Examples by Type

### 🎌 Anime

```bash
# 1. Create anime category
ptrack add category "Crunchyroll" --type anime
ptrack add category "Netflix Anime" --type anime

# 2. Add an anime
ptrack add item "Demon Slayer" \
  -c "Netflix Anime" \
  -t anime \
  --studio "ufotable" \
  --episodes 26 \
  --year 2019 \
  --season 1

# 3. Change status to "watching"
ptrack status "Demon Slayer" --set watching

# 4. Record progress (using ID and type)
ptrack list anime  # View item ID
ptrack add progress --id 1 --type anime \
  -m "Episode 19: Hinokami Kagura" \
  -d "Tanjiro awakens his father's technique. Amazing animation!"

# You can also use the title directly
ptrack add progress "Demon Slayer" \
  -m "Episode 20: Battle continues"

# 5. View history (with short flags)
ptrack log -t anime -i 1
ptrack log "Demon Slayer"  # or by title
```

### 🎮 Video Games

```bash
# 1. Create category
ptrack add category "Nintendo Switch" --type gaming
ptrack add category "PlayStation 5" --type gaming

# 2. Add a game
ptrack add item "Metroid Prime" \
  -c "Nintendo Switch" \
  -t game \
  --platform "Switch"

# 3. Change status
ptrack status "Metroid Prime" --set playing

# 4. Record progress with short flags
ptrack list games  # View ID
ptrack add progress -i 1 -t game \
  -m "Unlocked the Morph Ball" \
  -d "Explored the Chozo Ruins"

# 5. View history
ptrack log -i 1 -t game
```

### 📚 Books

```bash
# 1. Create category
ptrack add category "Fantasy" --type reading

# 2. Add a book
ptrack add item "The Way of Kings" \
  -c "Fantasy" \
  -t book \
  --author "Brandon Sanderson" \
  --pages 1007

# 3. Status
ptrack status "The Way of Kings" --set reading

# 4. Progress
ptrack add progress -i 1 -t book \
  -m "Chapter 25: Dalinar's decision" \
  -d "Page 567. Dalinar makes an important decision"

# 5. View history
ptrack log -t book -i 1
```

### 📺 TV Series

```bash
# 1. Create category
ptrack add category "Netflix" --type watching

# 2. Add series
ptrack add item "Breaking Bad" \
  -c "Netflix" \
  -t series \
  --episodes 62

# 3. Status
ptrack st "Breaking Bad" -s watching  # using short alias

# 4. Track episodes
ptrack add p "Breaking Bad" \
  -m "S01E01: Pilot" \
  -d "Amazing start"  # using short alias
```

### 📖 Manga

```bash
# 1. Create category
ptrack add category "Shonen Manga" --type manga

# 2. Add manga
ptrack add item "One Piece" \
  -c "Shonen Manga" \
  -t manga \
  --volumes 105 \
  --chapters 1100

# 3. Status
ptrack status "One Piece" --set reading

# 4. Progress
ptrack add progress -i 1 -t manga \
  -m "Chapter 20: Epic battle" \
  -d "Amazing character development"
```

---

## 📋 Available Commands

### Category Management

```bash
# Add category
ptrack add category <name> --type <type>
ptrack add cat <name> -t <type>    # short alias

# Available types:
# - gaming   (consoles, gaming platforms)
# - anime    (streaming services, studios)
# - reading  (literary genres)
# - watching (video platforms)
# - manga    (manga genres)

# List categories
ptrack list categories
ptrack list categories --type anime  # filter by type
```

### Item Management

```bash
# Add item
ptrack add item <title> -c <category> -t <type> [options]
ptrack add i <title> -c <category> -t <type>  # short alias

# Item types:
# - game     (video games)
# - anime    (anime series)
# - book     (books)
# - movie    (movies)
# - series   (TV series)
# - manga    (Japanese manga)

# Type-specific fields:
# Anime:   --studio, --episodes, --season, --year
# Books:   --author, --pages, --isbn
# Games:   --platform, --release-year
# Movies:  --director, --duration
# Series:  --director, --episodes
# Manga:   --volumes, --chapters

# List items
ptrack list items
ptrack list items --type anime       # filter by type
ptrack list items --status watching  # filter by status

# List by specific type
ptrack list anime
ptrack list books
ptrack list games
ptrack list movies
ptrack list series
ptrack list manga

# List everything
ptrack list --all
ptrack ls --all
```

### Status and Progress

```bash
# View current status
ptrack status <item>

# Change status
ptrack status <item> --set <status>
ptrack st <item> -s <status>   # short alias

# Available statuses:
# Universal:
#   - backlog      (pending)
#   - in-progress  (in progress)
#   - completed    (completed)
#   - abandoned    (abandoned)
#
# Type aliases:
#   - playing      (games → in-progress)
#   - reading      (books/manga → in-progress)
#   - watching     (anime/movies/series → in-progress)

# Add progress (using ID and type - recommended)
ptrack add progress --id <id> --type <type> -m "message"
ptrack add progress -i <id> -t <type> -m "message" -d "details"
ptrack add p -i <id> -t <type> -m "message"  # ultra short

# Add progress (using title)
ptrack add progress <item> -m "message"
ptrack add progress <item> -m "message" -d "details"

# View history (using ID and type)
ptrack log --id <id> --type <type>
ptrack log -i <id> -t <type>  # short flags
ptrack h -i <id> -t <type>    # short alias

# View history (using title)
ptrack log <item>
ptrack h <item>
```

### Edit and Delete

```bash
# Edit an item (by title)
ptrack edit item "Fire Force" --studio "David Production"
ptrack edit item "Fire Force" --new-title "Enen no Shouboutai"
ptrack edit item "Fire Force" --category "Netflix Anime"

# Edit an item (by ID and type)
ptrack edit item --id 3 --type anime --episodes 48 --season 2
ptrack edit item -i 3 -t anime --studio "New Studio"

# Change item type (with warning)
ptrack edit item --id 3 --type anime --new-type series

# Available edit flags (varies by type):
# All items:    --new-title, --category
# Anime:        --studio, --episodes, --season, --year
# Books:        --author, --pages, --isbn
# Games:        --platform, --release-year
# Movies:       --director, --duration
# Series:       --director, --episodes
# Manga:        --volumes, --chapters

# Delete an item (by title)
ptrack delete item "Game Title"
ptrack rm item "Game Title"  # short alias

# Delete an item (by ID and type)
ptrack delete item --id 3 --type game
ptrack del item -i 3 -t game  # short alias

# Delete a category (must be empty)
ptrack delete category "Old Category"
ptrack rm cat "Old Category"  # short alias

# Delete a progress entry
ptrack delete progress <progress-id>

# Skip confirmation with --force
ptrack delete item "Game Title" --force
ptrack delete item "Game Title" -f  # short alias

# Preview changes with --dry-run (works with edit, delete, status)
ptrack edit item --id 3 -t anime --episodes 48 --dry-run
ptrack delete item "Game Title" --dry-run
ptrack status "Game Title" --set completed --dry-run
```

### Legacy Commands (Backwards Compatible)

```bash
# These commands still work for backwards compatibility:
ptrack add console "Nintendo Switch"
ptrack add game "Zelda" --console "Nintendo Switch"
ptrack list consoles
ptrack list games
```

---

## ⚡ Short Flags (Shortcuts)

```bash
# Commands
add      → (no short alias)
list     → ls, l
status   → st, s
log      → h, history
edit     → (no short alias)
delete   → rm, del, remove

# Subcommands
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
--dry-run  → (no short alias)

# Ultra-short examples
ptrack add cat "PS5" -t gaming
ptrack add i "Zelda" -c "PS5" -t game
ptrack st "Zelda" -s playing
ptrack add p -i 1 -t game -m "Boss defeated"
ptrack h -i 1 -t game
```

---

## 💾 Data Storage

### Default location

```
~/.progresstrack/data.json
```

### Custom location

You can configure a custom location using an environment variable:

```bash
# In your .bashrc, .zshrc, or similar:
export PROGRESSTRACK_DB="/custom/path"

# Or use directly:
PROGRESSTRACK_DB=/custom/path ptrack list --all
```

### File structure

```json
{
  "categories": [...],
  "items": [...],
  "progresses": [...]
}
```

---

## 🆔 ID System

ProgressTrack uses unique IDs **per type**:
- Anime #1, #2, #3...
- Books #1, #2, #3...
- Games #1, #2, #3...

This makes it easy to reference items without typing full titles:

```bash
# See what ID each item has
ptrack list anime    # shows [1], [2], etc.
ptrack list books    # shows [1], [2], etc.

# Use the ID to add progress
ptrack add progress -i 1 -t anime -m "New episode"
ptrack add progress -i 1 -t book -m "New chapter"

# Both are ID #1, but of different types
```

---

## 🎨 Output Examples

### List Anime

```
🎌 Your Anime

════════════════════════════════════════════════════════════════════════════════

[1]   Gachiakuta Crunchyroll Bones 2/12 eps
[2]   Demon Slayer Netflix Anime ufotable 26 eps

════════════════════════════════════════════════════════════════════════════════
  Total: 2 anime
```

### View Progress

```
󰄉  Progress Log

════════════════════════════════════════════════════════════════════════════════

   Gachiakuta
  Status:  watching

────────────────────────────────────────────────────────────────────────────────

   2025-12-23 13:50:47
  Episode 4: Revel returns home and manages to fix it
────────────────────────────────────────────────────────────────────────────────

   2025-12-23 12:34:26
  Chapter 3: Starting great, epic fight
────────────────────────────────────────────────────────────────────────────────

  Total entries: 2
```

### List Everything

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
  [1]   The Way of Kings                    📂 Fantasy

════════════════════════════════════════════════════════════════════════════════

  📊 Total: 7 item(s)
```

---

## 🛠️ Requirements

- Go 1.21 or higher
- Terminal with support for:
  - ANSI colors
  - Nerd Fonts (for better icons, optional)

### Installing Nerd Fonts (Optional)

To see all icons correctly, install a Nerd Font in your terminal:

1. Download a font from [Nerd Fonts](https://www.nerdfonts.com/)
2. Install it on your system
3. Configure your terminal to use it

Recommended fonts:
- FiraCode Nerd Font
- JetBrains Mono Nerd Font
- Hack Nerd Font

---

## 📄 License

MIT License - see the [LICENSE](LICENSE) file for details.

## 👤 Author

**abravon**

- GitHub: [@abravon](https://github.com/abravon)

---

Enjoying ProgressTrack? Give the repo a ⭐!
