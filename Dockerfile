# Build stage
FROM golang:1.20-alpine AS builder
WORKDIR /src
COPY app/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server .

# Run stage
FROM gcr.io/distroless/base-debian12
EXPOSE 8080
COPY --from=builder /out/server /server
USER nonroot:nonroot
ENTRYPOINT ["/server"]
