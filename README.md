# tel42dialup

A containerized dial-up server supporting multiple concurrent instances.

## Configuration

Configuration is done via a JSON file (`/etc/tel42dialup/config.json`). This allows running multiple dial-up instances with different configurations simultaneously.

### Configuration File Format

Create a `config.json` file:

```json
{
  "instances": [
    {
      "name": "instance1",
      "sip_login": "user:pass@sip.example.com",
      "pjsip_ipv6": false,
      "modem_init_string": "ATE0\\12AT+MS=103,1\\12ATA\\12",
      "agetty_program": "/usr/local/bin/dialup"
    },
    {
      "name": "instance2",
      "sip_login": "user2:pass2@sip2.example.com",
      "pjsip_ipv6": true,
      "modem_init_string": "ATE0\\12AT+MS=103,1\\12ATA\\12",
      "agetty_program": "/usr/local/bin/dialup"
    }
  ]
}
```

### Configuration Options

| Field | Description | Default |
|-------|-------------|---------|
| `name` | Instance name (unique identifier) | required |
| `sip_login` | SIP authentication (user:pass@server) | required |
| `pjsip_ipv6` | Use IPv6 for SIP | `false` |
| `modem_init_string` | Modem AT commands | `ATE0\12AT+MS=103,1\12ATA\12` |
| `agetty_program` | Program to run by agetty | `/usr/local/bin/dialup` |

## Usage

### Docker Compose

Mount your configuration file:

```yaml
services:
  dial:
    build: .
    volumes:
      - ./config.json:/etc/tel42dialup/config.json:ro
    devices:
      - /dev/net/tun:/dev/net/tun
    cap_add:
      - NET_ADMIN
```

### Configuration Validation

Test your configuration before deploying:

```bash
docker run --rm -v ./config.json:/etc/tel42dialup/config.json:ro tel42dialup dialup config-check
```

## How It Works

The `dialup supervisor` command manages all processes:
1. Starts `slmodemd` (the modem daemon)
2. Starts one `agetty` process for each configured instance
3. Monitors all processes and restarts them if they crash
4. Gracefully shuts down on SIGINT/SIGTERM

Each agetty instance receives the appropriate `SIP_LOGIN` and `PJSIP_IPV6` environment variables based on its configuration.

## LICENSE

AGPL-3.0
