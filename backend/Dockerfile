FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/household ./cmd/household

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && addgroup -S kkib && adduser -S -G kkib kkib
WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /out/household /app/household
COPY --from=build /src/migrations /app/migrations
USER kkib
EXPOSE 8080
CMD ["/app/api"]
