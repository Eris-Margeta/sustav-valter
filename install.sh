#!/bin/bash

# Prekini izvršavanje ako bilo koja naredba ne uspije
set -e

BINARY_NAME="valter"
SOURCE_PATH="./cmd/valter"
INSTALL_DIR="/usr/local/bin"

# Boje za ispis (da bude u stilu)
GREEN='\033[0;32m'
CYAN='\033[0;36m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${CYAN}>> POKREĆEM PROTOKOL IZGRADNJE SUSTAVA VALTER...${NC}"

# 1. Build
echo -e "🔨 Kompajliranje izvornog koda (Go 1.25)..."
if go build -o "$BINARY_NAME" "$SOURCE_PATH"; then
  echo -e "${GREEN}✓ Kompajliranje uspješno.${NC}"
else
  echo -e "${RED}✗ Greška pri kompajliranju. Prekidam proces.${NC}"
  exit 1
fi

# 2. Install
echo -e "📦 Instalacija na sistemsku putanju ($INSTALL_DIR)..."
echo -e "${CYAN}>> Potrebne su administratorske ovlasti za pristup sistemskom sektoru.${NC}"

if sudo mv "$BINARY_NAME" "$INSTALL_DIR/"; then
  echo -e "${GREEN}✓ Binarna datoteka premještena.${NC}"
else
  echo -e "${RED}✗ Greška pri premještanju datoteke.${NC}"
  exit 1
fi

# 3. Finalizacija
echo -e "--------------------------------------------------"
echo -e "${GREEN}✅ SUSTAV VALTER JE USPJEŠNO INSTALIRAN.${NC}"
echo -e "   Verzija: 1.0.0-ALPHA"
echo -e "   Lokacija: $INSTALL_DIR/$BINARY_NAME"
echo -e "   Komanda: 'valter'"
echo -e "--------------------------------------------------"
