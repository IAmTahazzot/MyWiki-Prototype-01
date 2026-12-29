FROM golang:1.27-alpine AS build

WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/wiki-api ./cmd/api

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/wiki-api /app/wiki-api
USER app
EXPOSE 8080
ENTRYPOINT ["/app/wiki-api"]