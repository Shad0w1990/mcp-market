@echo off
chcp 65001 >nul
setlocal
title IranMarket - Release Build and Setup Generator
color 0B

echo ===================================================================
echo          IranMarket - Sakht Noskheh Nahayi va Setup (Installer)
echo ===================================================================
echo.
echo  In script noskheh nahayi barnameh ra be do soorat misazad:
echo    1. Setup Installer (.exe) baraye nasb-e standard dar Windows
echo    2. Portable Standalone (.exe) bedooneh niaz be nasb
echo.
echo ===================================================================
echo.

REM 1. Check prerequisites
where go >nul 2>nul
if %errorlevel% neq 0 (
    color 0C
    echo [ERROR] Go compiler not found! Please ensure Go is installed and in PATH.
    pause
    exit /b 1
)

where npm >nul 2>nul
if %errorlevel% neq 0 (
    color 0C
    echo [ERROR] Node.js / npm not found! Please install Node.js.
    pause
    exit /b 1
)

where wails >nul 2>nul
if %errorlevel% neq 0 (
    color 0C
    echo [ERROR] Wails CLI not found! Please install Wails.
    pause
    exit /b 1
)

echo [1/3] Building Frontend (React 18 + TypeScript + Vite)...
cd /d "%~dp0frontend"
call npm run build
if %errorlevel% neq 0 (
    color 0C
    echo [ERROR] Frontend build failed!
    cd /d "%~dp0"
    pause
    exit /b 1
)
cd /d "%~dp0"
echo [OK] Frontend built successfully.
echo.

echo [2/3] Compiling Go Desktop App and Generating NSIS Installer...
cd /d "%~dp0cmd\desktop"
call wails build -nsis -clean
if %errorlevel% neq 0 (
    color 0C
    echo [ERROR] Wails build failed!
    cd /d "%~dp0"
    pause
    exit /b 1
)
cd /d "%~dp0"
echo [OK] Desktop application and installer compiled successfully.
echo.

echo [3/3] Organizing files into release folder...
REM Close previous running instances if any so file copy succeeds
taskkill /f /im IranMarket-Portable.exe >nul 2>nul
taskkill /f /im iran-market-desktop.exe >nul 2>nul
taskkill /f /im iran-market.exe >nul 2>nul

if not exist "%~dp0release" mkdir "%~dp0release"

copy /y "%~dp0cmd\desktop\build\bin\iran-market-desktop-amd64-installer.exe" "%~dp0release\IranMarket-Setup.exe" >nul
copy /y "%~dp0cmd\desktop\build\bin\iran-market-desktop.exe" "%~dp0release\IranMarket-Portable.exe" >nul
copy /y "%~dp0cmd\desktop\build\bin\iran-market-desktop.exe" "%~dp0iran-market.exe" >nul

echo.
color 0A
echo ===================================================================
echo   SUCCESS! Buid amaliyate sakht ba movafaghiat anjam shod.
echo ===================================================================
echo.
echo   Files generated in: %~dp0release
echo.
echo   1. Windows Setup Installer:
echo      release\IranMarket-Setup.exe   (Installer ba NSIS, Start Menu, Uninstall)
echo.
echo   2. Portable Executable:
echo      release\IranMarket-Portable.exe (Amadeh copy rooye flash ya ersal)
echo.
echo ===================================================================
echo.

explorer "%~dp0release"

pause
