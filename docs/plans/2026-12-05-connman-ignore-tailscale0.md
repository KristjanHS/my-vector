# connman leaves tailscale0 alone

Status: rows 1–2 in code; row 3 (live, after `make ship`) owed. Cause and both proof runs: commit `1e80500`.

| id | ruling | edit site |
|---|---|---|
| 1 | connmand starts with `-I tailscale0`: a drop-in `connman.service.d/myvector-tailscale.conf` (`ExecStart=` then `ExecStart=/usr/sbin/connmand -n -I tailscale0`), `systemctl daemon-reload`, no connman restart | `robot/tailscale/apply.sh`, next to the `myvector-tailscaled` unit write |
| 2 | host test: the drop-in is written once, a second run changes nothing, a changed text is rewritten | `robot/tailscale/tests/apply.sh` |
| 3 | live, robot on the home LAN, after `make ship` [USER ask]: over LAN ssh `systemctl restart connman; sleep 5; ip -o -4 addr show tailscale0 \| grep -q inet`, then `robot/tailscale/doctor.sh` exits 0 | robot |

- Row 3 fails → `robot/tailscale/doctor.sh --heal`, keep its `was:` line.
