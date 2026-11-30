FROM golang

WORKDIR /app

# Copy source code and binary to the container
COPY peer /bin/
COPY ./peer-app ./app

WORKDIR ./app/server

# Download dependencies
RUN go mod download

# Build the application
RUN go build -o myapp .

# Set the default command to run the application
CMD ["./myapp"]
