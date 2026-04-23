#!/bin/bash
# setup.sh - Automated setup script for Golang API Project

set -e

echo "╔═════════════════════════════════════════════════════════════╗"
echo "║     Golang API Project - Automated Setup Script             ║"
echo "╚═════════════════════════════════════════════════════════════╝"
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check Go installation
echo -e "${BLUE}Checking Go installation...${NC}"
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go is not installed. Please install Go 1.21+${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Go installed: $(go version)${NC}"
echo ""

# Download dependencies
echo -e "${BLUE}Downloading dependencies...${NC}"
go mod download
echo -e "${GREEN}✓ Dependencies downloaded${NC}"
echo ""

# Copy env file
if [ ! -f ".env" ]; then
    echo -e "${BLUE}Creating .env file...${NC}"
    cp .env.example .env
    echo -e "${GREEN}✓ .env file created. Please update with your database credentials.${NC}"
else
    echo -e "${GREEN}✓ .env file already exists${NC}"
fi
echo ""

# Run go mod tidy
echo -e "${BLUE}Tidying dependencies...${NC}"
go mod tidy
echo -e "${GREEN}✓ Dependencies tidied${NC}"
echo ""

# Build application
echo -e "${BLUE}Building application...${NC}"
go build -o golang-api cmd/main.go
echo -e "${GREEN}✓ Application built successfully${NC}"
echo ""

echo "╔═════════════════════════════════════════════════════════════╗"
echo "║     Setup Complete! ✅                                      ║"
echo "╚═════════════════════════════════════════════════════════════╝"
echo ""
echo "Next steps:"
echo "1. Update .env with your database credentials"
echo "2. Create the database:"
echo "   - MySQL: mysql -u root -p < database/schema.sql"
echo "   - PostgreSQL: psql -U postgres -f database/schema_postgres.sql"
echo "3. Run: go run cmd/main.go"
echo ""
echo "API will be available at: http://localhost:8080"
echo ""
