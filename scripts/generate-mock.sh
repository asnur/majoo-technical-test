#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Generate Mock Script for Majoo Technical Test ===${NC}"

# Create mocks directory if it doesn't exist
MOCK_DIR="internal"
if [ ! -d "$MOCK_DIR" ]; then
    echo -e "${YELLOW}Creating mocks directory...${NC}"
    mkdir -p "$MOCK_DIR/usecase"
fi

# Create usecase mock directories
mkdir -p "$MOCK_DIR/usecase/articles/mock"
mkdir -p "$MOCK_DIR/usecase/users/mock"
mkdir -p "$MOCK_DIR/usecase/token/mock"
mkdir -p "$MOCK_DIR/usecase/shared/mock"

echo -e "${BLUE}Generating mocks for all usecases...${NC}"

# Generate mock for Articles Usecase
echo -e "${YELLOW}Generating Articles Usecase mock...${NC}"
mockgen -source=internal/usecase/articles/usecase.go -destination=internal/usecase/articles/mock/mock.go -package=mock

# Generate mock for Users Usecase
echo -e "${YELLOW}Generating Users Usecase mock...${NC}"
mockgen -source=internal/usecase/users/usecase.go -destination=internal/usecase/users/mock/mock.go -package=mock

# Generate mock for Token Usecase
echo -e "${YELLOW}Generating Token Usecase mock...${NC}"
mockgen -source=internal/usecase/token/usecase.go -destination=internal/usecase/token/mock/mock.go -package=mock

# Generate mock for Shared Usecase
echo -e "${YELLOW}Generating Shared Usecase mock...${NC}"
mockgen -source=internal/usecase/shared/usecase.go -destination=internal/usecase/shared/mock/mock.go -package=mock

# Additional mocks for outbound interfaces (repository & cache)
echo -e "${BLUE}Generating outbound interface mocks...${NC}"

# Create outbound mock directories
mkdir -p "$MOCK_DIR/outbound/repository/articles/mock"
mkdir -p "$MOCK_DIR/outbound/repository/users/mock"
mkdir -p "$MOCK_DIR/outbound/cache/articles/mock"
mkdir -p "$MOCK_DIR/outbound/cache/users/mock"
mkdir -p "$MOCK_DIR/outbound/mock"

# Generate repository mocks
echo -e "${YELLOW}Generating Repository mocks...${NC}"
mockgen -source=internal/outbound/repository/articles/repository.go -destination=internal/outbound/repository/articles/mock/mock.go -package=mock
mockgen -source=internal/outbound/repository/users/repository.go -destination=internal/outbound/repository/users/mock/mock.go -package=mock

# Generate cache mocks
echo -e "${YELLOW}Generating Cache mocks...${NC}"
mockgen -source=internal/outbound/cache/articles/cache.go -destination=internal/outbound/cache/articles/mock/mock.go -package=mock
mockgen -source=internal/outbound/cache/users/cache.go -destination=internal/outbound/cache/users/mock/mock.go -package=mock

# Generate main outbound interface mock
echo -e "${YELLOW}Generating main Outbound interface mock...${NC}"
mockgen -source=internal/outbound/di.go -destination=internal/outbound/mock/mock.go -package=mock

echo -e "${GREEN}✅ All mocks generated successfully!${NC}"
echo -e "${BLUE}Mock files structure:${NC}"
echo -e "  📁 ${GREEN}internal/${NC}"
echo -e "    📁 ${GREEN}usecase/${NC}"
echo -e "      📁 ${GREEN}articles/mock/${NC} - Articles usecase interface mock"
echo -e "      📁 ${GREEN}users/mock/${NC} - Users usecase interface mock"
echo -e "      📁 ${GREEN}token/mock/${NC} - Token usecase interface mock"
echo -e "      📁 ${GREEN}shared/mock/${NC} - Shared usecase interface mock"
echo -e "    📁 ${GREEN}outbound/${NC}"
echo -e "      📁 ${GREEN}repository/${NC}"
echo -e "        📁 ${GREEN}articles/mock/${NC} - Articles repository interface mock"
echo -e "        📁 ${GREEN}users/mock/${NC} - Users repository interface mock"
echo -e "      📁 ${GREEN}cache/${NC}"
echo -e "        📁 ${GREEN}articles/mock/${NC} - Articles cache interface mock"
echo -e "        📁 ${GREEN}users/mock/${NC} - Users cache interface mock"
echo -e "      📁 ${GREEN}mock/${NC} - Main outbound interface mock"

echo -e "${YELLOW}Usage in tests:${NC}"
echo -e "  import articlesMock \"your-project/internal/usecase/articles/mock\""
echo -e "  import usersMock \"your-project/internal/usecase/users/mock\""

echo -e "${YELLOW}Note: Make sure you have mockgen installed:${NC}"
echo -e "  go install github.com/golang/mock/mockgen@latest"

echo -e "${BLUE}=== Mock generation completed ===${NC}"
