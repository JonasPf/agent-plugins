#!/bin/sh
# OpenCode starts with the model list built into it and fetches the current one
# a second or two later. A run that starts in between fails with "Model
# unavailable" for any model newer than the build. This fetches the list while
# the image is built, so every run starts with it. A new OpenCode model target
# goes in the list below.
set -eu
export OPENCODE_PASSWORD=warm OPENROUTER_API_KEY=sk-or-placeholder
url=http://127.0.0.1:4096
opencode serve --hostname 127.0.0.1 --port 4096 >/tmp/warm.log 2>&1 &
server=$!
for model in z-ai/glm-5.4 moonshotai/kimi-k3.1-pro; do
  i=0
  until opencode models --server "$url" 2>/dev/null | grep -qx "openrouter/$model"; do
    i=$((i + 1))
    [ "$i" -lt 60 ] || { echo "OpenCode never listed openrouter/$model" >&2; exit 1; }
    sleep 1
  done
done
kill "$server"
wait "$server" 2>/dev/null || true
rm -f /tmp/warm.log
