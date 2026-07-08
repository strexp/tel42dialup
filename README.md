# tel42dialup

A containerized dial-up server.

## Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `SIP_LOGIN` | SIP authentication | |
| `PJSIP_IPV6` | Set to 1 if use IPv6 | |
| `MODEM_INIT_STRING` | Modem AT commands | `ATE0\12AT+MS=103,1\12ATA\12` |
| `AGETTY_PROGRAM` | Program to run by agetty | `/usr/local/bin/dialup` |

## LICENSE

AGPL-3.0
