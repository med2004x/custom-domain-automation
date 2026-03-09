FROM golang:1.25-alpine AS build

WORKDIR /service

COPY go.mod go.sum ./
RUN go mod download

COPY src ./src
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/custom-domain-automation ./src/cmd/api

FROM alpine:3.21

WORKDIR /service

COPY --from=build /bin/custom-domain-automation /usr/local/bin/custom-domain-automation

EXPOSE 8090

CMD ["custom-domain-automation"]
