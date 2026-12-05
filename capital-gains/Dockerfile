FROM golang:alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY main.go .
RUN go build -o capital-gains

ENTRYPOINT ["./capital-gains"]