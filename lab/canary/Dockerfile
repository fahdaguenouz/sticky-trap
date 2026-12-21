# Trap 3: fake FTP / MySQL (MariaDB) / Redis / RDP services.
# They only log what attackers try (logins, commands) - there is no real
# service behind them, so nothing can actually be broken into.
FROM thinkst/opencanary:latest

COPY opencanary.conf /etc/opencanaryd/opencanary.conf

# Log directory owned by "nobody" so the container never needs root.
RUN mkdir -p /var/log/opencanary && chown 65534:65534 /var/log/opencanary

USER 65534:65534
# Run twistd directly instead of the "opencanaryd" wrapper: the wrapper
# calls sudo, which no-new-privileges (rightly) blocks. -n = foreground.
# Every port is above 1024 (FTP listens on 2121), so no root is needed.
ENTRYPOINT ["/opencanary/.venv/bin/twistd", "-noy", "/opencanary/.venv/bin/opencanary.tac", "--pidfile", "/tmp/opencanaryd.pid"]
CMD []
