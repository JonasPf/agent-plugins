ARG BASE
FROM $BASE
# Builds every bundle from this checkout into /opt/mcp/<bundle>/server, so the
# suite tests the code as it is here and not the last release.
RUN apt-get update \
 && apt-get install -y --no-install-recommends build-essential nasm xz-utils chromium \
 && rm -rf /var/lib/apt/lists/*
# voice-over's own ffmpeg, as the released bundle carries it. Its layer is
# rebuilt only when ffmpeg/ changes.
COPY ffmpeg /src/ffmpeg
RUN sh /src/ffmpeg/build.sh /opt/mcp/voice-over/bin && rm -rf /opt/mcp/voice-over/bin/src
COPY --from=docker.io/library/golang:1.25-bookworm /usr/local/go /usr/local/go
COPY go.mod go.sum /src/
COPY internal /src/internal
COPY bundles /src/bundles
RUN cd /src && for b in files shell clock web-fetch web-search web-browse voice-over; do \
      CGO_ENABLED=0 /usr/local/go/bin/go build -trimpath -o /opt/mcp/$b/server ./bundles/$b || exit 1; \
    done \
 && rm -rf /usr/local/go /src /root/go /root/.cache
# Only the OpenCode image has anything to warm.
COPY evals/warm-opencode.sh /opt/warm-opencode.sh
RUN if command -v opencode >/dev/null; then su agent -c 'sh /opt/warm-opencode.sh'; fi
