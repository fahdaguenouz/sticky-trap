# Found in 27 minutes: my honeypot's first 24 hours

### A crypto-mining worm spreading for four years, bots hunting Telegram sessions and SMS modems, and a proxy hunter. All in day one.

![Cover](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/02-cover.png)

In the [first story](https://medium.com/@fahdaguenouz/i-built-a-honeypot-lab-on-a-student-budget-and-attackers-found-it-in-27-minutes-f46825b416d2)
I explained how I built a honeypot lab: fake servers put on the internet on
purpose, recording everything attackers do. This post is about **what
happened in its first 24 hours.**

Short version: the internet found it almost immediately, and within one day
it had received password guesses, a crypto-mining worm, bots looking for
Telegram accounts, and someone trying to use it as a proxy.

## The first day in numbers

The server was never published, linked or announced anywhere. Every
connection below came from someone **scanning the whole internet**.

- Time until the first web scan: **27 minutes**
- Time until the first SSH attacker: **35 minutes**
- SSH connections: **164**
- Logins the honeypot "accepted": **50**
- Commands typed in the fake shell: **19**
- Files dropped on the server: **4 uploads (3 different files)**
- Web requests: **587**
- Different attacker IP addresses: **140**

![SSH connections and web requests per hour during the first 24 hours](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/day1-hourly.png)

SSH attempts came in steadily, a handful every hour, day and night. The web
side was quiet except for two big automated scans.

## Who knocked on the door

![Top countries by number of unique attacker IPs on day 1](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/day1-top-countries.png)

The United States is far ahead, followed by the Netherlands, France and
Germany. **This doesn't mean these countries are "attacking".** Most scanners
run on rented cloud servers, and many attacking machines are themselves
hacked devices. The country only tells you where the machine sits, not who
controls it.

## The passwords they tried

![Most tried SSH usernames and passwords on day 1](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/day1-top-credentials.png)

Nothing clever here, and that's the point:

- `root` with an **empty password**, `admin`/`admin`, `root`/`ubuntu`: the
  defaults of freshly installed systems and cheap devices.
- Lists of **first names** used as both username and password, with a
  number added: `bridgett`/`bridgett1234`, `brookelyn`/`brookelyn12345`.
  These come from leaked password lists, where people often use their own
  name.

The SSH software they used gives them away as robots, not people: PuTTY
(38 connections), Go's SSH library (30), and the Nmap and ZGrab scanners
(11). Nobody was sitting at a keyboard; these are scripts that do this to
millions of addresses.

## What they did after "logging in"

My honeypot runs [Cowrie](https://github.com/cowrie/cowrie), which shows
attackers a fake Linux shell. They can type anything; nothing really runs.
Here are the real commands from day 1:

![Commands typed by bots in the fake shell on day 1](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/02-commands.png)

Every command has one of four goals:

1. **What machine is this?** Processor, network, running programs. The bot
   decides whether the machine is worth using.
2. **Is someone already mining here?** `grep '[Mm]iner'` looks for a rival's
   crypto-miner. A machine is only worth mining on if nobody else is.
3. **Anything valuable to steal?** This one surprised me:
   - `/ip cloud print` only works on **MikroTik routers**, a favourite botnet
     target.
   - The long `ls` and `locate D877F783D5D3EF8Cs` look for **Telegram
     Desktop's login data**. Stealing it lets someone take over a Telegram
     account without the password.
   - `/dev/ttyGSM*` and `/var/spool/sms` look for **SMS modems**. A machine
     that can receive SMS can be used to intercept **two-factor codes**.
4. **Install the worm.** More on that below.

`echo Hi | cat -n` is a tiny test of whether the shell behaves like a real
one. Some bots use tests like this to detect honeypots.

## Caught: a crypto-mining worm that has been spreading for four years

At 08:09 UTC on day 2 (about 14 hours in), a bot logged in, uploaded a 30 MB
file named **`sshd`** into a hidden folder, and started it with a long list
of IP addresses. Two hours later, **a different machine did exactly the same
thing** with the same file.

I never ran the file. I only computed its fingerprint (SHA-256 hash) and
looked it up on [VirusTotal](https://www.virustotal.com) and
[MalwareBazaar](https://bazaar.abuse.ch):

- **50 of 73 antivirus engines** flag it as a **cryptominer**.
- VirusTotal **first saw this exact file in April 2022**, and other
  honeypots were still catching it the week mine went online.
- It's written in Go, and its internal name is `panchansminingisland`.

All of that matches **Panchan**, a peer-to-peer botnet
[described by Akamai in 2022](https://www.akamai.com/blog/security-research/new-p2p-botnet-panchan).
It breaks into Linux servers by guessing SSH passwords, mines
cryptocurrency, and uses each victim to attack the next. No antivirus label
calls it "Panchan" by name, so this is my best match rather than a
certainty.

What the evidence suggests about how it works:

- **The name `sshd` is camouflage.** It's the name of the real SSH server,
  so it blends in among normal processes.
- **The list of IPs is most likely its "peers":** other infected machines it
  should contact. That's how a botnet works without a central server that
  could be shut down.
- **It arrived from two different machines**, which were probably victims
  themselves. That's what a worm looks like: every infected server becomes
  the next attacker.

The same day, another bot uploaded two **tiny programs** (348 and 512 bytes),
ran them and deleted them. They're harmless by themselves (0 detections). A
32-bit and a 64-bit version, one after the other, is a common way to find
out **which processor the victim has**, so the right malware build can
follow.

## Someone wanted a free proxy

37 times, bots asked my honeypot to **open connections to other machines**
for them: 36 to the same server on port 2535, and once to `google.com` (a
classic "does this proxy work?" test). Cowrie only *pretends* to forward
traffic, so nothing left my server. A real server with a weak password would
have become a relay, hiding the attacker's real address behind mine.

## The web side: hunting for forgotten files

The fake WordPress site got 587 requests. Almost none were about WordPress
itself:

- **Secret files** `/.env`, `/api/.env`, `/laravel/.env`, `/sendgrid.env`: Database passwords and API keys, especially e-mail service keys for spam
- **Path traversal** `/../../../../etc/passwd`, `?file=../../root/.aws/credentials`: Reading files outside the website, like cloud keys
- **Debug pages left on** `/phpinfo/`, Symfony `/_profiler`: Server settings and secrets
- **WordPress** `/wp-login.php`, `/xmlrpc.php`, `?rest_route=/wp/v2/users`: List usernames, then guess passwords
- **Backups** `/site.zip`: The whole website's source code
- **Routers** `/boaform/admin/login.asp`: A home-router admin page, a known botnet target

Most of these requests pretended to be Internet Explorer 7 or 10, browsers
nobody has used in years. Scanners fake a browser identity to look like
normal visitors, and many never update it.

## Even my real admin port was found

My real admin SSH access was on a different, unusual port, not the one the
trap uses. **It was probed within a day too**, including attempts to log in
as `root`. All failed: it only accepted my key. Moving SSH to an unusual port
reduces the noise, but **it doesn't hide anything**. Scanners check every
port. Since then, admin access is only possible through a private VPN.

## Indicators of compromise

For defenders who want to check their own logs:

- **SHA-256** `94f2e4d8d4436874785cd14e6e6d403507b8750852f7f2040352069a75da4c00`: Go SSH worm + cryptominer, Panchan-like (VirusTotal 50/73)
- **SHA-256** `e374a7ad447d2cf791ecae122894a51ba723901ea132e7fa16cd47c44e4a1769`: 64-bit processor probe
- **SHA-256** `f74a8b06db4f8f48f4a19ea5c01bade2a0dfb9290c4ed04a3f1a3eaa298a843d`: 32-bit processor probe
- **IP** `195.24.237.136`, `193.95.2.209`: Dropped the worm
- **IP** `192.42.116.42`: Dropped the probes
- **IP** `2.57.121.25`, `2.57.121.112`, `193.46.255.86`: Most frequent password guessers
- **IP:port** `62.210.131.144:2535`: Target of the proxy attempts

These IP addresses are often **hacked machines themselves**. They're listed
so defenders can block the traffic, not as an accusation against their
owners.

## What this means for you

1. **A new server is found in under an hour.** You don't need to be
   "interesting" to be attacked; every address on the internet is scanned.
2. **Default and simple passwords are taken over automatically,** with no
   human involved. Use SSH keys and turn off password login.
3. **A hacked server becomes an attacker.** The worm I caught came from
   machines that were most likely victims themselves.
4. **Never leave `.env` files, backups or debug pages on a public website.**
   They're among the very first things bots check.
5. **An unusual port is not a security measure.** Keys, firewalls and VPNs
   are.

**Next post:** two machines on two continents, sharing one password list,
attacking slowly to stay under the radar.

*Malware was examined by hash only: never run, opened or shared.
Credits: [Cowrie](https://github.com/cowrie/cowrie), VirusTotal,
MalwareBazaar (abuse.ch), Akamai's Panchan research. IP geolocation by
[DB-IP](https://db-ip.com) (CC BY 4.0).*

---

**Thanks for reading!** This is part 2 of my honeypot series. Part 1: [I built a honeypot lab on a student budget](https://medium.com/@fahdaguenouz/i-built-a-honeypot-lab-on-a-student-budget-and-attackers-found-it-in-27-minutes-f46825b416d2). Follow me to get the next one.

- 🌐 Portfolio: [fahd-aguenouz.vercel.app](https://fahd-aguenouz.vercel.app/)
- 💼 LinkedIn: [linkedin.com/in/fahdaguenouz](https://www.linkedin.com/in/fahdaguenouz/)
- 💻 GitHub: [github.com/fahdaguenouz](https://github.com/fahdaguenouz)
- 📝 Blog: [Sticky Trap](https://fahdaguenouz.github.io/sticky-trap/)

*Originally published on my blog, [Sticky Trap](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/found-in-27-minutes/).*