FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod *.go page.html ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/sms-fake .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/sms-fake /sms-fake
EXPOSE 8082
ENTRYPOINT ["/sms-fake"]
