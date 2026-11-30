FROM golang

WORKDIR /app

# Copy source code and binary to the container
COPY multi-client ./app/

WORKDIR ./app

# Download dependencies
RUN go mod download

# Build the application
RUN go build -ldflags "-X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=warn" -o myapp ./cmd

# Set the default command to run the application
CMD ["./myapp"]
