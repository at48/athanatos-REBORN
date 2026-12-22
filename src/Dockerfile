FROM golang:1.21.5 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /athanatos .

FROM gcr.io/distroless/base-debian12:nonroot

WORKDIR /app
COPY --from=builder /athanatos /app/athanatos
COPY --from=builder /src/athanatos-REBORN.png /app/athanatos-REBORN.png

USER 65532:65532
CMD ["/app/athanatos"]