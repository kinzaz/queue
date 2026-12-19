FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
RUN CGO_ENABLED=0 go build -trimpath -o /queue ./cmd/queue

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /queue /queue
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/queue"]
CMD ["api"]
