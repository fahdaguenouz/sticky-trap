# Two bots on opposite sides of the world attacked my server with the same password list

### A machine in Malaysia and one in Brazil guessed slowly for three and a half days to stay under the radar. A stray Windows character gave the attacker away.

![Cover](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/03-cover.png)

In the [last story](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/found-in-27-minutes/)
my honeypot caught a crypto-mining worm in its first day. On the evening of
day 2, something quieter started. It didn't look dangerous at first: **two
machines, each guessing one SSH password every minute or two.**

It went on for three and a half days. By the end they had made **4,413
guesses**, and the way they did it shows a trick worth knowing about.

## Ten times the normal traffic, from two machines

My honeypot usually sees between 4 and 17 SSH connections an hour. In the
hour starting 21:00 UTC on December 18, it saw **67**. Almost all of them
came from two addresses:

**Bot A**

- IP address: `202.165.25.8`
- Location / network: Malaysia, an internet provider
- Username it tried: `root`
- Started (UTC): Dec 18, 20:51
- Stopped: Dec 20, 08:46
- Guesses: 2,188

**Bot B**

- IP address: `177.75.235.46`
- Location / network: Brazil, an internet provider
- Username it tried: `ubuntu`
- Started (UTC): Dec 18, 20:53
- Stopped: Dec 22, 08:56
- Guesses: 2,225


Both addresses belong to ordinary internet providers, not data centres.
That suggests these are **hacked home or office devices** (routers, cameras,
small servers) being used by someone else. I can't prove that from my logs
alone, but it's the usual pattern.

## Why I think they're the same operation

**1. They started two minutes apart.** Bot A at 20:51, Bot B at 20:53.

**2. They used the same password list, in the same order.** Here are their
real guesses, side by side:

![The two bots' password guesses side by side](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/03-two-bots.png)

The list is the same: an empty password, then a strange first entry, then
`0001`, `0002`, `0003` … all the way to `0037`, then variations of `root`:
`root$`, `root!@#$`, `root1`, `root123` … Bot A tries them with the username
`root`, Bot B with `ubuntu`. Splitting one list across two usernames and two
machines covers more ground without either machine looking busy.

**3. They ran the same check after logging in.** My honeypot accepted
almost any password at that time, so both bots "got in" many times. Every
time, they typed the same thing:

```
$ echo xsec
xsec
```

`echo` just prints its text back. If the server answers `xsec`, the bot
knows it has a working shell and can come back later. Only these two
addresses ran `echo xsec` in my whole dataset. I found no public report
linking this exact string to a known botnet, so for now I treat it as this
group's signature.

**One thing that is *not* evidence:** both bots had the same SSH "fingerprint"
(a hash of how the client starts the connection, called HASSH). That sounds
convincing, but six other addresses in my logs share it, including the two
machines that dropped the worm in post 2. It's simply the fingerprint of the
**standard SSH library in the Go programming language**. It tells you "a Go
program", not "the same attacker". Easy to over-read, so worth saying.

## "Low and slow": hiding in plain sight

![Password guesses per hour from the two bots over three and a half days](https://fahdaguenouz.github.io/sticky-trap/assets/images/posts/03-wave.png)

Look at the blue line. **Bot B made about 27 guesses every single hour, for
85 hours**, like a metronome. That's one guess every two minutes or so, each
on a fresh connection.

Why so slow? Many basic protections, like **fail2ban**, a popular tool that
blocks an IP address after too many failed logins, only react to a burst:
for example, "5 failures within 10 minutes". A bot that waits two minutes
between attempts may never trip that alarm. Splitting the work over two
machines halves the rate again.

This is called a **"low and slow"** attack. Each machine looks almost
harmless on its own. You only see the attack when you look at the total, or
notice two addresses walking through the same list.

Bot A behaved differently: it **sped up** from about 36 to 83 guesses an
hour, then stopped completely after 36 hours. Maybe it was cleaned up, maybe
its owner rebooted it, maybe it was given another target. Bot B carried on
alone for two more days.

## The Windows clue

The first password in their list wasn't `00099`. It was this:

```
\xef\xbb\xbf00099
```

Those three bytes, `EF BB BF`, are called a **byte order mark (BOM)**. It's
an invisible marker that some Windows editors, Notepad included, add to the
start of a text file. You never see it on screen. But a program that reads
the file without expecting it treats those bytes as part of the first line,
so they ended up glued to the first password.

So the attacker most likely **wrote or edited their password list on
Windows**, then loaded it into a bot running on Linux devices. It doesn't
identify anyone, but it's a nice example of how tiny mistakes leak
information about an attacker's tools, and it makes that list easy to
recognise in other people's logs.

## What changed when I made the honeypot stricter

At first my honeypot accepted almost any password for `root`. That's
realistic for *nothing*: no real server works that way, and some bots test
for it. That evening I switched to a more believable setup, where only a few
common weak passwords work and everything else is refused, like a real,
badly managed server.

You can see the change in the logs within three minutes:

- **21:44:30** A: `root321` — accepted (old setup, last seconds)
- **21:47:09** A: `root5321` — **refused**
- **21:47:37** B: `0017` — **refused**

The bots didn't notice and didn't care. They kept walking through their list
for days, and Bot A only stopped much later. That fits a fully automated
tool: it doesn't read the answers, it just ticks off the list and reports
back any password that works.

## Indicators of compromise

- **IP** `202.165.25.8`: Bot A: `root` guesses, Dec 18–20
- **IP** `177.75.235.46`: Bot B: `ubuntu` guesses, Dec 18–22
- **Command** `echo xsec`: Post-login check used only by this pair
- **Password** `\xef\xbb\xbf00099`: First list entry with a UTF-8 BOM
- **HASSH** `98ddc5604ef6a1006a2b49a58759fbe6`: Go's SSH library. Common, **not** specific to this group

As always, these addresses are probably **hacked devices**. They're listed so
defenders can recognise the pattern, not as an accusation against their
owners.

## What this means for you

1. **A slow attack is still an attack.** If your only defence is "block
   after 5 failures in 10 minutes", a patient bot will walk right past it.
   Add longer windows, like "20 failures in a day", or better, make guessing
   pointless.
2. **Make guessing pointless: use SSH keys and turn off password login.**
   Then it doesn't matter whether a bot tries 4,000 passwords or 4 million.
3. **Never leave `root` or `ubuntu` with a simple password.** Those are
   exactly the two accounts this pair targeted, and `0001`-style passwords
   are among the first things they try.
4. **Your own device could be "Bot A".** Routers, cameras and NAS boxes with
   default passwords are the machines that end up doing this to others.
   Change default passwords and keep firmware updated.
5. **Look at totals, not single IPs.** Two quiet addresses using the same
   list are one loud attack. That's exactly what a SOC's detection rules try
   to catch.

**Next post:** I opened Telnet, and a Mirai botnet moved in. Traffic grew
about 100 times.

*Data: my own honeypot logs (Cowrie), December 18–22, 2026. IP locations by
[DB-IP](https://db-ip.com) (CC BY 4.0).*

---

**Thanks for reading!** This is part 3 of my honeypot series. Follow me to get the next one.

- 🌐 Portfolio: [fahd-aguenouz.vercel.app](https://fahd-aguenouz.vercel.app/)
- 💼 LinkedIn: [linkedin.com/in/fahdaguenouz](https://www.linkedin.com/in/fahdaguenouz/)
- 💻 GitHub: [github.com/fahdaguenouz](https://github.com/fahdaguenouz)
- 📝 Blog: [Sticky Trap](https://fahdaguenouz.github.io/sticky-trap/)

*Originally published on my blog, [Sticky Trap](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/low-and-slow/).*