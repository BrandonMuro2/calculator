FROM node:24-alpine AS frontend-build

WORKDIR /build/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend-build

WORKDIR /build/backend
COPY backend/go.mod ./
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /calculator ./cmd/server

FROM scratch

WORKDIR /app
COPY --from=backend-build /calculator /app/calculator
COPY --from=frontend-build /build/frontend/dist /app/frontend

ENV PORT=8080
ENV FRONTEND_DIR=/app/frontend
EXPOSE 8080

USER 65532:65532
ENTRYPOINT ["/app/calculator"]

