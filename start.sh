#!/bin/bash

echo "========================================"
echo "  Uploader - Pastebin Application"
echo "========================================"
echo "Starting server..."

# Check if .env file exists
if [ ! -f .env ]; then
    echo ""
    echo "WARNING: .env file not found!"
    echo "Please copy .env.example to .env and configure it."
    echo ""
    read -p "Press Enter to exit..."
    exit 1
fi

echo "Check .env file for configuration"

# Build and run
go build -o uploader || exit 1
./uploader

