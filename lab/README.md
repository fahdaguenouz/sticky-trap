# The lab: how Sticky Trap is built

This folder holds the code and configuration of the honeypot lab described
in the blog post
[I built a honeypot lab on a student budget](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/building-a-honeypot-lab/).

> **Published while the experiment is running.** The fake server's disguise
> (hostname, company name, bait files) has been replaced with placeholders
> (`my-web-01`, "Example Corp"). The real one will be published after
> 2027-01-16. Every password and key in this folder is fake.

## What's inside

```
lab/
├── docker-compose.yml        the three traps (local test: listen on 127.0.0.1 only)
├── docker-compose.prod.yml   production overlay: the real ports 22, 23, 80, 21, 3306, 6379, 3389
├── cowrie/                   trap 1: fake Linux server over SSH + Telnet
│   ├── build_fs.py           builds the fake disk (renames the default user/hostname, adds bait)
│   ├── honeyfs/              files added to the fake disk
│   └── userdb.txt            which username/password pairs "work"
├── web/                      trap 2: fake WordPress site, written in Go
├── canary/                   trap 3: OpenCanary (fake FTP, MySQL, Redis, RDP)
├── dashboard.yml             analysis stack: Loki + Alloy + Grafana (runs on the laptop)
├── dashboard/
│   ├── alloy/config.alloy    reads the 3 log formats, maps them to one format, adds GeoIP
│   ├── loki/loki.yaml        log storage
│   └── grafana/              provisioned data source + the dashboard (33 panels)
├── scripts/
│   ├── build-cowrie-fs.sh    rebuild the fake disk (inside the Cowrie image, no network)
│   ├── pull-logs.sh          copy the latest logs from the server over SSH
│   ├── start.sh              one command: load SSH key, start dashboard, start the pull button
│   ├── refresh-server.py     tiny local web page with a "pull new logs" button
│   ├── check-server.sh       read-only health check: containers, outbound firewall, memory
│   ├── malware-lookup.py     look up captured files by SHA-256 on MalwareBazaar + VirusTotal
│   └── update-geoip.sh       download the free DB-IP country/ASN databases
└── .env.example              settings: IPs to hide from the dashboard, API keys
```

## Architecture

```
                    Internet (bots, scanners, attackers)
             │                      │                         │
     22 (SSH), 23 (Telnet)       80 (HTTP)     21, 3306, 6379, 3389
             ▼                      ▼                         ▼
┌──────────────────────── Cloud VM (honeypots only) ─────────────────────────┐
│   ┌──────────────────┐   ┌──────────────────┐   ┌──────────────────────┐   │
│   │ Cowrie           │   │ web trap (Go)    │   │ OpenCanary           │   │
│   │ fake Debian 12 + │   │ fake WordPress + │   │ fake FTP, MySQL,     │   │
│   │ fake shell       │   │ fake login       │   │ Redis, RDP logins    │   │
│   └────────┬─────────┘   └────────┬─────────┘   └──────────┬───────────┘   │
│            ▼                      ▼                        ▼               │
│      cowrie.json              web.json             opencanary.json         │
│   Real admin SSH: private port, VPN only, key-only                         │
└────────────────────────────────────────────────────────────────────────────┘
                                   │
                    manual pull over SSH, only when I choose
                                   ▼
               My laptop: Alloy → Loki → Grafana dashboard
```

## Try it locally (safe: nothing is exposed)

Needs Docker with the Compose plugin. In the default file every trap listens
on `127.0.0.1` only.

```bash
cd lab
cp .env.example .env
./scripts/build-cowrie-fs.sh          # build the fake disk (once)
docker compose up -d --build

# attack yourself
ssh -p 2222 root@localhost            # try password: admin
telnet localhost 2323
curl http://127.0.0.1:8080/wp-login.php

# see it on the dashboard
mkdir -p logs/cowrie logs/web logs/canary
docker cp sticky-trap-ssh:/cowrie/cowrie-git/var/log/cowrie/. logs/cowrie/
docker cp sticky-trap-web:/data/web.json logs/web/
docker cp sticky-trap-canary:/var/log/opencanary/opencanary.json logs/canary/
./scripts/update-geoip.sh             # optional: country/network per IP
docker compose -f dashboard.yml up -d # then open http://127.0.0.1:3000
```

## Deploying it for real: read this first

- **Move your real SSH first** to another port, reachable only through a VPN,
  with key-only login. The trap takes port 22.
- **Restrict outbound traffic** at the cloud firewall (allow only DNS,
  HTTP/HTTPS, NTP and your VPN), so a compromised trap can't attack others.
  `scripts/check-server.sh` verifies it.
- **Never run captured files.** Look them up by hash only
  (`scripts/malware-lookup.py`).
- **Check your local law** about running honeypots and storing attacker
  data, and never "hack back".

Then start with both files:

```bash
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

## Credits

[Cowrie](https://github.com/cowrie/cowrie) ·
[OpenCanary](https://github.com/thinkst/opencanary) by Thinkst ·
[Grafana, Loki, Alloy](https://grafana.com/oss/) · IP data by
[DB-IP](https://db-ip.com) (CC BY 4.0).
