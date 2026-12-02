FROM golang:1.26.11-alpine3.24 AS build

RUN apk upgrade --no-cache

WORKDIR /server

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

ENV CGO_ENABLED=0
RUN go build -mod=readonly -trimpath -o /server/app ./cmd/app

FROM alpine:3.24.4

RUN apk upgrade --no-cache && apk add --no-cache ca-certificates

WORKDIR /server
COPY --from=build /server/app ./app

ENV GIN_MODE=release
USER nobody
EXPOSE 8080

ENTRYPOINT ["/server/app"]
CMD ["-addr", "0.0.0.0:8080"]
