# Nginx Whitelist Manager

Small web app to manage the IP addresses and CIDR ranges allowed to reach Nginx virtual hosts.
It stores records in SQLite and generates one `allow ...; deny all;` include file per domain.
Go backend (REST + SQLite), Svelte 5 + TypeScript + Tailwind frontend, single server, no agents.

## How Apply works

1. Load enabled domains and their enabled IPs from SQLite (deployment lock; a second Apply gets HTTP 409).
2. Render each include file and write it to a temporary file in the same directory.
3. Swap the files in with atomic `rename`.
4. Run `nginx -t`. On failure, restore every previous file and show the real nginx output.
5. Run `systemctl reload nginx`. On failure, restore the previous files.
6. Record the result in `deployments` and `audit_logs`.

Note on step order: `nginx -t` can only validate files that are in place, so the files are swapped in
*before* the test and rolled back on failure. Nginx reads its configuration only on reload, so the running
server never sees an untested file.

Rules worth knowing:
- Only enabled domains are managed. A disabled domain's include file is left untouched on disk.
- A managed domain with no active IPs gets just `deny all;` (Apply returns a warning).
- Domain include files must be `*.conf` files directly inside `WHITELIST_DIR`; nothing else is ever written.

## Layout

```
backend/    main.go, internal/{config,database,models,services,nginx,api}
frontend/   Svelte 5 app (src/{lib,components,routes,services,types})
deployment/ systemd/, sudoers/, nginx/
Makefile    make build | make release
```

## Development

Backend (Go 1.22+, run as a normal user, the app refuses to run as root):

```bash
cd backend
go mod tidy                     # first time only: resolves modernc.org/sqlite and x/crypto, writes go.sum
mkdir -p data/whitelist.d
export LISTEN_ADDR=127.0.0.1:8080 DATABASE_PATH=./data/nwm.db WHITELIST_DIR=$PWD/data/whitelist.d \
       COOKIE_SECURE=false USE_SUDO=false NGINX_BIN=/bin/true SYSTEMCTL_BIN=/bin/true \
       ADMIN_USERNAME=admin ADMIN_PASSWORD='change-me-please'
go run .
go test ./...
```

`/bin/true` stands in for nginx/systemctl so Apply works without Nginx. Point `NGINX_BIN` and `SYSTEMCTL_BIN`
at real binaries (with `USE_SUDO=true` if needed) to test against a real Nginx. The SQLite database and schema are
created automatically on first start.

Frontend (Node 20.19+ or 22):

```bash
cd frontend
npm install
npm run dev        # http://localhost:5173, proxies /api to 127.0.0.1:8080
npm run check      # svelte-check
```

## Production build

Build on a workstation or CI (Ubuntu 24.04's apt Node 18 is too old for Vite 8):

```bash
make release       # -> build/nwm (static binary), build/web/, build/nwm-release.tar.gz
```

## Install on Ubuntu 24.04

```bash
# 1. Packages and user
sudo apt update && sudo apt install -y nginx sudo
sudo useradd --system --home /var/lib/nginx-whitelist-manager --shell /usr/sbin/nologin nwm

# 2. Directories
sudo install -d -o nwm -g nwm -m 0750 /var/lib/nginx-whitelist-manager
sudo install -d -o nwm -g nwm -m 0755 /etc/nginx/whitelist.d
sudo install -d -m 0755 /opt/nginx-whitelist-manager /etc/nginx-whitelist-manager

# 3. Copy the release (from the machine that ran `make release`)
scp build/nwm-release.tar.gz server:/tmp/
sudo tar -xzf /tmp/nwm-release.tar.gz -C /opt/nginx-whitelist-manager --strip-components=0 nwm web
sudo tar -xzf /tmp/nwm-release.tar.gz -C /tmp deployment

# 4. Configuration (secrets live here, not in the unit file)
sudo cp .env.example /etc/nginx-whitelist-manager/env       # or copy it from the repo
sudo chown root:nwm /etc/nginx-whitelist-manager/env && sudo chmod 640 /etc/nginx-whitelist-manager/env
sudoedit /etc/nginx-whitelist-manager/env                   # set ADMIN_PASSWORD

# 5. Restricted sudo: exactly `nginx -t` and `systemctl reload nginx`
sudo install -m 0440 /tmp/deployment/sudoers/nginx-whitelist-manager /etc/sudoers.d/nginx-whitelist-manager
sudo visudo -cf /etc/sudoers.d/nginx-whitelist-manager

# 6. Service
sudo install -m 0644 /tmp/deployment/systemd/nginx-whitelist-manager.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now nginx-whitelist-manager
journalctl -u nginx-whitelist-manager -n 20 --no-pager      # expect "created initial admin user"

# 7. Remove ADMIN_PASSWORD from the env file, then restart
sudoedit /etc/nginx-whitelist-manager/env && sudo systemctl restart nginx-whitelist-manager

# 8. Reverse proxy for the UI (edit server_name and certificate paths first)
sudo install -m 0644 /tmp/deployment/nginx/whitelist-manager.conf /etc/nginx/sites-available/
sudo ln -s /etc/nginx/sites-available/whitelist-manager.conf /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
```

Manual checks before trusting it (as the service user):

```bash
sudo -u nwm sudo -n /usr/sbin/nginx -t
sudo -u nwm sudo -n /usr/bin/systemctl reload nginx
sudo -u nwm touch /etc/nginx/whitelist.d/.probe && sudo rm /etc/nginx/whitelist.d/.probe
```

## Protecting a virtual host

1. In the UI, add the domain (default file: `/etc/nginx/whitelist.d/<domain>.conf`) and its IPs.
2. Press **Apply changes**. This creates the include file.
3. Add the include line to the server block, then `sudo nginx -t && sudo systemctl reload nginx`:

```nginx
include /etc/nginx/whitelist.d/app.example.com.conf;
```

The Domains page has a button that copies this line. Add the line only after step 2: `nginx -t` fails if the file does not exist.
If Nginx sits behind a CDN or load balancer, `allow`/`deny` sees the proxy address unless you configure `real_ip`.

## Configuration

See `.env.example`. Variables: `LISTEN_ADDR`, `DATABASE_PATH`, `WHITELIST_DIR`, `STATIC_DIR`, `ADMIN_USERNAME`,
`ADMIN_PASSWORD` (first start only), `SESSION_TTL_HOURS`, `COOKIE_SECURE`, `USE_SUDO`, `NGINX_BIN`, `SYSTEMCTL_BIN`, `SUDO_BIN`.

Forgot the admin password: `sudo systemctl stop nginx-whitelist-manager`, run
`sudo -u nwm sqlite3 /var/lib/nginx-whitelist-manager/nwm.db 'DELETE FROM users;'`, set `ADMIN_PASSWORD` again, start the service.

## Security notes

- Runs as `nwm`; refuses to start as root. Writes only `*.conf` files directly inside `WHITELIST_DIR`.
- Commands are fixed in code (`nginx -t`, `systemctl reload nginx`); no request data reaches a command line. sudoers allows only those two.
- Addresses are parsed with `net/netip` (`/0` ranges, zones and IPv4-mapped ranges are rejected); domains and file names are validated by regex.
- Passwords: bcrypt. Sessions: random token, stored hashed, `HttpOnly` + `SameSite=Strict` cookie.
  State-changing requests need the per-session `X-CSRF-Token` header and a matching `Origin`.
- Login is limited to 5 failures per 10 minutes per client IP.
- `NoNewPrivileges` is off in the unit because sudo needs it; the other systemd hardening options are on.

## API

All responses are `{"data": ...}` or `{"error": {"message": "..."}}`. Auth uses the session cookie.

| Area | Endpoints |
| --- | --- |
| Auth | `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`, `PUT /api/auth/password` |
| Dashboard | `GET /api/dashboard`, `GET /api/settings` |
| IPs | `GET/POST /api/ips`, `GET/PUT/DELETE /api/ips/{id}` |
| Domains | `GET/POST /api/domains`, `PUT/DELETE /api/domains/{id}` |
| Nginx | `GET /api/nginx/status`, `GET /api/nginx/preview`, `POST /api/nginx/apply` (422 + real error on failure), `GET /api/nginx/history` |
| Audit | `GET /api/audit-logs?limit=&offset=&q=` |
| Health | `GET /api/healthz` |
