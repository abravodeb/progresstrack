#!/bin/bash

# ProgressTrack Installation Script
# This script builds and installs ptrack to your system

set -e

BINARY_NAME="ptrack"
INSTALL_PATH="/usr/local/bin"
USER_INSTALL_PATH="$HOME/.local/bin"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}🎯 ProgressTrack Installation${NC}"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Error: Go is not installed${NC}"
    echo "Please install Go 1.21 or higher from https://golang.org/dl/"
    exit 1
fi

echo -e "${GREEN}✓${NC} Go is installed: $(go version)"

# Build the binary
echo ""
echo -e "${BLUE}🔨 Building ${BINARY_NAME}...${NC}"
go build -o "$BINARY_NAME" ./cmd/ptrack

if [ ! -f "$BINARY_NAME" ]; then
    echo -e "${RED}❌ Build failed${NC}"
    exit 1
fi

echo -e "${GREEN}✓${NC} Build successful!"

# Ask for installation preference
echo ""
echo "Choose installation option:"
echo "  1) System-wide installation (requires sudo) → ${INSTALL_PATH}"
echo "  2) User installation (no sudo) → ${USER_INSTALL_PATH}"
echo "  3) Skip installation (just build)"
echo ""
read -p "Enter option [1-3]: " choice

case $choice in
    1)
        echo ""
        echo -e "${BLUE}📦 Installing to ${INSTALL_PATH}...${NC}"
        sudo cp "$BINARY_NAME" "$INSTALL_PATH/"
        sudo chmod +x "$INSTALL_PATH/$BINARY_NAME"
        echo -e "${GREEN}✅ Installed successfully!${NC}"
        echo ""
        echo -e "You can now use '${GREEN}${BINARY_NAME}${NC}' from anywhere."
        ;;
    2)
        echo ""
        echo -e "${BLUE}📦 Installing to ${USER_INSTALL_PATH}...${NC}"
        mkdir -p "$USER_INSTALL_PATH"
        cp "$BINARY_NAME" "$USER_INSTALL_PATH/"
        chmod +x "$USER_INSTALL_PATH/$BINARY_NAME"
        echo -e "${GREEN}✅ Installed successfully!${NC}"
        echo ""

        # Check if ~/.local/bin is in PATH
        if [[ ":$PATH:" != *":$USER_INSTALL_PATH:"* ]]; then
            echo -e "${YELLOW}⚠️  Warning: ${USER_INSTALL_PATH} is not in your PATH${NC}"
            echo ""
            echo "Add this line to your ~/.bashrc, ~/.zshrc, or equivalent:"
            echo ""
            echo -e "  ${BLUE}export PATH=\"\$HOME/.local/bin:\$PATH\"${NC}"
            echo ""
            echo "Then reload your shell:"
            echo -e "  ${BLUE}source ~/.bashrc${NC}  # or source ~/.zshrc"
        else
            echo -e "You can now use '${GREEN}${BINARY_NAME}${NC}' from anywhere."
        fi
        ;;
    3)
        echo ""
        echo -e "${GREEN}✓${NC} Build complete. Binary: ./${BINARY_NAME}"
        echo ""
        echo "To run locally:"
        echo -e "  ${BLUE}./${BINARY_NAME}${NC}"
        echo ""
        echo "To install later:"
        echo -e "  ${BLUE}make install${NC}       # system-wide (requires sudo)"
        echo -e "  ${BLUE}make install-user${NC}  # user installation"
        exit 0
        ;;
    *)
        echo -e "${RED}Invalid option${NC}"
        exit 1
        ;;
esac

# Show database configuration info
echo ""
echo -e "${BLUE}📂 Database Configuration:${NC}"
echo ""
echo "  Default location: ~/.progresstrack/data.json"
echo ""
echo "  To use a custom location, set the environment variable:"
echo -e "    ${BLUE}export PROGRESSTRACK_DB=\"/path/to/your/database\"${NC}"
echo ""
echo "  Add to ~/.bashrc or ~/.zshrc to make it persistent:"
echo -e "    ${BLUE}export PROGRESSTRACK_DB=\"/path/to/your/database\"${NC}"
echo ""

# Show quick start
echo -e "${BLUE}🚀 Quick Start:${NC}"
echo ""
echo "  1. List all commands:"
echo -e "     ${BLUE}${BINARY_NAME} --help${NC}"
echo ""
echo "  2. Add a category:"
echo -e "     ${BLUE}${BINARY_NAME} add category \"Netflix Anime\" --type anime${NC}"
echo ""
echo "  3. Add an item:"
echo -e "     ${BLUE}${BINARY_NAME} add item \"Demon Slayer\" -c \"Netflix Anime\" -t anime${NC}"
echo ""
echo "  4. View all content:"
echo -e "     ${BLUE}${BINARY_NAME} list --all${NC}"
echo ""
echo -e "${GREEN}✨ Installation complete! Enjoy ProgressTrack!${NC}"
echo ""
