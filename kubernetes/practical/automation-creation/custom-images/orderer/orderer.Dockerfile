FROM golang

# Copy source code and binary to the container
COPY configtxgen /bin/
COPY osnadmin /bin/
COPY orderer-app ./app/

WORKDIR ./app/server

# Download dependencies
RUN go mod download

# Build the application
RUN go build -o myapp .

# Set the default command to run the application
CMD ["./myapp"]
