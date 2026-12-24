# I built a honeypot lab on a student budget, and attackers found it in 27 minutes

### Three traps, one small cloud server, and every attack recorded. Here is how I built it.

![Cover](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/01-cover.png)

On December 17, 2026, at 18:35 UTC, I put a small server on the internet. I told **nobody** about it: no website linked to it, no domain name, no announcement.

**27 minutes later, the first scanner arrived. Eight minutes after that, someone tried to log in as root.**

This is the first story in a series about that server. It's a **honeypot**, a machine built to be attacked, and I'm recording everything it sees for 30 days. This story explains what I built and why. The next ones are about what I caught.

## What is a honeypot?

A honeypot is a computer put online **on purpose to be attacked**.

Picture a shop that puts a fake cash register near the door, filled with nothing and watched by hidden cameras. Any thief who goes for it gets filmed, the shop loses nothing, and it learns how thieves operate.

A honeypot works the same way, with one big advantage: **nobody legitimate has a reason to connect to it.** It isn't advertised and offers no real service, so there's no "normal" traffic to filter out. Every connection is a scanner, a bot or an attacker.

There are two kinds:

- **Low/medium interaction (mine):** a *simulation*. The login, the shell and the services are fake. Commands are recorded but **never actually run**. Low risk.
- **High interaction:** a real, vulnerable machine, closely watched. High risk, because the attacker really controls it.

With nobody watching the server 24/7, I chose simulation.

## The budget problem

My budget was zero, so the plan was a free cloud server.

- **Oracle Cloud's free tier** looked perfect on paper, but the free machines were "out of capacity" in my region, and the alternative asked for a card deposit I didn't have.
- **Azure for Students** worked: free credit with a student e-mail and no card. I used the smallest practical machine, **1 GB of RAM** running Ubuntu, which costs a few dollars a month in credit.

1 GB of RAM is tiny, and that shaped every decision: everything had to be light.

## The architecture

![How the lab is built: three traps on a small cloud server, analysis on my laptop](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/01-architecture.png)

The server runs **only the traps**. All the analysis happens on my own laptop, which pulls the logs when I choose. The server never connects to me.

## Trap 1: Cowrie, a fake Linux server (SSH and Telnet)

[Cowrie](https://github.com/cowrie/cowrie) is an open-source honeypot that pretends to be a Linux server. Attackers can log in, get a shell, type commands and even download malware, but **the shell is fake**:

- `uname -a` returns a pre-written answer.
- `ls` and `cat` read a fake disk (a snapshot stored in one file).
- `wget` really downloads the file, but Cowrie only **stores it and records its fingerprint**. It never runs it.

**Out of the box, Cowrie is easy to spot.** Its default hostname and user are well known, and it accepts almost any password for root. Bots check for exactly that: if a random password like `root:YyIoZXfu` works, it's a honeypot.

So I gave it a **costume**: a believable server for a fictional small company, with a consistent operating system everywhere you look (SSH banner, kernel, `/etc/os-release`), a real-looking admin user with a shell history, and **bait files** containing fake database passwords. Only common weak passwords "work" now, like on a real badly-managed server. I'll share the exact disguise when the experiment ends; publishing it now would help bots recognise it.

## Trap 2: a fake WordPress site, written in Go

WordPress powers about 40% of the web, so bots constantly hunt for WordPress login pages and forgotten config files. I wrote a small fake WordPress site in **Go**, about 340 lines using only the standard library:

- `/wp-login.php`: a real-looking login form. Every password is "incorrect", and I record the username and password.
- `/xmlrpc.php`: WordPress's XML-RPC endpoint, a brute-force favourite. Every login fails.
- `/.env`: **bait**, a "leaked" config file full of fake secrets. I record who comes for it.
- Anything else gets an Apache-style 404 page, and I record the path they probed.

The visitor is hostile by definition, so the code is defensive:

- request bodies are capped at 64 KB and every logged value is truncated
- timeouts stop slow-connection attacks
- HTML escaping stops script injection through the login form

It runs in an **11 MB container with no shell and no tools**, as an unprivileged user, and uses about 5 MB of RAM.

## Trap 3: OpenCanary, fake doors for databases and Remote Desktop

[OpenCanary](https://github.com/thinkst/opencanary) imitates the first few messages of many services. I enabled four that attackers love:

- **FTP (port 21):** file shares and stolen website files.
- **MySQL (3306):** data to steal or ransom.
- **Redis (6379):** often left without a password, and abusable to take over a server.
- **Remote Desktop, RDP (3389):** the classic way in for ransomware gangs.

If Cowrie is a whole fake house, OpenCanary is **a row of fake front doors with cameras**: I see who tries the handle and which key they use, but the doors never open.

## Not becoming part of the problem

A honeypot that gets *really* hacked becomes a weapon against others. That was my biggest worry, so:

- **Every trap runs in a locked-down container:** no Linux privileges, no way to become root, memory and process limits, read-only filesystems where possible.
- **The real admin access is hidden.** It isn't reachable from the internet at all, only through a private VPN.
- **Outbound traffic is restricted** at the cloud firewall. The server can resolve names, fetch updates and sync its clock. It can't send spam, scan other machines, or act as a proxy (which bots tried on day one).
- **Malware is never run or opened.** I only look up its SHA-256 fingerprint on VirusTotal and MalwareBazaar.
- **No hacking back.** I observe, nothing more.

## Seeing it: a free mini-SIEM on my laptop

Raw logs are thousands of JSON lines, so I built a small analysis stack with three free tools from Grafana Labs. Together they do the core job of a SIEM, the main tool of a security operations centre (SOC):

- **Alloy** reads the logs from all three traps, converts them to one common format, drops my own test traffic, and adds the **country and network** of each attacker IP (free DB-IP data).
- **Loki** stores the logs and answers queries.
- **Grafana** turns the queries into dashboards.

Here's the map for the **first 24 hours**. Each dot is a country that sent at least one attacker:

![World map of attacker countries during the first 24 hours](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/day1-map.png)

And the activity hour by hour:

![SSH connections and web requests per hour during the first 24 hours](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/day1-hourly.png)

SSH attacks never stop: a handful every hour, all night long. The web side is quieter, apart from two large automated scans that sent **hundreds of requests in a single hour**.

All the code and configuration are public on [GitHub](https://github.com/fahdaguenouz/sticky-trap/tree/main/lab), with the disguise replaced by placeholders until the experiment ends.

## What's next

In the next stories:

1. **My server was 14 hours old when a worm moved in:** the first 24 hours in detail. The passwords bots tried, the commands they typed, and a crypto-mining worm that installed itself.
2. **Low and slow:** two machines on two continents sharing one password list.
3. **I opened Telnet and a botnet moved in:** traffic grew about 100×.

The lesson already fits in one sentence: **a new server is found within minutes, so it must be secure before it goes online, not after.**

---

**Thanks for reading!** Follow me here on Medium to get the next story in the series.

- 🌐 Portfolio: [fahd-aguenouz.vercel.app](https://fahd-aguenouz.vercel.app/)
- 💼 LinkedIn: [linkedin.com/in/fahdaguenouz](https://www.linkedin.com/in/fahdaguenouz/)
- 💻 GitHub: [github.com/fahdaguenouz](https://github.com/fahdaguenouz) (the lab code is in [sticky-trap](https://github.com/fahdaguenouz/sticky-trap))
- 📝 Blog: [Sticky Trap](https://fahdaguenouz.github.io/sticky-trap/)

*This story was originally published on my blog, [Sticky Trap](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/building-a-honeypot-lab/).*

*Credits: Cowrie, OpenCanary, Grafana Loki, Alloy and Grafana. IP geolocation by DB-IP (CC BY 4.0). Map tiles © OpenStreetMap contributors.*
