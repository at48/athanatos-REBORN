FROM golang:1.26.0 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /athanatos .

FROM gcr.io/distroless/base-debian12:nonroot

WORKDIR /app

COPY --from=builder /athanatos /app/athanatos
COPY --from=builder /src/athanatos-REBORN.webp /app/athanatos-REBORN.webp
COPY --from=builder /src/athanatos-reborn-128x128-emoji.webp /app/athanatos-reborn-128x128-emoji.webp

USER 65532:65532
CMD ["/app/athanatos"]
