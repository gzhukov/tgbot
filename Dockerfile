FROM golang:1.22.6-bookworm

RUN go version
ENV GOPATH=/

COPY ./ ./

# build go app
RUN go mod download
RUN go build -o durty-boy cmd/daemon/main.go

CMD ["./durty-boy --init && ./durty-boy"]