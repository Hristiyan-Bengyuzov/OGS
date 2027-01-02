#!/usr/bin/env bash
# Starts OGS for local development on Linux or macOS: MinIO, the API, the Stripe webhook listener (once a test key is set)
# and the frontend. Ctrl+C stops everything this script started. See SETUP.md for the first-time setup. On Windows use dev.ps1.

set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
backend="$root/backend"
frontend="$root/frontend"
tools="$backend/.tools"
env_file="$backend/.env"
names=()
pids=()

step() { printf '\033[36m==> %s\033[0m\n' "$1"; }
fail() { printf '\033[31m%s\033[0m\n' "$1" >&2; exit 1; }

# Reads one value without running the file as a script: the values contain characters such as & and {}.
setting() { sed -n "s/^[[:space:]]*$1=//p" "$env_file" | tail -n 1 | tr -d '\r' | sed 's/[[:space:]]*$//'; }

# Vite may listen on IPv6 localhost only, so both addresses are tried.
port_open() { (: </dev/tcp/127.0.0.1/"$1") 2>/dev/null || (: </dev/tcp/::1/"$1") 2>/dev/null; }

# Prints the path of a tool in backend/.tools, or of one that is installed on the system.
find_tool() {
  if [ -x "$tools/$1" ]; then echo "$tools/$1"; else command -v "$1" || true; fi
}

remember() { names+=("$1"); pids+=("$!"); }

wait_port() {
  local port=$1 name=$2 pid=${3:-}
  for _ in $(seq 60); do
    if port_open "$port"; then return; fi
    if [ -n "$pid" ] && ! kill -0 "$pid" 2>/dev/null; then fail "$name stopped right after starting. Its messages are above."; fi
    sleep 0.5
  done
  fail "$name did not start listening on port $port within 30 seconds."
}

stop_all() {
  trap - EXIT INT TERM HUP
  for pid in ${pids[@]+"${pids[@]}"}; do kill "$pid" 2>/dev/null || true; done
  wait 2>/dev/null || true
}
trap stop_all EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

for tool in go node npm; do
  command -v "$tool" >/dev/null || fail "$tool is not installed. See SETUP.md."
done
[ -f "$env_file" ] || fail 'backend/.env is missing. Follow SETUP.md first.'
for port in 8080 5173; do
  if port_open "$port"; then fail "Port $port is already in use. Is OGS already running in another window?"; fi
done
mkdir -p "$tools"

if port_open 9000; then
  step 'MinIO is already running'
else
  minio="$(find_tool minio)"
  if [ -n "$minio" ]; then
    step 'Starting MinIO'
    mkdir -p "$backend/.data/minio"
    MINIO_ROOT_USER="$(setting MINIO_ACCESS_KEY)" MINIO_ROOT_PASSWORD="$(setting MINIO_SECRET_KEY)" \
      "$minio" server "$backend/.data/minio" --quiet --address 127.0.0.1:9000 --console-address 127.0.0.1:9001 &
    remember MinIO
    wait_port 9000 MinIO "$!"
  elif command -v docker >/dev/null; then
    step 'Starting MinIO in Docker (it keeps running after Ctrl+C)'
    (cd "$backend" && docker compose up -d minio) || fail 'Docker could not start MinIO. Its message is above.'
    wait_port 9000 MinIO
  else
    fail 'MinIO is not running. Install Docker, or put the minio program in backend/.tools. See SETUP.md.'
  fi
fi

stripe_key="$(setting STRIPE_SECRET_KEY)"
if [ -n "$stripe_key" ]; then
  case "$stripe_key" in
    sk_test_* | rk_test_*) ;;
    *) fail 'STRIPE_SECRET_KEY must be a test key (sk_test_...). Never use a live key here.' ;;
  esac
  stripe="$(find_tool stripe)"
  [ -n "$stripe" ] || fail 'STRIPE_SECRET_KEY is set but the Stripe CLI is missing. See SETUP.md.'
  if [ -z "$(setting STRIPE_WEBHOOK_SECRET)" ]; then
    step 'Asking Stripe for the webhook secret'
    secret="$(STRIPE_API_KEY="$stripe_key" "$stripe" listen --print-secret | tr -d '\r' | grep -m 1 '^whsec_' || true)"
    [ -n "$secret" ] || fail 'Stripe did not return a webhook secret. Check STRIPE_SECRET_KEY in backend/.env.'
    # Written back into the same file, so its permissions stay as they are.
    updated="$(grep -v '^STRIPE_WEBHOOK_SECRET=' "$env_file" || true)"
    printf '%s\nSTRIPE_WEBHOOK_SECRET=%s\n' "$updated" "$secret" >"$env_file"
    step 'Saved STRIPE_WEBHOOK_SECRET in backend/.env'
  fi
  step 'Forwarding Stripe webhooks to the API'
  STRIPE_API_KEY="$stripe_key" "$stripe" listen \
    --events checkout.session.completed,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed,checkout.session.expired,refund.failed \
    --forward-to localhost:8080/api/stripe/webhook &
  remember 'The Stripe listener'
fi

cd "$backend"
step 'Updating the database and buckets'
go run ./cmd/migrate || fail 'The migration failed. Its message is above.'
step 'Filling the store with the starter catalog (first time only)'
go run ./cmd/seed || fail 'The starter catalog could not be added. The message is above.'
step 'Building the API'
go build -o .tools/ogs-api ./cmd/api || fail 'The API does not build. The compiler messages are above.'
.tools/ogs-api &
remember 'The API'
wait_port 8080 'The API' "$!"

cd "$frontend"
# npm notes what it installed in this file, so an older one means that packages were added since.
if [ ! -f node_modules/.package-lock.json ] || [ package-lock.json -nt node_modules/.package-lock.json ]; then
  step 'Installing the frontend packages'
  npm install || fail 'npm install failed. Its messages are above.'
fi
node node_modules/vite/bin/vite.js &
remember 'The frontend'
wait_port 5173 'The frontend' "$!"

echo
printf '  \033[32mStore          http://ogs.localhost:5173\033[0m\n'
echo '  API docs       http://localhost:8080/swagger'
echo '  MinIO console  http://localhost:9001'
[ -n "$stripe_key" ] || echo '  Payments are off: STRIPE_SECRET_KEY is empty in backend/.env'
[ -n "$(setting TYPESAFE_API_KEY)" ] || echo '  AI checks are off: TYPESAFE_API_KEY is empty in backend/.env'
echo '  Press Ctrl+C to stop everything.'
echo

while true; do
  for i in "${!pids[@]}"; do
    kill -0 "${pids[$i]}" 2>/dev/null || fail "${names[$i]} stopped. Its messages are above."
  done
  sleep 1
done
