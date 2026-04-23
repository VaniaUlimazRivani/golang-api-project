@echo off
REM setup.bat - Automated setup script for Golang API Project (Windows)

echo.
echo ╔═════════════════════════════════════════════════════════════╗
echo ║     Golang API Project - Automated Setup Script (Windows)   ║
echo ╚═════════════════════════════════════════════════════════════╝
echo.

REM Check Go installation
echo Checking Go installation...
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo ❌ Go is not installed. Please install Go 1.21+
    exit /b 1
)
echo ✓ Go installed
echo.

REM Download dependencies
echo Downloading dependencies...
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo ❌ Failed to download dependencies
    exit /b 1
)
echo ✓ Dependencies downloaded
echo.

REM Copy env file
if not exist ".env" (
    echo Creating .env file...
    copy .env.example .env
    echo ✓ .env file created. Please update with your database credentials.
) else (
    echo ✓ .env file already exists
)
echo.

REM Tidy dependencies
echo Tidying dependencies...
go mod tidy
if %ERRORLEVEL% NEQ 0 (
    echo ❌ Failed to tidy dependencies
    exit /b 1
)
echo ✓ Dependencies tidied
echo.

REM Build application
echo Building application...
go build -o golang-api.exe cmd/main.go
if %ERRORLEVEL% NEQ 0 (
    echo ❌ Failed to build application
    exit /b 1
)
echo ✓ Application built successfully
echo.

echo ╔═════════════════════════════════════════════════════════════╗
echo ║     Setup Complete! ✅                                      ║
echo ╚═════════════════════════════════════════════════════════════╝
echo.
echo Next steps:
echo 1. Update .env with your database credentials
echo 2. Create the database:
echo    - MySQL: mysql -u root -p less than database\schema.sql
echo    - PostgreSQL: psql -U postgres -f database\schema_postgres.sql
echo 3. Run: go run cmd\main.go
echo.
echo API will be available at: http://localhost:8080
echo.
