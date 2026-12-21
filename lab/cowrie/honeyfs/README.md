# honeyfs: files shown to attackers

Anything placed here is added to Cowrie's fake disk by `cowrie/build_fs.py`
(rebuild with `scripts/build-cowrie-fs.sh`).

In the live lab, this folder holds the **bait**: a believable admin user's
shell history, a backup script and config files with fake database passwords.
They are **not published yet**, because they would let bots recognise the trap.
They will be added here after the experiment ends (2027-01-16).

Ideas for your own bait:

- `home/<user>/.bash_history`: ordinary admin work (deploys, backups, apt upgrades)
- `home/<user>/.my.cnf`: a MySQL client config with a fake password
- `var/www/<site>/.env`: a web app config with fake keys

Rules: every secret must be fake, and every path must be consistent with the
rest of the persona (hostname, OS version, users).
