FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/food-ordering-api .

FROM alpine:3.20

RUN adduser -D -H -u 10001 appuser
COPY --from=build /out/food-ordering-api /usr/local/bin/food-ordering-api
USER appuser
EXPOSE 8080
ENTRYPOINT ["food-ordering-api"]
