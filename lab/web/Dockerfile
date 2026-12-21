# --- Build: compile a static Go binary ---
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/web-trap . \
 && mkdir /out/data

# --- Run: distroless has no shell or tools, only our binary ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/web-trap /web-trap
# /data holds web.json; owned by the unprivileged "nonroot" user (65532)
COPY --from=build --chown=65532:65532 /out/data /data
USER nonroot
EXPOSE 8080
ENTRYPOINT ["/web-trap"]
