FROM docker.io/library/golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /ascender-mcp .

FROM scratch
COPY --from=build /ascender-mcp /ascender-mcp
USER 65532:65532
ENTRYPOINT ["/ascender-mcp"]
