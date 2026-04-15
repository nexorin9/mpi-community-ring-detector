@echo off
REM MPI Ring Detector - Windows Startup Script
REM
REM Usage: start.bat [command]
REM
REM Commands:
REM   start       Start all services (default)
REM   engine      Start only the Golang engine
REM   web         Start only the Web server
REM   stop        Stop all services
REM   status      Show status of all services
REM   restart     Restart all services

setlocal enabledelayedexpansion

REM Configuration
set "SCRIPT_DIR=%~dp0"
set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
cd /d "%SCRIPT_DIR%"

set "GO_ENGINE_PORT=8080"
set "WEB_SERVER_PORT=3000"

REM Colors (Windows Console)
set "RED=[91m"
set "GREEN=[92m"
set "YELLOW=[93m"
set "BLUE=[94m"
set "CYAN=[96m"
set "BOLD=[1m"
set "RESET=[0m"

REM Check if running in a proper terminal that supports ANSI colors
if defined ANSICON (
    set "USE_COLOR=1"
) else if defined ConEmuANSI (
    set "USE_COLOR=1"
) else (
    set "USE_COLOR=0"
)

goto :main

:color_echo
REM Echo with color (usage: call :color_echo [color] [message])
set "color=%~1"
set "msg=%~2"
if "%USE_COLOR%"=="1" (
    echo %color%%msg%[0m
) else (
    echo %msg%
)
exit /b 0

:is_port_in_use
REM Check if port is in use (usage: call :is_port_in_use [port])
set "port=%~1"
netstat -ano 2>nul | findstr /C:":%port% " | findstr /C:LISTENING >nul
if errorlevel 1 (
    exit /b 1
) else (
    exit /b 0
)
goto :eof

:wait_for_service
REM Wait for service to be ready
set "host=%~1"
set "port=%~2"
set "timeout=%~3"
if not defined timeout set "timeout=30"

set "elapsed=0"
echo Waiting for service on %host%:%port%...
:wait_loop
call :is_port_in_use %port%
if errorlevel 1 (
    timeout /t 1 /nobreak >nul
    set /a elapsed+=1
    if %elapsed% LSS %timeout% (
        echo .
        goto :wait_loop
    )
    exit /b 1
)
echo OK
exit /b 0
goto :eof

:find_go_engine
set "engine_path="
if exist "build\mpi-ring-detect.exe" (
    set "engine_path=build\mpi-ring-detect.exe"
) else if exist "build\mpi-ring-detect" (
    set "engine_path=build\mpi-ring-detect"
) else if exist "src\go\mpi-ring-detect.exe" (
    set "engine_path=src\go\mpi-ring-detect.exe"
) else if exist "src\go\mpi-ring-detect" (
    set "engine_path=src\go\mpi-ring-detect"
)
goto :eof

:start_engine
call :is_port_in_use %GO_ENGINE_PORT%
if not errorlevel 1 (
    echo [OK] Golang engine already running on port %GO_ENGINE_PORT%
    exit /b 0
)

call :find_go_engine
if not defined engine_path (
    echo [ERROR] Go engine executable not found. Please build it first:
    echo   cd src\go ^&^& go build -o ..\..\build\mpi-ring-detect.exe .\cmd\detect
    exit /b 1
)

echo [INFO] Starting Golang engine from %engine_path%...

REM Create logs directory
if not exist "logs" mkdir logs

REM Start in background
start /B cmd /c "%engine_path% --port %GO_ENGINE_PORT% >> logs\engine.log 2>&1"

REM Wait for engine to start
call :wait_for_service localhost %GO_ENGINE_PORT% 30
if errorlevel 1 (
    echo [ERROR] Golang engine failed to start
    exit /b 1
)

echo [OK] Golang engine started successfully
exit /b 0
goto :eof

:start_web
call :is_port_in_use %WEB_SERVER_PORT%
if not errorlevel 1 (
    echo [OK] Web server already running on port %WEB_SERVER_PORT%
    exit /b 0
)

if not exist "src\web" (
    echo [ERROR] Web directory not found
    exit /b 1
)

REM Ensure Go engine is running
call :is_port_in_use %GO_ENGINE_PORT%
if errorlevel 1 (
    echo [WARN] Go engine not running, starting it first...
    call :start_engine
    if errorlevel 1 exit /b 1
)

REM Install dependencies if needed
if not exist "src\web\node_modules" (
    echo [INFO] Installing node_modules...
    cd src\web
    call npm install
    if errorlevel 1 (
        echo [ERROR] npm install failed
        cd /d "%SCRIPT_DIR%"
        exit /b 1
    )
    cd /d "%SCRIPT_DIR%"
)

echo [INFO] Building TypeScript...
cd /d "%SCRIPT_DIR%\src\web"
call npm run build
if errorlevel 1 (
    echo [ERROR] TypeScript build failed
    cd /d "%SCRIPT_DIR%"
    exit /b 1
)
cd /d "%SCRIPT_DIR%"

echo [INFO] Starting Web server...
set "GOLANG_ENGINE_URL=http://localhost:%GO_ENGINE_PORT%"
set "PORT=%WEB_SERVER_PORT%"

start /B cmd /c "set PORT=%WEB_SERVER_PORT% ^&^& set GOLANG_ENGINE_URL=%GOLANG_ENGINE_URL% ^&^& node src\web\dist\server.js >> logs\web.log 2>&1"

call :wait_for_service localhost %WEB_SERVER_PORT% 30
if errorlevel 1 (
    echo [ERROR] Web server failed to start
    exit /b 1
)

echo [OK] Web server started successfully
exit /b 0
goto :eof

:stop_services
echo [INFO] Stopping services...

REM Kill processes on our ports using PowerShell for better compatibility
powershell -Command "Get-NetTCPConnection -LocalPort %GO_ENGINE_PORT%,%WEB_SERVER_PORT% -ErrorAction SilentlyContinue | ForEach-Object { Stop-Process -Id $_.OwningProcess -Force -ErrorAction SilentlyContinue }"

REM Also try taskkill
taskkill /F /IM mpi-ring-detect.exe 2>nul
taskkill /F /IM mpi-ring-detect 2>nul
taskkill /F /IM node.exe 2>nul

echo [OK] All services stopped
exit /b 0
goto :eof

:show_status
echo.
echo === MPI Ring Detector Service Status ===
echo.

call :is_port_in_use %GO_ENGINE_PORT%
if errorlevel 1 (
    echo   Golang Engine: [91mSTOPPED[0m (port %GO_ENGINE_PORT%)
) else (
    echo   Golang Engine: [92mRUNNING[0m (port %GO_ENGINE_PORT%)
)

call :is_port_in_use %WEB_SERVER_PORT%
if errorlevel 1 (
    echo   Web Server:    [91mSTOPPED[0m (port %WEB_SERVER_PORT%)
) else (
    echo   Web Server:    [92mRUNNING[0m (port %WEB_SERVER_PORT%)
    echo.
    echo   [96mWeb UI:[0m       http://localhost:%WEB_SERVER_PORT%/
    echo   [96mDashboard:[0m    http://localhost:%WEB_SERVER_PORT%/dashboard.html
    echo   [96mAPI Base:[0m     http://localhost:%WEB_SERVER_PORT%/api/
)

echo.
exit /b 0
goto :eof

:main
set "command=%~1"
if not defined command set "command=start"

if "%command%"=="start" (
    echo.
    echo === Starting MPI Ring Detector ===
    echo.
    call :start_engine
    call :start_web
    echo.
    echo === All Services Started ===
    call :show_status
    echo Press Ctrl+C to stop all services
    echo.
) else if "%command%"=="engine" (
    call :start_engine
) else if "%command%"=="web" (
    call :start_web
) else if "%command%"=="stop" (
    call :stop_services
) else if "%command%"=="status" (
    call :show_status
) else if "%command%"=="restart" (
    call :stop_services
    timeout /t 1 /nobreak >nul
    call :main start
) else (
    echo Unknown command: %command%
    echo Usage: start.bat [start^|engine^|web^|stop^|status^|restart]
    exit /b 1
)

endlocal
