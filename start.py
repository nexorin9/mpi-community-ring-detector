#!/usr/bin/env python3
"""
MPI Ring Detector - Unified Startup Script

This script manages the lifecycle of the MPI Community Ring Detector services:
- Golang engine (core detection API)
- Python CLI
- TypeScript/Node.js Web Server
- TypeScript CLI

Usage:
    python start.py [command]

Commands:
    start       Start all services (default)
    engine      Start only the Golang engine
    web         Start only the Web server
    stop        Stop all services
    status      Show status of all services
    restart     Restart all services
"""

import argparse
import http.client
import json
import os
import signal
import socket
import subprocess
import sys
import time
from pathlib import Path
from typing import Optional, List, Tuple

# Configuration
PROJECT_ROOT = Path(__file__).parent.resolve()
GO_ENGINE_PORT = 8080
WEB_SERVER_PORT = 3000
ENGINE_HOST = "localhost"
WEB_HOST = "localhost"
DEFAULT_DATA_DIR = PROJECT_ROOT / "data" / "samples"
STARTUP_TIMEOUT = 30  # seconds to wait for service to start
HEALTH_CHECK_INTERVAL = 0.5  # seconds between health checks


class Colors:
    """ANSI color codes for terminal output"""
    RED = "\033[91m"
    GREEN = "\033[92m"
    YELLOW = "\033[93m"
    BLUE = "\033[94m"
    MAGENTA = "\033[95m"
    CYAN = "\033[96m"
    WHITE = "\033[97m"
    BOLD = "\033[1m"
    RESET = "\033[0m"


def colored(text: str, color: str) -> str:
    """Colorize text for terminal output"""
    return f"{color}{text}{Colors.RESET}"


def is_port_in_use(port: int, host: str = "localhost") -> bool:
    """Check if a port is already in use"""
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        try:
            s.connect((host, port))
            return True
        except (ConnectionRefusedError, socket.timeout):
            return False


def wait_for_service(host: str, port: int, timeout: int = STARTUP_TIMEOUT) -> bool:
    """Wait for a service to become available"""
    start_time = time.time()
    while time.time() - start_time < timeout:
        try:
            conn = http.client.HTTPConnection(host, port, timeout=2)
            conn.request("GET", "/api/stats")
            response = conn.getresponse()
            if response.status < 400:
                return True
            conn.close()
        except (ConnectionRefusedError, socket.timeout, OSError):
            pass
        time.sleep(HEALTH_CHECK_INTERVAL)
    return False


def find_go_engine_executable() -> Optional[Path]:
    """Find the compiled Go engine executable"""
    # Check common locations
    possible_paths = [
        PROJECT_ROOT / "build" / "mpi-ring-detect",
        PROJECT_ROOT / "src" / "go" / "mpi-ring-detect",
        PROJECT_ROOT / "bin" / "mpi-ring-detect",
    ]

    for path in possible_paths:
        if path.exists() and path.is_file():
            return path

    # Try to build it
    go_dir = PROJECT_ROOT / "src" / "go"
    if go_dir.exists():
        try:
            print(colored("Go engine not found, attempting to build...", Colors.YELLOW))
            subprocess.run(["go", "build", "-o", str(possible_paths[0].parent / "mpi-ring-detect"), "./cmd/detect"],
                         cwd=go_dir, check=True)
            if possible_paths[0].exists():
                return possible_paths[0]
        except (subprocess.CalledProcessError, FileNotFoundError):
            pass

    return None


def find_node_modules_bin(bin_name: str) -> Optional[Path]:
    """Find a node_modules binary"""
    web_dir = PROJECT_ROOT / "src" / "web"
    node_bin = web_dir / "node_modules" / ".bin" / bin_name
    if node_bin.exists():
        return node_bin
    return None


class ProcessManager:
    """Manages running processes"""

    def __init__(self):
        self.processes: List[subprocess.Popen] = []
        self.pid_file = PROJECT_ROOT / ".service_pids"

    def add_process(self, process: subprocess.Popen, name: str):
        """Add a process to be managed"""
        self.processes.append(process)
        self._save_pids()

    def _save_pids(self):
        """Save PIDs to file for cleanup"""
        with open(self.pid_file, "w") as f:
            for p in self.processes:
                if p.poll() is None:  # Only save if still running
                    f.write(f"{p.pid}\n")

    def cleanup(self):
        """Stop all managed processes"""
        for process in self.processes:
            if process.poll() is None:  # Still running
                try:
                    process.terminate()
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
        self.processes.clear()
        if self.pid_file.exists():
            self.pid_file.unlink()

    def stop_existing_services(self):
        """Stop any existing services on our ports"""
        # This is a simple approach - in production you'd want more sophisticated process management
        pass


def start_go_engine(background: bool = True) -> Tuple[Optional[subprocess.Popen], bool]:
    """Start the Golang engine"""
    if is_port_in_use(GO_ENGINE_PORT, ENGINE_HOST):
        print(colored(f"Golang engine already running on port {GO_ENGINE_PORT}", Colors.GREEN))
        return None, True

    engine_path = find_go_engine_executable()

    # Check if Go source exists and we need to build
    go_src_dir = PROJECT_ROOT / "src" / "go"
    if not engine_path and go_src_dir.exists():
        # Try to build
        try:
            build_dir = PROJECT_ROOT / "build"
            build_dir.mkdir(exist_ok=True)
            print(colored("Building Go engine...", Colors.BLUE))
            result = subprocess.run(
                ["go", "build", "-o", str(build_dir / "mpi-ring-detect"), "./cmd/detect"],
                cwd=go_src_dir,
                capture_output=True,
                text=True
            )
            if result.returncode != 0:
                print(colored(f"Build failed: {result.stderr}", Colors.RED))
                return None, False
            engine_path = build_dir / "mpi-ring-detect"
        except (subprocess.CalledProcessError, FileNotFoundError) as e:
            print(colored(f"Cannot build Go engine: {e}", Colors.RED))
            return None, False

    if not engine_path or not engine_path.exists():
        print(colored("Go engine executable not found. Please build it first:", Colors.YELLOW))
        print(colored("  cd src/go && go build -o ../../build/mpi-ring-detect ./cmd/detect", Colors.WHITE))
        return None, False

    try:
        print(colored(f"Starting Golang engine from {engine_path}...", Colors.BLUE))
        if background:
            # Start in background, redirecting output to a log file
            log_file = open(PROJECT_ROOT / "logs" / "engine.log", "a")
            log_file.write(f"\n\n--- Started at {time.strftime('%Y-%m-%d %H:%M:%S')} ---\n")
            process = subprocess.Popen(
                [str(engine_path), "--port", str(GO_ENGINE_PORT)],
                cwd=PROJECT_ROOT,
                stdout=log_file,
                stderr=subprocess.STDOUT,
                start_new_session=True
            )
        else:
            process = subprocess.Popen(
                [str(engine_path), "--port", str(GO_ENGINE_PORT)],
                cwd=PROJECT_ROOT
            )

        # Wait for engine to start
        if wait_for_service(ENGINE_HOST, GO_ENGINE_PORT):
            print(colored(f"Golang engine started successfully on port {GO_ENGINE_PORT}", Colors.GREEN))
            return process, True
        else:
            print(colored("Golang engine failed to start within timeout", Colors.RED))
            if process.poll() is None:
                process.terminate()
            return None, False

    except Exception as e:
        print(colored(f"Error starting Golang engine: {e}", Colors.RED))
        return None, False


def start_web_server(background: bool = True) -> Tuple[Optional[subprocess.Popen], bool]:
    """Start the Node.js/TypeScript Web server"""
    if is_port_in_use(WEB_SERVER_PORT, WEB_HOST):
        print(colored(f"Web server already running on port {WEB_SERVER_PORT}", Colors.GREEN))
        return None, True

    web_dir = PROJECT_ROOT / "src" / "web"
    if not web_dir.exists():
        print(colored("Web directory not found", Colors.RED))
        return None, False

    # Check if node_modules exists
    node_modules = web_dir / "node_modules"
    if not node_modules.exists():
        print(colored("node_modules not found. Installing dependencies...", Colors.YELLOW))
        try:
            subprocess.run(["npm", "install"], cwd=web_dir, check=True)
        except (subprocess.CalledProcessError, FileNotFoundError) as e:
            print(colored(f"npm install failed: {e}", Colors.RED))
            return None, False

    try:
        print(colored("Starting Web server...", Colors.BLUE))
        # First ensure Go engine is running
        if not is_port_in_use(GO_ENGINE_PORT, ENGINE_HOST):
            print(colored("Go engine not running, starting it first...", Colors.YELLOW))
            engine_proc, engine_ok = start_go_engine(background=True)
            if not engine_ok:
                return None, False

        # Build TypeScript
        print(colored("Building TypeScript...", Colors.BLUE))
        build_result = subprocess.run(
            ["npm", "run", "build"],
            cwd=web_dir,
            capture_output=True,
            text=True
        )
        if build_result.returncode != 0:
            print(colored(f"TypeScript build failed: {build_result.stderr}", Colors.RED))
            return None, False

        if background:
            log_file = open(PROJECT_ROOT / "logs" / "web.log", "a")
            log_file.write(f"\n\n--- Started at {time.strftime('%Y-%m-%d %H:%M:%S')} ---\n")
            process = subprocess.Popen(
                ["node", "dist/server.js"],
                cwd=web_dir,
                stdout=log_file,
                stderr=subprocess.STDOUT,
                env={**os.environ, "PORT": str(WEB_SERVER_PORT), "GOLANG_ENGINE_URL": f"http://{ENGINE_HOST}:{GO_ENGINE_PORT}"},
                start_new_session=True
            )
        else:
            process = subprocess.Popen(
                ["node", "dist/server.js"],
                cwd=web_dir,
                env={**os.environ, "PORT": str(WEB_SERVER_PORT), "GOLANG_ENGINE_URL": f"http://{ENGINE_HOST}:{GO_ENGINE_PORT}"}
            )

        if wait_for_service(WEB_HOST, WEB_SERVER_PORT):
            print(colored(f"Web server started successfully on port {WEB_SERVER_PORT}", Colors.GREEN))
            return process, True
        else:
            print(colored("Web server failed to start within timeout", Colors.RED))
            if process.poll() is None:
                process.terminate()
            return None, False

    except Exception as e:
        print(colored(f"Error starting Web server: {e}", Colors.RED))
        return None, False


def check_service_status() -> dict:
    """Check the status of all services"""
    status = {
        "golang_engine": {
            "running": is_port_in_use(GO_ENGINE_PORT, ENGINE_HOST),
            "port": GO_ENGINE_PORT,
            "host": ENGINE_HOST
        },
        "web_server": {
            "running": is_port_in_use(WEB_SERVER_PORT, WEB_HOST),
            "port": WEB_SERVER_PORT,
            "host": WEB_HOST
        }
    }

    # Try to get more details if running
    if status["golang_engine"]["running"]:
        try:
            conn = http.client.HTTPConnection(ENGINE_HOST, GO_ENGINE_PORT, timeout=2)
            conn.request("GET", "/api/stats")
            response = conn.getresponse()
            if response.status == 200:
                data = json.loads(response.read().decode())
                status["golang_engine"]["stats"] = data
            conn.close()
        except Exception:
            pass

    return status


def print_status():
    """Print status of all services"""
    status = check_service_status()

    print(colored("\n=== MPI Ring Detector Service Status ===\n", Colors.BOLD))

    # Golang Engine
    if status["golang_engine"]["running"]:
        engine_color = Colors.GREEN
        engine_status = "RUNNING"
    else:
        engine_color = Colors.RED
        engine_status = "STOPPED"
    print(f"  Golang Engine: {colored(engine_status, engine_color)} "
          f"(port {status['golang_engine']['port']})")

    # Web Server
    if status["web_server"]["running"]:
        web_color = Colors.GREEN
        web_status = "RUNNING"
    else:
        web_color = Colors.RED
        web_status = "STOPPED"
    print(f"  Web Server:    {colored(web_status, web_color)} "
          f"(port {status['web_server']['port']})")

    # URLs
    if status["web_server"]["running"]:
        print(f"\n  {colored('Web UI:', Colors.CYAN)} http://localhost:{WEB_SERVER_PORT}/")
        print(f"  {colored('Dashboard:', Colors.CYAN)} http://localhost:{WEB_SERVER_PORT}/dashboard.html")
        print(f"  {colored('API Base:', Colors.CYAN)} http://localhost:{WEB_SERVER_PORT}/api/")

    print()


def stop_services():
    """Stop all services"""
    print(colored("Stopping services...", Colors.YELLOW))

    # Kill processes by port
    for port, name in [(GO_ENGINE_PORT, "Go engine"), (WEB_SERVER_PORT, "Web server")]:
        if is_port_in_use(port, ENGINE_HOST):
            try:
                # Use taskkill on Windows, kill on Unix
                if sys.platform == "win32":
                    subprocess.run(["cmd", "/c", f"netstat -ano | findstr :{port}"],
                                 capture_output=True, text=True)
                else:
                    subprocess.run(["fuser", "-k", f"{port}/tcp"],
                                 capture_output=True, text=True)
                print(colored(f"  {name} on port {port} - terminated", Colors.GREEN))
            except Exception as e:
                print(colored(f"  Error stopping {name}: {e}", Colors.RED))

    # Clean up pid file
    pid_file = PROJECT_ROOT / ".service_pids"
    if pid_file.exists():
        pid_file.unlink()

    print(colored("All services stopped", Colors.GREEN))


def main():
    """Main entry point"""
    # Create logs directory if needed
    logs_dir = PROJECT_ROOT / "logs"
    logs_dir.mkdir(exist_ok=True)

    parser = argparse.ArgumentParser(
        description="MPI Ring Detector - Unified Startup Script",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  python start.py              Start all services
  python start.py start        Start all services
  python start.py engine       Start only Golang engine
  python start.py web          Start only Web server
  python start.py status       Show service status
  python start.py stop        Stop all services
  python start.py restart      Restart all services
        """
    )

    parser.add_argument("command", nargs="?", default="start",
                       choices=["start", "engine", "web", "stop", "status", "restart"],
                       help="Command to execute (default: start)")

    args = parser.parse_args()

    # Handle commands
    if args.command == "status":
        print_status()
        return 0

    elif args.command == "stop":
        stop_services()
        return 0

    elif args.command == "restart":
        stop_services()
        time.sleep(1)
        # Fall through to start

    elif args.command == "engine":
        proc, ok = start_go_engine(background=True)
        if proc:
            proc.wait()
        return 0 if ok else 1

    elif args.command == "web":
        proc, ok = start_web_server(background=True)
        if proc:
            proc.wait()
        return 0 if ok else 1

    elif args.command == "start":
        print(colored("\n=== Starting MPI Ring Detector ===\n", Colors.BOLD + Colors.BLUE))

        manager = ProcessManager()

        # Register cleanup handler
        def cleanup_handler(signum, frame):
            print(colored("\nShutting down...", Colors.YELLOW))
            manager.cleanup()
            sys.exit(0)

        signal.signal(signal.SIGINT, cleanup_handler)
        signal.signal(signal.SIGTERM, cleanup_handler)

        # Start Go engine
        print(colored("Step 1/2: Starting Golang engine...", Colors.CYAN))
        engine_proc, engine_ok = start_go_engine(background=True)
        if not engine_ok:
            print(colored("Failed to start Golang engine", Colors.RED))
            return 1

        if engine_proc:
            manager.add_process(engine_proc, "golang-engine")

        # Start Web server
        print(colored("Step 2/2: Starting Web server...", Colors.CYAN))
        web_proc, web_ok = start_web_server(background=True)
        if not web_ok:
            print(colored("Failed to start Web server", Colors.RED))
            return 1

        if web_proc:
            manager.add_process(web_proc, "web-server")

        print(colored("\n=== All Services Started ===", Colors.BOLD + Colors.GREEN))
        print_status()

        print(colored("Press Ctrl+C to stop all services\n", Colors.YELLOW))

        # Wait for processes
        try:
            for proc in manager.processes:
                if proc.poll() is None:
                    proc.wait()
        except KeyboardInterrupt:
            cleanup_handler(None, None)

        return 0

    return 0


if __name__ == "__main__":
    sys.exit(main())
