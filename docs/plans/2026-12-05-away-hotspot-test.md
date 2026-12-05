# Away-from-home test over a phone hotspot

Status: owed [USER], at home, robot on the charger. Carries the one open item of `2026-11-07-public-wifi-security.md (docs/plans/)`.

| id | step | pass |
|---|---|---|
| 1 | Phone hotspot on (WPA2, mobile data, not home WiFi). `robot/wifi/wifi.sh add` — stdin line 1 SSID, line 2 password | exit 0 |
| 2 | `robot/wifi/wifi.sh list` | a `saved` + `seen` line for the hotspot; copy its `<ssid-hex>` |
| 3 | `robot/wifi/wifi.sh test <ssid-hex>`, then `robot/wifi/wifi.sh status` until it leaves `running:` | `ok:` — robot reached wire-pod from the hotspot and went back home |
| 4 | `robot/quiet/quiet.sh status` ≠ 3; `robot/wifi/wifi.sh switch <ssid-hex>`; "Hey Vector, what time is it?" | he answers over the hotspot |
| 5 | `robot/wifi/wifi.sh switch <home-ssid-hex>`; `robot/wifi/wifi.sh status` | `ok:` — back on home WiFi |

- Row 3 says the network is not saved → `robot/wifi/wifi.sh reboot` (boot sounds; refused under the sound lock), then row 3 again.
- Any row fails → stop, keep `robot/wifi/wifi.sh status` output and `journalctl -u wire-pod --since '<start>'`.
