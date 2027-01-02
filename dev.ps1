# Starts OGS for local development: MinIO, the API, the Stripe webhook listener (once a test key is set) and the frontend.
# Ctrl+C stops everything this script started. See SETUP.md for the first-time setup.

$ErrorActionPreference = 'Stop'

$backend = Join-Path $PSScriptRoot 'backend'
$frontend = Join-Path $PSScriptRoot 'frontend'
$tools = Join-Path $backend '.tools'
$envFile = Join-Path $backend '.env'
$started = @()

function Read-EnvFile {
    $values = @{}
    foreach ($line in Get-Content $envFile) {
        if ($line -match '^\s*([A-Z_]+)=(.*)$') { $values[$Matches[1]] = $Matches[2].Trim() }
    }
    $values
}

function Test-Port([int]$Port) {
    # Vite listens on IPv6 localhost only, and TcpClient tries just one family at a time.
    foreach ($address in [Net.IPAddress]::Loopback, [Net.IPAddress]::IPv6Loopback) {
        $client = New-Object Net.Sockets.TcpClient $address.AddressFamily
        try { $client.Connect($address, $Port); return $true } catch { } finally { $client.Dispose() }
    }
    $false
}

function Wait-Port([int]$Port, $Process, [string]$Name) {
    for ($i = 0; $i -lt 60; $i++) {
        if (Test-Port $Port) { return }
        if ($Process.HasExited) { throw "$Name stopped right after starting. Its messages are above." }
        Start-Sleep -Milliseconds 500
    }
    throw "$Name did not start listening on port $Port within 30 seconds."
}

function Start-Tool([string]$Path, [string[]]$Arguments, [string]$Directory) {
    $options = @{ FilePath = $Path; WorkingDirectory = $Directory; NoNewWindow = $true; PassThru = $true }
    if ($Arguments) { $options.ArgumentList = $Arguments }
    $process = Start-Process @options
    # Reading Handle keeps HasExited reliable for a process started with -PassThru.
    $null = $process.Handle
    $script:started += [pscustomobject]@{ Name = [IO.Path]::GetFileNameWithoutExtension($Path); Process = $process }
    $process
}

function Write-Step([string]$Text) { Write-Host "==> $Text" -ForegroundColor Cyan }

try {
    if (-not (Test-Path $envFile)) { throw 'backend/.env is missing. Follow SETUP.md first.' }
    $config = Read-EnvFile
    foreach ($port in 8080, 5173) {
        if (Test-Port $port) { throw "Port $port is already in use. Is OGS already running in another window?" }
    }

    if (Test-Port 9000) {
        Write-Step 'MinIO is already running'
    }
    else {
        $minio = Join-Path $tools 'minio.exe'
        if (-not (Test-Path $minio)) { throw 'MinIO is not running and backend/.tools/minio.exe is missing. See SETUP.md.' }
        Write-Step 'Starting MinIO'
        $data = Join-Path $backend '.data\minio'
        $null = New-Item -ItemType Directory -Force $data
        $env:MINIO_ROOT_USER = $config.MINIO_ACCESS_KEY
        $env:MINIO_ROOT_PASSWORD = $config.MINIO_SECRET_KEY
        $process = Start-Tool $minio @('server', "`"$data`"", '--quiet', '--address', '127.0.0.1:9000', '--console-address', '127.0.0.1:9001') $backend
        Remove-Item Env:MINIO_ROOT_USER, Env:MINIO_ROOT_PASSWORD
        Wait-Port 9000 $process 'MinIO'
    }

    if ($config.STRIPE_SECRET_KEY) {
        if ($config.STRIPE_SECRET_KEY -notmatch '^[sr]k_test_') { throw 'STRIPE_SECRET_KEY must be a test key (sk_test_...). Never use a live key here.' }
        $stripe = Join-Path $tools 'stripe.exe'
        if (-not (Test-Path $stripe)) { throw 'STRIPE_SECRET_KEY is set but backend/.tools/stripe.exe is missing. See SETUP.md.' }
        $env:STRIPE_API_KEY = $config.STRIPE_SECRET_KEY
        if (-not $config.STRIPE_WEBHOOK_SECRET) {
            Write-Step 'Asking Stripe for the webhook secret'
            $secret = & $stripe listen --print-secret | Where-Object { $_ -match '^whsec_' } | Select-Object -First 1
            if (-not $secret) { throw 'Stripe did not return a webhook secret. Check STRIPE_SECRET_KEY in backend/.env.' }
            $text = [IO.File]::ReadAllText($envFile) -replace '(?m)^STRIPE_WEBHOOK_SECRET=[^\r\n]*', "STRIPE_WEBHOOK_SECRET=$secret"
            [IO.File]::WriteAllText($envFile, $text)
            Write-Step 'Saved STRIPE_WEBHOOK_SECRET in backend/.env'
        }
        Write-Step 'Forwarding Stripe webhooks to the API'
        $events = 'checkout.session.completed,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed,checkout.session.expired,refund.failed'
        $null = Start-Tool $stripe @('listen', '--events', $events, '--forward-to', 'localhost:8080/api/stripe/webhook') $backend
        Remove-Item Env:STRIPE_API_KEY
    }

    Push-Location $backend
    try {
        Write-Step 'Updating the database and buckets'
        go run ./cmd/migrate
        if ($LASTEXITCODE -ne 0) { throw 'The migration failed. Its message is above.' }
        Write-Step 'Filling the store with the starter catalog (first time only)'
        go run ./cmd/seed
        if ($LASTEXITCODE -ne 0) { throw 'The starter catalog could not be added. The message is above.' }
        Write-Step 'Building the API'
        go build -o .tools/ogs-api.exe ./cmd/api
        if ($LASTEXITCODE -ne 0) { throw 'The API does not build. The compiler messages are above.' }
    }
    finally { Pop-Location }
    $process = Start-Tool (Join-Path $tools 'ogs-api.exe') @() $backend
    Wait-Port 8080 $process 'The API'

    # npm notes what it installed in this file, so an older one means that packages were added since.
    $installed = Get-Item (Join-Path $frontend 'node_modules/.package-lock.json') -Force -ErrorAction SilentlyContinue
    if (-not $installed -or $installed.LastWriteTime -lt (Get-Item (Join-Path $frontend 'package-lock.json')).LastWriteTime) {
        Write-Step 'Installing the frontend packages'
        Push-Location $frontend
        try { npm.cmd install } finally { Pop-Location }
        if ($LASTEXITCODE -ne 0) { throw 'npm install failed. Its messages are above.' }
    }
    $process = Start-Tool 'node' @('node_modules/vite/bin/vite.js') $frontend
    Wait-Port 5173 $process 'The frontend'

    Write-Host ''
    Write-Host '  Store          http://ogs.localhost:5173' -ForegroundColor Green
    Write-Host '  API docs       http://localhost:8080/swagger'
    Write-Host '  MinIO console  http://localhost:9001'
    if (-not $config.STRIPE_SECRET_KEY) { Write-Host '  Payments are off: STRIPE_SECRET_KEY is empty in backend/.env' -ForegroundColor Yellow }
    if (-not $config.TYPESAFE_API_KEY) { Write-Host '  AI checks are off: TYPESAFE_API_KEY is empty in backend/.env' -ForegroundColor Yellow }
    Write-Host '  Press Ctrl+C to stop everything.'
    Write-Host ''

    while ($true) {
        foreach ($tool in $started) {
            if ($tool.Process.HasExited) { throw "$($tool.Name) stopped. Its messages are above." }
        }
        Start-Sleep -Seconds 1
    }
}
finally {
    foreach ($tool in $started) {
        if (-not $tool.Process.HasExited) { Stop-Process -Id $tool.Process.Id -Force -ErrorAction SilentlyContinue }
    }
}
