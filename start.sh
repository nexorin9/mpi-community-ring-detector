#!/bin/bash
#
# MPI Ring Detector - Unix Startup Script
#
# Usage: ./start.sh [command]
#
# Commands:
#   start       Start all services (default)
#   engine      Start only the Golang engine
#   web         Start only the Web server
#   stop        Stop all services
#   status      Show status of all services
#   restart     Restart all services
#

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Ports
GO_ENGINE_PORT=8080
WEB_SERVER_PORT=3000

# Colors (if terminal supports it)
if [ -t 1 ]; then
    RED='\033[0;31m'
    GREEN='\033[0;32m'
    YELLOW='\033[0;33m'
    BLUE='\033[0;34m'
    CYAN='\033[0;36m'
    BOLD='\033[1m'
    RESET='\033[0m'
else
    RED=''
    GREEN=''
    YELLOW=''
    BLUE=''
    CYAN=''
    BOLD=''
    RESET=''
fi

log_info() {
    echo -e "${BLUE}[INFO]${RESET} $1"
}

log_success() {
    echo -e "${GREEN}[OK]${RESET} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${RESET} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${RESET} $1"
}

# Check if a port is in use
is_port_in_use() {
    local port=$1
    if command -v lsof &> /dev/null; then
        lsof -i :$port &> /dev/null
    elif command -v netstat &> /dev/null; then
        netstat -tuln 2>/dev/null | grep -q ":$port "
    else
        # Fallback: try to connect
        (echo > /dev/tcp/localhost/$port) 2>/dev/null
    fi
}

# Wait for a service to be ready
wait_for_service() {
    local host=$1
    local port=$2
    local timeout=${3:-30}
    local elapsed=0

    echo -n "Waiting for service on $host:$port"
    while [ $elapsed -lt $timeout ]; do
        if is_port_in_use $port; then
            # Try a simple HTTP request
            if command -v curl &> /dev/null; then
                if curl -s -o /dev/null -w "%{http_code}" "http://$host:$port/api/stats" 2>/dev/null | grep -q "200"; then
                    echo ""
                    return 0
                fi
            else
                # Just check if port is open
                echo ""
                return 0
            fi
        fi
        echo -n "."
        sleep 1
        elapsed=$((elapsed + 1))
    done
    echo ""
    return 1
}

# Find Go engine executable
find_go_engine() {
    local engine_path=""

    # Check common locations
    for path in "build/mpi-ring-detect" "src/go/mpi-ring-detect" "bin/mpi-ring-detect"; do
        if [ -f "$path" ] && [ -x "$path" ]; then
            engine_path="$path"
            break
        fi
    done

    # Try to build if not found
    if [ -z "$engine_path" ] && [ -d "src/go" ]; then
        log_info "Go engine not found, attempting to build..."
        mkdir -p build
        (cd src/go && go build -o ../../build/mpi-ring-detect ./cmd/detect) 2>/dev/null
        if [ -f "build/mpi-ring-detect" ]; then
            engine_path="build/mpi-ring-detect"
        fi
    fi

    echo "$engine_path"
}

# Start Go engine
start_engine() {
    if is_port_in_use $GO_ENGINE_PORT; then
        log_success "Golang engine already running on port $GO_ENGINE_PORT"
        return 0
    fi

    local engine_path
    engine_path=$(find_go_engine)

    if [ -z "$engine_path" ] || [ ! -f "$engine_path" ]; then
        log_error "Go engine executable not found. Please build it first:"
        echo "  cd src/go && go build -o ../../build/mpi-ring-detect ./cmd/detect"
        return 1
    fi

    log_info "Starting Golang engine from $engine_path..."

    # Create logs directory
    mkdir -p logs

    # Start in background
    nohup ./$engine_path --port $GO_ENGINE_PORT > logs/engine.log 2>&1 &
    local engine_pid=$!

    # Wait for engine to start
    if wait_for_service localhost $GO_ENGINE_PORT 30; then
        log_success "Golang engine started successfully (PID: $engine_pid)"
        return 0
    else
        log_error "Golang engine failed to start"
        return 1
    fi
}

# Start Web server
start_web() {
    if is_port_in_use $WEB_SERVER_PORT; then
        log_success "Web server already running on port $WEB_SERVER_PORT"
        return 0
    fi

    local web_dir="src/web"
    if [ ! -d "$web_dir" ]; then
        log_error "Web directory not found"
        return 1
    fi

    # Ensure Go engine is running
    if ! is_port_in_use $GO_ENGINE_PORT; then
        log_warn "Go engine not running, starting it first..."
        start_engine || return 1
    fi

    # Install dependencies if needed
    if [ ! -d "$web_dir/node_modules" ]; then
        log_info "Installing node_modules..."
        (cd "$web_dir" && npm install) || {
            log_error "npm install failed"
            return 1
        }
    fi

    log_info "Building TypeScript..."
    (cd "$web_dir" && npm run build) || {
        log_error "TypeScript build failed"
        return 1
    }

    log_info "Starting Web server..."

    # Start in background
    mkdir -p logs
    PORT=$WEB_SERVER_PORT GOLANG_ENGINE_URL="http://localhost:$GO_ENGINE_PORT" \
        nohup node "$web_dir/dist/server.js" > logs/web.log 2>&1 &
    local web_pid=$!

    if wait_for_service localhost $WEB_SERVER_PORT 30; then
        log_success "Web server started successfully (PID: $web_pid)"
        return 0
    else
        log_error "Web server failed to start"
        return 1
    fi
}

# Stop all services
stop_services() {
    log_info "Stopping services..."

    # Kill processes on our ports
    for port in $GO_ENGINE_PORT $WEB_SERVER_PORT; do
        if is_port_in_use $port; then
            if command -v lsof &> /dev/null; then
                local pids
                pids=$(lsof -t -i :$port 2>/dev/null || true)
                if [ -n "$pids" ]; then
                    echo "$pids" | xargs -r kill -TERM 2>/dev/null || true
                    sleep 1
                    echo "$pids" | xargs -r kill -KILL 2>/dev/null || true
                fi
            elif command -v fuser &> /dev/null; then
                fuser -k $port/tcp 2>/dev/null || true
            fi
            log_success "Service on port $port stopped"
        fi
    done

    # Kill any known processes by name
    pkill -f "mpi-ring-detect" 2>/dev/null || true
    pkill -f "node.*server.js" 2>/dev/null || true

    log_success "All services stopped"
}

# Show status
show_status() {
    echo -e "\n${BOLD}=== MPI Ring Detector Service Status ===${RESET}\n"

    # Golang Engine
    if is_port_in_use $GO_ENGINE_PORT; then
        echo -e "  Golang Engine: ${GREEN}RUNNING${RESET} (port $GO_ENGINE_PORT)"
    else
        echo -e "  Golang Engine: ${RED}STOPPED${RESET} (port $GO_ENGINE_PORT)"
    fi

    # Web Server
    if is_port_in_use $WEB_SERVER_PORT; then
        echo -e "  Web Server:    ${GREEN}RUNNING${RESET} (port $WEB_SERVER_PORT)"
        echo ""
        echo -e "  ${CYAN}Web UI:${RESET}       http://localhost:$WEB_SERVER_PORT/"
        echo -e "  ${CYAN}Dashboard:${RESET}    http://localhost:$WEB_SERVER_PORT/dashboard.html"
        echo -e "  ${CYAN}API Base:${RESET}     http://localhost:$WEB_SERVER_PORT/api/"
    else
        echo -e "  Web Server:    ${RED}STOPPED${RESET} (port $WEB_SERVER_PORT)"
    fi

    echo ""
}

# Main command dispatcher
case "${1:-start}" in
    start)
        echo -e "\n${BOLD}${BLUE}=== Starting MPI Ring Detector ===${RESET}\n"

        start_engine
        start_web

        echo -e "\n${BOLD}${GREEN}=== All Services Started ===${RESET}"
        show_status
        echo -e "${YELLOW}Press Ctrl+C to stop all services${RESET}\n"

        # Wait for any background job
        wait
        ;;
    engine)
        start_engine
        ;;
    web)
        start_web
        ;;
    stop)
        stop_services
        ;;
    status)
        show_status
        ;;
    restart)
        stop_services
        sleep 1
        $0 start
        ;;
    *)
        echo "Unknown command: $1"
        echo "Usage: $0 [start|engine|web|stop|status|restart]"
        exit 1
        ;;
esac
