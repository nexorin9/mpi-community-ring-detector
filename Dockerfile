# MPI Ring Detector - Multi-stage Docker Build
# Syntax: docker build -t mpi-ring-detector .
# Run: docker-compose up -d

# ============================================
# Stage 1: Build Golang Engine
# ============================================
FROM golang:1.21-alpine AS engine-builder

WORKDIR /build/src/go

# Install build dependencies
RUN apk add --no-cache git

# Copy Go module files
COPY src/go/go.mod src/go/go.sum ./
RUN go mod download

# Copy source code
COPY src/go/ ./

# Build the engine
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o /engine \
    ./cmd/detect

# ============================================
# Stage 2: Golang Engine Runtime
# ============================================
FROM alpine:3.19 AS engine

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache curl

# Copy binary from builder
COPY --from=engine-builder /engine /app/

# Create necessary directories
RUN mkdir -p /app/logs /app/data

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/api/stats || exit 1

# Default command
CMD ["/engine", "--port", "8080"]

# ============================================
# Stage 3: Build Node.js/Web
# ============================================
FROM node:20-alpine AS web-builder

WORKDIR /build

# Copy package files
COPY src/web/package*.json ./

# Install dependencies
RUN npm ci --omit=dev && npm cache clean --force

# Copy source code
COPY src/web/ ./

# Build TypeScript
RUN npm run build

# ============================================
# Stage 4: Node.js Web Runtime
# ============================================
FROM node:20-alpine AS web

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache curl

# Copy package files for production deps
COPY --from=web-builder /build/package*.json ./

# Install only production dependencies
RUN npm ci --omit=dev && npm cache clean --force

# Copy built application
COPY --from=web-builder /build/dist ./dist
COPY --from=web-builder /build/node_modules ./node_modules

# Copy public assets if they exist
COPY src/web/public ./public 2>/dev/null || true

# Create necessary directories
RUN mkdir -p /app/logs /app/data

# Environment variables
ENV NODE_ENV=production
ENV PORT=3000

# Expose port
EXPOSE 3000

# Health check
HEALTHCHECK --interval=10s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:3000/health || exit 1

# Default command
CMD ["node", "dist/src/server.js"]

# ============================================
# Final Target: All-in-one (for single container)
# ============================================
FROM golang:1.21-alpine AS all-in-one

WORKDIR /app

# Install system dependencies
RUN apk add --no-cache curl nodejs npm git

# Copy Go source
COPY src/go/ ./go/

# Build Go engine
WORKDIR /app/go
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o /app/mpi-ring-detect \
    ./cmd/detect

# Copy and setup Node.js web
COPY src/web/ ./web/
WORKDIR /app/web
RUN npm ci --omit=dev && npm run build

# Back to app directory
WORKDIR /app

# Create directories
RUN mkdir -p logs data

# Environment
ENV NODE_ENV=production
ENV PORT=3000
ENV GOLANG_ENGINE_URL=http://localhost:8080

# Expose ports
EXPOSE 8080 3000

# Start both services
CMD /app/mpi-ring-detect --port 8080 & \
    node web/dist/src/server.js & \
    wait
