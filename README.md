# Sticky Trap: honeypot diaries

The blog: **https://fahdaguenouz.github.io/sticky-trap/**

I'm running honeypots (fake servers built to be attacked) on the internet for
30 days, from December 17, 2026 to January 16, 2027, and writing about who
attacks and how.

## Posts

| # | Title |
|---|---|
| 1 | [I built a honeypot lab on a student budget](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/building-a-honeypot-lab/) |
| 2 | [My server was 14 hours old when a worm moved in](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/found-in-27-minutes/) |
| 3 | [Two bots on opposite sides of the world attacked my server with the same password list](https://fahdaguenouz.github.io/sticky-trap/honeypot-diaries/low-and-slow/) |

## The lab code

The honeypot code and configuration are in [`lab/`](lab/): three traps
(Cowrie, a fake WordPress site in Go, OpenCanary), the Grafana/Loki/Alloy
dashboard and the helper scripts. See [lab/README.md](lab/README.md).

## How this repository works

This is a [Jekyll](https://jekyllrb.com) site, published automatically by
GitHub Pages:

- `_posts/`: one Markdown file per article, named `YYYY-MM-DD-title.md`
- `_pages/`: fixed pages (About)
- `assets/images/`: images used in the posts
- `_design/`: the HTML templates used to make cover images and diagrams
  (not part of the site)
- `_config.yml`: site settings (title, theme, author)
- `lab/`: the honeypot lab itself (not part of the website)

Theme: [Minimal Mistakes](https://github.com/mmistakes/minimal-mistakes)
(dark skin).

## Credits

[Cowrie](https://github.com/cowrie/cowrie) ·
[OpenCanary](https://github.com/thinkst/opencanary) ·
[Grafana, Loki and Alloy](https://grafana.com/oss/) · IP geolocation by
[DB-IP](https://db-ip.com) (CC BY 4.0) · Map tiles ©
[OpenStreetMap](https://www.openstreetmap.org/copyright) contributors.

Content © Fahd Aguenouz. Text licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/): you may share it,
with credit.
