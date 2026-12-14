
ARG GO_IMAGE=golang:1.27.5

FROM ${GO_IMAGE} AS build

WORKDIR /src

# Copy only the files needed to build Hello.
COPY go.mod ./
COPY internal/service/handlers.go ./internal/service/
COPY internal/service/upstream.go ./internal/service/
COPY internal/service/server.go ./internal/service/
COPY cmd/hello/ ./cmd/hello/

# Compile a static Linux binary.
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false \
    -ldflags="-s -w" -o /out/hello ./cmd/hello

# Minimal runtime image.
FROM scratch

COPY --from=build /out/hello /hello

USER 65532:65532

EXPOSE 8443

ENTRYPOINT ["/hello"]
