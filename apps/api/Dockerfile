# syntax=docker/dockerfile:1

# Build context is the repository root.
FROM golang:1.26-alpine AS build

WORKDIR /src

# Cache module downloads separately from the source tree.
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api/ ./

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/admin ./cmd/admin

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=build /out/api /out/migrate /out/admin /app/

USER nonroot:nonroot

EXPOSE 8091

ENTRYPOINT ["/app/api"]
