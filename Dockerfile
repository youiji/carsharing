FROM golang:1.26-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/cmd/ ./cmd/
COPY backend/internal/ ./internal/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/server ./cmd/server

FROM alpine:3.23
WORKDIR /app
COPY --from=build /out/server /app/server
COPY frontend/ /app/frontend/
ENV FRONTEND_DIR=/app/frontend
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/server"]
