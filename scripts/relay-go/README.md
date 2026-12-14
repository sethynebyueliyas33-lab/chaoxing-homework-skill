# relay (Go)

Go port of `../relay.py`: a local CONNECT relay for Chromium when the
machine sits behind a MITM egress proxy whose CONNECT Chromium cannot use
directly. Behavior matches the Python version: upstream proxy URL comes
from `HTTPS_PROXY` / `https_proxy`, only `CONNECT` is accepted (anything
else gets `405`), `Proxy-Authorization` is forwarded when the upstream URL
carries credentials, non-200 upstream responses are relayed verbatim, and
after a 200 bytes are pumped both ways with half-close on EOF.

Why Go: this component is a long-lived network daemon. A single static
binary with goroutine-per-connection deploys without a Python venv and
holds up better under many concurrent browser connections. The rest of
this skill stays Python, where its ecosystem (Playwright, voice) is
strongest.

## Build & run

```bash
cd scripts/relay-go
go build -o relay .
HTTPS_PROXY=http://user:pass@proxy-host:3128 ./relay
# listens on 127.0.0.1:18081; override with RELAY_LISTEN=127.0.0.1:18082
```

Then launch Chromium with `--proxy-server=http://127.0.0.1:18081`
(plus `--ignore-certificate-errors` behind a MITM egress, as before).
Stop the relay afterwards. No credentials are printed or stored.
