# tel42dialup

A containerized dial-up server built on
[D-Modem](https://github.com/D-Modem/D-Modem), the open V.92 softmodem.
It runs multiple concurrent dial-up instances, each with its own SIP
account and modem. The login prompt and caller menu are provided by
[D-Modem/login](https://github.com/D-Modem/login).

## How It Works

For every entry in `config.json`, the supervisor starts:

1. `dmodemd` — D-Modem's modem daemon, with SIP, the data pumps and the
   AT command set built in. It creates `/dev/ttyDM<n>` and registers the
   instance's SIP account. Each instance uses its own local SIP port.
2. `dialup line` — waits for `/dev/ttyDM<n>`, sends the decoded init
   string, and waits for the modem to answer a call. When `dmodemd`
   reports `CONNECT`, it starts `/usr/local/bin/dmodem-login`
   (D-Modem/login) on a private pty and bridges it to the call. When the
   call ends (`NO CARRIER`) or the login program exits, it ends the
   session and waits for the next call.

The supervisor monitors every process and restarts it if it exits.
Modem state (D-Modem's data file and NVRAM) is kept in
`/var/lib/dmodem`.

`dmodem-login` is a login and menu program that talks to the caller over
stdin/stdout; it does not open or initialize `/dev/ttyDM<n>` or send AT
commands. The Go program in `dialup/` builds the `dialup` binary, which
supervises `dmodemd` and starts one `line` process per instance. That
process owns `/dev/ttyDM<n>`, configures it, sends the modem init string,
and gives `dmodem-login` a pty only after the modem has answered the
call. This is why it does not use `getty`/`agetty`: a getty would start
the login program at boot or as soon as a `RING` result arrives, before
the call is in data mode.

The Go code is split by responsibility: `main.go` and the command files
handle the CLI, `internal/config` loads and validates the configuration,
`internal/supervisor` manages `dmodemd` and `line` processes,
`internal/line` implements the per-line call state machine, and
`internal/tty` wraps Linux pty and termios operations.

## Configuration

Configuration is read from `/etc/tel42dialup/config.json`:

```json
{
  "instances": [
    {
      "name": "provider1",
      "sip_login": "user1:pass1@sip1.example.com",
      "sip_port": 5060,
      "modem_init_string": "ATE0\\12AT+MS=103,1\\12ATS0=1\\12",
      "login_program": "/usr/local/bin/dmodem-login"
    },
    {
      "name": "provider2",
      "sip_login": "user2:pass2@sip2.example.com",
      "sip_port": 5061,
      "modem_init_string": "ATE0\\12AT+MS=103,1\\12ATS0=1\\12",
      "login_program": "/usr/local/bin/dmodem-login"
    }
  ]
}
```

### Configuration Options

| Field | Description | Default |
|-------|-------------|---------|
| `name` | Instance name (unique identifier) | required |
| `sip_login` | SIP authentication (`user:password@host`, or `anonymous`) | required |
| `sip_port` | Local SIP port for this instance | `5060 + index` |
| `sip_listen_addr` | Addresses/networks `dmodemd` listens on (`SIP_LISTEN_ADDR`) | all addresses |
| `sip_accept_from` | Hosts allowed to call this instance (`SIP_ACCEPT_FROM`) | registrar / any |
| `modem_init_string` | AT commands sent to the modem; `\12`-style octal escapes are decoded | `ATE0\12AT+MS=103,1\12ATS0=1\12` |
| `login_program` | Program started for each answered call | `/usr/local/bin/dmodem-login` |

`sip_login` accepts IPv6 hosts in brackets, for example
`user:pass@[2001:db8::1]`. D-Modem uses IPv6 automatically when it is
available.

Every instance needs a unique `sip_port`. If `sip_port` is omitted, the
first instance uses 5060, the second 5061, and so on.

### Login and Menu

The image ships a default D-Modem/login setup:

- `/etc/asterisk/dmodem-login.conf` — greeting, prompts, guest access
  and the menu. The banner is `/etc/issue.dial`. By default the menu
  contains a `hello-world` item that prints a greeting; it is visible to
  guests and returns to the menu afterwards.
- `/etc/asterisk/dmodem-login.users` — bcrypt user hashes, one
  `user:hash` per line. It is empty by default, so only the `guest`
  account can log in.
- `/var/lib/dmodem-login` — D-Modem/login state and its log file.

To add real accounts, mount your own config and user file (or build them
into a derived image), generate a hash and append it to the user file:

```bash
docker exec -it dial-server dmodem-login -hash
```

The container builds D-Modem/login without PAM, so `auth = system` is
not available. Use `auth = file` (the default), `ldap` or `sql`. See
the [D-Modem/login configuration
docs](https://github.com/D-Modem/login/blob/main/docs/configuration.md)
for all menu, terminal and authentication options.

Incoming calls are answered automatically when the init string contains
`ATS0=n` with a non-zero value. The default init string sets `ATS0=1`.
If no `S0` command is present, `ATS0=1` is appended automatically. Set
`ATS0=0` to disable auto-answer. Leave result codes in verbose mode: the
line process waits for the `CONNECT` result, so `ATV0` and `ATQ1` are not
supported.

## Usage

### Docker Compose

Mount your configuration file:

```yaml
services:
  dial:
    build: .
    network_mode: host
    volumes:
      - ./config.json:/etc/tel42dialup/config.json:ro
      # Optional: customize the login and menu.
      # - ./dmodem-login.conf:/etc/asterisk/dmodem-login.conf:ro
      # - ./dmodem-login.users:/etc/asterisk/dmodem-login.users:ro
    cap_add:
      - SYS_NICE
    ulimits:
      memlock:
        soft: -1
        hard: -1
```

`network_mode: host` is required for SIP and RTP media. `SYS_NICE` and
the unlimited `memlock` limit let `dmodemd` use realtime scheduling and
locked memory, which V.34 and V.92 need for stable sample timing. The
modem still runs if realtime scheduling is unavailable.

### Configuration Validation

Test your configuration before deploying:

```bash
docker run --rm -v ./config.json:/etc/tel42dialup/config.json:ro \
  --entrypoint /usr/local/bin/dialup tel42dialup config-check
```

### Building D-Modem and D-Modem/login

The Dockerfile clones and builds D-Modem and D-Modem/login directly from
their GitHub repositories.

## Commands

```text
dialup [line|config-check|supervisor]

  line                 manage /dev/ttyDM<n> and run the login program per call
  config-check [path]  validate the configuration file
  supervisor [path]    manage dmodemd and line processes
```

## LICENSE

AGPL-3.0
