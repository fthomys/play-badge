FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/play-badge .

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/play-badge /play-badge
EXPOSE 8080
ENV LISTEN_ADDR=:8080
USER nonroot:nonroot
ENTRYPOINT ["/play-badge"]
