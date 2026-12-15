# syntax=docker/dockerfile:1

# ---- build stage -----------------------------------------------------------
FROM golang:1.26-alpine AS build

WORKDIR /src

# Download modules first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Static binary so it runs on a minimal base image.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cute-lb .

# ---- runtime stage ---------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=build /out/cute-lb /app/cute-lb

COPY backends.yaml /app/
# Default listen port. main.go reads CUTE_LB_PORT; a value in .env does not
# override this one, because godotenv never overwrites existing variables.
ENV CUTE_LB_PORT=8080
ENV CUTE_LB_ROUTING_ALGORITHM=RANDOM
EXPOSE 8080

# ./.env is optional. It is NOT baked into the image. To use one, mount it:
#   docker run -v "$PWD/.env:/app/.env:ro" -p 8080:8080 cute-lb
# Or pass settings as environment variables:
#   docker run -e CUTE_LB_PORT=8080 -p 8080:8080 cute-lb
USER nonroot:nonroot

ENTRYPOINT ["/app/cute-lb"]
