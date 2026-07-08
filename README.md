# JCloud

A modern self-hosted cloud storage platform for securely managing, sharing, and organizing files. 

JCloud provides a powerful, clean, and minimal web interface to access your files from anywhere, customize access with robust user permissions, and securely share links with others. It feels similar to Google Drive, Dropbox, and Nextcloud, but is lightweight and packaged as a single binary or Docker container.

---

## Features

- **File Management**: Upload, download, create, delete, copy, move, rename, and search files and directories.
- **Rich Previews**: Built-in support for viewing images, playing videos, reading EPUBs, rendering PDFs, viewing archives, and editing code/text.
- **Remember Me Support**: Seamless persistent authentication session management.
- **User Management**: Multi-user support with custom permissions, home directories, and virtual scopes.
- **Command Runner**: Execute predefined shell scripts or hooks triggered by user actions.
- **Fast and Lightweight**: Powered by a Go backend and a highly optimized Vue 3 / Vite frontend.

---

## Installation

### Single Binary
JCloud is packaged as a single static binary. You can build it from source or download a release binary.

```bash
# Initialize database
./jcloud config init

# Create the initial admin user (username: admin, password: admin_password)
./jcloud users add admin admin_password --perm.admin

# Start the server (default port is 8080)
./jcloud -d ./jcloud.db
```

---

## Docker

Deploy JCloud quickly using Docker:

```bash
docker run -d \
  --name jcloud \
  -p 8080:80 \
  -v /path/to/srv:/srv \
  -v /path/to/database:/database \
  -v /path/to/config:/config \
  jcloud/jcloud:latest
```

---

## Docker Compose

Save this as `compose.yaml` to run JCloud along with an optimized Redis cache:

```yaml
services:
  jcloud:
    container_name: jcloud
    image: jcloud/jcloud:latest
    networks:
      - jcloud
    ports:
      - 8080:80
    volumes:
      - /path/to/data:/srv
      - /path/to/database:/database
      - /path/to/config:/config
    environment:
      - JCLOUD_REDIS_CACHE_URL=redis://default:jcloud@redis:6379
    restart: unless-stopped

  redis:
    container_name: redis
    image: redis:latest
    networks:
      - jcloud
    command:
      - sh
      - -c
      - |
        cat > /tmp/users.acl <<EOF
        user default on >jcloud ~* +@all
        EOF
        redis-server --aclfile /tmp/users.acl
    restart: unless-stopped

networks:
  jcloud:
```

---

## Reverse Proxy

To expose JCloud securely under a domain name, configure a reverse proxy such as Nginx or Caddy.

### Nginx Configuration
```nginx
server {
    listen 80;
    server_name jcloud.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Enable websocket support for commands/terminal
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

---

## Cloudflare Tunnel

To expose your local JCloud instance to the public internet securely without opening firewall ports, use a Cloudflare Tunnel:

1. Install `cloudflared` on your host.
2. Login to Cloudflare:
   ```bash
   cloudflared tunnel login
   ```
3. Create a tunnel:
   ```bash
   cloudflared tunnel create jcloud-tunnel
   ```
4. Configure the tunnel in `~/.cloudflared/config.yml`:
   ```yaml
   tunnel: <TUNNEL_ID>
   credentials-file: /home/user/.cloudflared/<TUNNEL_ID>.json

   ingress:
     - hostname: jcloud.example.com
       service: http://localhost:8080
     - service: http_status:404
   ```
5. Route DNS traffic to the tunnel:
   ```bash
   cloudflared tunnel route dns jcloud-tunnel jcloud.example.com
   ```
6. Run the tunnel:
   ```bash
   cloudflared tunnel run jcloud-tunnel
   ```

---

## Usage

1. Open your browser and navigate to `http://localhost:8080` (or your reverse proxy/Cloudflare URL).
2. Log in using the default admin credentials.
3. Update your administrator password immediately in the **Settings** panel.
4. Add new users, customize scopes, select light/dark themes, and manage your cloud storage space!

---

## Screenshots Placeholders

### Login Screen
![JCloud Login Screen Placeholder](https://github.com/jcloud/jcloud/raw/main/branding/banner.png)

### Dashboard
![JCloud Dashboard Placeholder](https://github.com/jcloud/jcloud/raw/main/branding/banner.png)

---

## Contributing

We welcome contributions to JCloud! Please read our [contributing guidelines](CONTRIBUTING.md) to get started.

---

## License

[Apache License 2.0](LICENSE) © JCloud Contributors
