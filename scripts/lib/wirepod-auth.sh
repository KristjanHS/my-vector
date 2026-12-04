# shellcheck shell=bash
# wire-pod web API token for script callers (webui-auth D3). Source it, then: wp_auth_require; curl "${wp_auth[@]}" …
# The header line (Authorization: Bearer <token>) rides from a file via curl -H @file, so the token never reaches argv.
# wp_auth_header = WIREPOD_AUTH_HEADER, else <main checkout>/secrets/wirepod-auth.header (wire-pod writes it on first start).
# wp_auth = (-H @<file>) when the file is readable, else () — a caller that tolerates a missing token (quiet.sh) uses it as is;
# wp_auth_require exits 2 with a SETUP line when it is missing.
_wp_common=$(git -C "$(dirname "${BASH_SOURCE[0]}")" rev-parse --path-format=absolute --git-common-dir 2>/dev/null) ||
  _wp_common=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/.git # git refused (root on a user-owned repo): this checkout
wp_main=$(dirname "$_wp_common") # the main checkout (secrets/ lives there)
wp_auth_header=${WIREPOD_AUTH_HEADER:-$wp_main/secrets/wirepod-auth.header}
unset _wp_common
wp_auth=()
[[ -r $wp_auth_header ]] && wp_auth=(-H "@$wp_auth_header")
wp_auth_require() {
  ((${#wp_auth[@]})) && return 0
  echo "SETUP: no readable $wp_auth_header — start wire-pod once (it writes the token there) or set WIREPOD_AUTH_HEADER" >&2
  exit 2
}
