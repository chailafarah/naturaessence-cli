FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/server ./cmd/server
RUN CGO_ENABLED=0 go build -o /bin/ssh-app ./cmd/ssh

FROM alpine:3.22
WORKDIR /app
COPY --from=build /bin/server /bin/ssh-app /bin/
EXPOSE 8080 2222
CMD ["/bin/server"]
