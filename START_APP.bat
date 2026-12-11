@echo off
chcp 65001 >nul
title BulBaHunt 95 — Сервер агентства
color 1F

echo ========================================================
echo         BulBaHunt 95 — Рекрутерское Агентство
echo ========================================================
echo.

cd /d "%~dp0"

echo [*] Проверка контейнера базы данных (PostgreSQL 17)...
docker ps --filter "name=recruitment-agency-db-1" --filter "status=running" -q > "%temp%\db_check.tmp"
set /p DB_RUNNING=<"%temp%\db_check.tmp"
del "%temp%\db_check.tmp" 2>nul

if "%DB_RUNNING%"=="" (
    echo [*] База данных выключена. Запускаю через Docker...
    docker compose up -d db
    timeout /t 3 >nul
) else (
    echo [OK] База данных уже активна на порту 5433.
)

echo [*] Проверка бинарного файла app.exe...
if not exist "app.exe" (
    echo [*] Компиляция проекта...
    go build -ldflags="-s -w" -o app.exe ./cmd/server
)

echo [*] Запуск сервера BulBaHunt 95 на http://localhost:8080 ...
start "" http://localhost:8080

echo.
echo ========================================================
echo   Сервер запущен и работает: http://localhost:8080
echo   (Не закрывайте это окно, пока пользуетесь сайтом)
echo ========================================================
echo.

app.exe
pause
