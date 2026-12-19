param([switch]$Build, [switch]$DatabaseOnly)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

# Find PostgreSQL installed with the Windows installer.
$pg = Get-ChildItem "$env:ProgramFiles\PostgreSQL\*\bin\pg_ctl.exe" |
    Sort-Object FullName -Descending | Select-Object -First 1
if (!$pg) { throw 'PostgreSQL server is required.' }
$env:Path = "$($pg.DirectoryName);$env:Path"
$dir = Join-Path $PSScriptRoot '.local'
$data = Join-Path $dir 'data'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
if ($Build -or !(Test-Path '.\CodeArena.exe')) {
    $sdk = Get-ChildItem "$HOME\sdk\go*\bin\go.exe" -ErrorAction SilentlyContinue |
        Sort-Object FullName -Descending | Select-Object -First 1
    if ($sdk) { $env:Path = "$($sdk.DirectoryName);$env:Path" }
    go build -o CodeArena.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
}

# Generate independent passwords once per local copy.
foreach ($name in 'postgres','admin','user') {
    if (!(Test-Path "$dir\$name.txt")) {
        [guid]::NewGuid().ToString('N') | Set-Content "$dir\$name.txt" -Encoding ASCII
    }
}
$env:PGPASSWORD = Get-Content "$dir\postgres.txt"
$env:ARENA_ADMIN = Get-Content "$dir\admin.txt"
$env:ARENA_USER = Get-Content "$dir\user.txt"
$env:DATABASE_URL = "postgres://arena:$($env:PGPASSWORD)@127.0.0.1:55439/codearena?sslmode=disable"
if (!(Test-Path "$data\PG_VERSION")) {
    initdb -D $data -U arena "--pwfile=$dir\postgres.txt" -A scram-sha-256 -E UTF8 --locale=C
    if ($LASTEXITCODE -ne 0) {throw 'Could not initialize PostgreSQL.'}
}

pg_isready -q -h 127.0.0.1 -p 55439 -U arena -d postgres
if ($LASTEXITCODE -ne 0) {
    pg_ctl start -D $data -l "$dir\postgres.log" -o "-h 127.0.0.1 -p 55439" -w
    if ($LASTEXITCODE -ne 0) {throw 'Check .local\postgres.log and port 55439.'}
}
$exists = psql -X -w -h 127.0.0.1 -p 55439 -U arena -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='codearena'"
if ($LASTEXITCODE -ne 0) {throw 'Database connection failed.'}
if ($exists -ne '1') {
    createdb -w -h 127.0.0.1 -p 55439 -U arena codearena
    if ($LASTEXITCODE -ne 0) {throw 'Database creation failed.'}
}
Write-Host "Local demo accounts (keep private)"
Write-Host "admin  $env:ARENA_ADMIN"
Write-Host "user   $env:ARENA_USER"
if (!$DatabaseOnly) {
    $running = $false
    try {
        $page = Invoke-WebRequest 'http://127.0.0.1:18089/' -UseBasicParsing -TimeoutSec 2
        $running = $page.Content.Contains('<title>CodeArena')
    } catch { }
    if ($running) {
        Write-Host 'Already running at http://127.0.0.1:18089/ . Stop it before rebuilding.'
        Read-Host 'Press Enter to close'
        exit 0
    }
    & .\CodeArena.exe
    if ($LASTEXITCODE -ne 0) { exit 1 }
}
