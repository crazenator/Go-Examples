FROM golang:1.22.12-alpine

# Install dependencies
RUN apk add --no-cache libpcap-dev build-base

# Create working directory
WORKDIR /workspace

# Copy source code
COPY go.mod ./
COPY ./main.go ./
COPY ./pcaplistener/ ./pcaplistener/

ARG APPLICATION=demoDesignPatterns
ENV APPLICATION=${APPLICATION}

# Build application
RUN go mod tidy
RUN go build -o ${APPLICATION} .

# Runtime container commands
CMD [ "./${APPLICATION}" ]
