# telegaga

Small `gotd/td` runner for calling `help.getConfig` against a manually selected MTProto DC.

## Shared credentials

Put your [Telegram application credentials](https://core.telegram.org/api/obtaining_api_id) in `.env`:

```bash
APP_ID=12345
APP_HASH=your_app_hash
```

## Usage

Load `.env` once in your shell:

```bash
set -a
source .env
set +a
```

Real Telegram Production:

```bash
go run ./cmd/getconfig \
  -addr 149.154.167.50:443 \
  -dc 2 \
  -public-keys keys/telegram-prod.crt
```

Real Telegram Test DC:

```bash
go run ./cmd/getconfig \
  -addr 149.154.167.40:443 \
  -dc 2 \
  -test \
  -public-keys keys/telegram-test.crt
```

Verbose mtproto logs:

```bash
go run ./cmd/getconfig \
  -addr 149.154.167.50:443 \
  -dc 2 \
  -public-keys keys/telegram-prod.crt \
  -debug
```

Unauthenticated probe for `help.getNearestDc`, `help.getCountriesList`,
`help.getDeepLinkInfo`, and `langpack.getLanguages`:

```bash
go run ./cmd/probeunauth \
  -addr 149.154.167.50:443 \
  -dc 2 \
  -public-keys keys/telegram-prod.crt
```

## Dahl Telega

First list the currently advertised [Dahl Telega](https://telega.me) DC addresses:

```bash
go run ./cmd/listtelegadcs
```

Example output:

```text
dc_id=1 addr=130.49.152.50:443
dc_id=1 addr=130.49.152.10:443
dc_id=2 addr=130.49.152.41:443
```

Then pick one address and pass it manually to the getconfig:

```bash
go run ./cmd/getconfig \
  -addr 130.49.152.41:443 \
  -dc 2 \
  -public-keys keys/dahl-telega.crt
```

You can run the same unauthenticated probe against Dahl Telega:

```bash
go run ./cmd/probeunauth \
  -addr 130.49.152.41:443 \
  -dc 2 \
  -public-keys keys/dahl-telega.crt
```

## References

- Awesome [GoTD library](https://github.com/gotd/td) which made this possible
- Bruhcollective for [finding the Public Key](https://t.me/bruhcollective/873)
- Some random chats I don't remember for showing the URL for the `dc-proxy` endpoint
