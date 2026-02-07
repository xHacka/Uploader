@echo off
echo ========================================
echo   Uploader - Pastebin Application
echo ========================================
echo.

REM Check if .env exists
if not exist .env (
    echo WARNING: .env file not found!
    echo Please copy .env.example to .env and configure it.
    echo Example: copy .env.example .env
    echo.
    pause
    exit /b 1
)

echo Starting server...
echo Check .env file for configuration
echo.

go run main.go

pause

