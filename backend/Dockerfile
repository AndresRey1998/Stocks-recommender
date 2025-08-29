FROM golang:1.23 AS build
WORKDIR /app


COPY go.mod ./


RUN go mod download


COPY . .


RUN go mod tidy


RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/api


FROM gcr.io/distroless/base-debian11
WORKDIR /
COPY --from=build /app/server /server
COPY --from=build /app/migrations /migrations
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]
