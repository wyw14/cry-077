param(
    [Parameter(Mandatory = $true)]
    [string]$DatabaseUrl,
    [switch]$Seed
)

$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot

& psql $DatabaseUrl -v ON_ERROR_STOP=1 -f (Join-Path $projectRoot 'migrations/0001_init.sql')
if ($LASTEXITCODE -ne 0) { throw 'schema migration failed' }
if ($Seed) {
    & psql $DatabaseUrl -v ON_ERROR_STOP=1 -f (Join-Path $projectRoot 'migrations/0002_seed_demo.sql')
    if ($LASTEXITCODE -ne 0) { throw 'demo seed failed' }
}

