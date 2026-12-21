FROM golang:1.24-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go test -count=1 ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.22
RUN adduser -D budget && mkdir /data && chown budget /data
COPY --from=build /server /server
USER budget
ENV AD_ADDR=0.0.0.0:8080 AD_DB=/data/budget.db
EXPOSE 8080
ENTRYPOINT ["/server"]
