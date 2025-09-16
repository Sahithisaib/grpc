FROM golang:1.22 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN make proto && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /server ./cmd/user-svc

FROM gcr.io/distroless/base-debian12
WORKDIR /app
ENV MONGO_URI=mongodb://mongo:27017 \
    MONGO_DB=usersdb \
    MONGO_USER_COLL=users \
    GRPC_PORT=50051
COPY --from=builder /server /app/server
EXPOSE 50051
ENTRYPOINT ["/app/server"]
