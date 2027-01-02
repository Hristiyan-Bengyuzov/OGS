# Setting up OGS on your computer

OGS is a Go API, a React frontend, a PostgreSQL database and a file store (MinIO). Two outside services are optional: Stripe for payments and Jev for the AI checks.

## Start it

On Windows:

```powershell
.\dev.ps1
```

On Linux or macOS:

```bash
bash dev.sh
```

Run it from the repository root. Both scripts do the same. They start everything, in order, and stop it all again with **Ctrl+C**:

1. MinIO, unless something already answers on port 9000
2. the Stripe webhook listener, if you have a Stripe key
3. the database migration, which also creates the first administrator and the storage buckets
4. the starter catalog, the first time only
5. the API
6. the frontend

| What | Address |
|---|---|
| The store | http://ogs.localhost:5173 |
| The admin pages | http://ogs.localhost:5173/admin |
| The API docs (Swagger) | http://localhost:8080/swagger |
| MinIO's console | http://localhost:9001 |

Log in as the administrator with `ADMIN_EMAIL` and `ADMIN_PASSWORD` from `backend/.env`.

## First-time setup on a new computer

### 1. Install these

- [Go](https://go.dev/dl/) 1.26 or newer
- [Node.js](https://nodejs.org/) 22 or newer
- [PostgreSQL](https://www.postgresql.org/download/), running on port 5432. The `ogs` database is created for you.

A fresh PostgreSQL on Linux has no password for its `postgres` user, and OGS needs one. Set it with:

```bash
sudo -u postgres psql -c '\password postgres'
```

### 2. Get MinIO, which stores covers and game files

Pick one:

- **With Docker:** on Linux and macOS there is nothing to do, `dev.sh` starts it, and it keeps running after Ctrl+C. On Windows run `docker compose up -d` in `backend/`.
- **Without Docker:** download the build for your system, of the release that `backend/docker-compose.yml` names, from [github.com/pgsty/silo/releases](https://github.com/pgsty/silo/releases). Put `minio.exe` (Windows) or `minio` (Linux, macOS) in `backend/.tools/`. MinIO's own download site has closed, which is why this comes from the pgsty build. Its files are kept in `backend/.data/minio/`.

### 3. Get the Stripe CLI (only for payments)

Download the file for your system from [github.com/stripe/stripe-cli/releases](https://github.com/stripe/stripe-cli/releases) and put `stripe.exe` (Windows) or `stripe` (Linux, macOS) in `backend/.tools/`. On Linux and macOS an installed `stripe` command works too.

`.tools/` and `.data/` are git-ignored, so everyone gets these programs for their own system. On Linux and macOS make them runnable with `chmod +x backend/.tools/*`.

### 4. Create `backend/.env`

Copy `backend/.env.example` to `backend/.env` and fill it in. The file holds secrets, so git ignores it. Never commit it.

| Setting | What to put there |
|---|---|
| `DB_USER`, `DB_PASSWORD` | Your local PostgreSQL login |
| `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY` | Any name and a password of at least 8 characters. MinIO is started with them, so you make them up |
| `JWT_SECRET` | A random text of at least 32 characters that signs the logins. See the command below |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | The first administrator. Created once, when no administrator exists yet |
| `STRIPE_SECRET_KEY` | Optional. See "Turn on payments" |
| `STRIPE_WEBHOOK_SECRET` | Leave it empty; the start script fills it in |
| `TYPESAFE_API_KEY` | Optional. See "Turn on the AI checks" |

The other settings already have working values. This makes a random `JWT_SECRET` on Windows:

```powershell
$b = New-Object byte[] 48; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); [Convert]::ToBase64String($b)
```

And on Linux or macOS:

```bash
openssl rand -base64 48
```

## Turn on payments

Without a Stripe key the store runs, and free games can be claimed, but a paid checkout answers "payments are not set up on this server yet".

1. Open the [Stripe dashboard](https://dashboard.stripe.com/test/apikeys) and switch to **test mode** (or a sandbox).
2. Copy the **secret key**. It starts with `sk_test_`. The start script refuses live keys.
3. Put it in `backend/.env` as `STRIPE_SECRET_KEY`.
4. Restart the start script. It asks Stripe for the matching webhook secret and saves it in `.env`.

Pay with the test card `4242 4242 4242 4242`, any future date and any CVC.

An order becomes paid only when Stripe's webhook reaches the API, so the listener that the start script starts has to be running.

Two people can use keys of the same Stripe account. Each API ignores payments it doesn't know, with a warning in the log. Send keys privately, never through git.

## Turn on the AI checks

1. Get an API key from TypeSafe, the company behind Jev.
2. Put it in `backend/.env` as `TYPESAFE_API_KEY`.
3. Restart the start script.

Without a key nothing breaks, but more is left to you: every review is marked for your check in **Moderation**, refunds that the policy doesn't approve wait in **Refunds**, and there are no genre suggestions.

## The starter catalog

A new store isn't empty. The first start adds 38 genres, 6 publishers and 48 games with covers. This is `go run ./cmd/seed`, which the start script runs for you.

- **It happens once per database.** Anything you change or delete afterwards stays that way.
- **Existing entries are kept.** A genre, publisher or game that already has the same name isn't added again.
- **Covers are downloaded from Steam's image server,** so the first start needs internet. Without it the games are added anyway, and the next start gets the covers.
- **There are no game files.** Upload them in the admin pages under **Catalog** > **Games**. A game without a file can be bought but not downloaded.

To change the list, edit `catalog.go` and `catalog_games.go` in `backend/internal/infrastructure/seed`. A database that already has the starter catalog doesn't get the new entries.

## When something doesn't start

| Message or symptom | What to do |
|---|---|
| "running scripts is disabled on this system" | Start it with `powershell -ExecutionPolicy Bypass -File .\dev.ps1` |
| Port 8080 or 5173 is in use | Another copy is running. Close it, then try again |
| The migration can't connect to the database | Check that the PostgreSQL service is running and that the `DB_` settings are right |
| MinIO rejects the keys | The keys in `.env` differ from the ones a running MinIO was started with. Stop that MinIO, then start again |
| You paid, but the order stays pending | The Stripe listener isn't running, or `STRIPE_WEBHOOK_SECRET` belongs to another account. Empty it and restart the start script |
| "too many attempts" when you log in | Logins are limited to 10 a minute and registrations to 5. Wait a minute |

## Without the script

These work on every system:

```bash
cd backend
go run ./cmd/migrate
go run ./cmd/seed
go run ./cmd/api
```

And in a second terminal:

```bash
cd frontend
npm install
npm run dev
```

MinIO has to be running first. For payments, also run this in a third terminal. `STRIPE_API_KEY` has to be set to your test key there, and the `whsec_...` text it prints belongs in `STRIPE_WEBHOOK_SECRET`:

```bash
stripe listen --events checkout.session.completed,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed,checkout.session.expired,refund.failed --forward-to localhost:8080/api/stripe/webhook
```
