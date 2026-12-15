FROM golang:1.27-trixie AS build

WORKDIR /workdir

# Download dependencies in their own layer, so that it is cached between
# builds that only change the source.
COPY go.* ./
RUN go mod download

COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dummy-producer .

FROM gcr.io/distroless/static-debian13:nonroot AS production

COPY --from=build /workdir/dummy-producer /

CMD ["/dummy-producer"]
