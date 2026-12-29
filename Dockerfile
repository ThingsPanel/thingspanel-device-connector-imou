FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/connector .
FROM alpine:3.23
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 app && mkdir /state && chown app /state
COPY --from=build /out/connector /app/connector
COPY --from=build /usr/local/go/LICENSE /usr/share/licenses/imou/GO-LICENSE
COPY LICENSE THIRD_PARTY_NOTICES.md /usr/share/licenses/imou/
COPY licenses/ /usr/share/licenses/imou/dependencies/
USER 10001:10001
ENV IMOU_STATE_DIR=/state
EXPOSE 9001
ENTRYPOINT ["/app/connector"]
