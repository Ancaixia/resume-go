# Dockerfile for resume-cli
#
# Multi-stage build: compile a static binary, then run it in a tiny scratch
# image. The bundled sample files are copied in so the container can demo
# without mounting anything.
FROM golang:1.24-alpine AS builder

WORKDIR /src

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a static binary.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/resume-cli .

# Regenerate sample assets inside the image (needs the subset font + embed).
RUN CGO_ENABLED=0 go run ./cmd/gen-samples -out /out/samples

FROM scratch
COPY --from=builder /out/resume-cli /resume-cli
COPY --from=builder /out/samples /samples

ENTRYPOINT ["/resume-cli"]
# Default behaviour shows help.
CMD ["--help"]
