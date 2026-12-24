# Stage 1: build frontend
FROM node:20-alpine AS frontend-build
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Go dependencies shared by backend build and dev containers
FROM golang:1.27-alpine AS backend-base
RUN apk add --no-cache gcc musl-dev
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Stage 3: build backend
FROM backend-base AS backend-build
COPY backend/ ./
COPY --from=frontend-build /app/frontend/dist ./static
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=1 GOOS=linux go build -o notable-llm .

# Stage 4: dev backend runtime without bundled frontend assets
FROM backend-base AS backend-dev-build
COPY backend/ ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=1 GOOS=linux go build -o notable-llm .

FROM alpine:3.19 AS backend-dev-runtime
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend-dev-build /app/backend/notable-llm .
VOLUME /data
ENV DB_PATH=/data/quiz.db
ENV PORT=8090
EXPOSE 8090
CMD ["./notable-llm"]

# Stage 5: runtime
FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend-build /app/backend/notable-llm .
COPY --from=backend-build /app/backend/static ./static
VOLUME /data
ENV DB_PATH=/data/quiz.db
ENV PORT=8090
EXPOSE 8090
CMD ["./notable-llm"]
