FROM golang:1.27.3
WORKDIR /app
COPY . .

# Download and install the Depedencies
RUN go get -d -v ./...

# build the app
RUN go build -o api ./cmd

EXPOSE 8080 

CMD ["./api"]