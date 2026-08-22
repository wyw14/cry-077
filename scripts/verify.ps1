$ErrorActionPreference = 'Stop'

Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    go build ./...
    if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
    go test ./...
    if ($LASTEXITCODE -ne 0) { throw 'go test failed' }
    go test -race ./...
    if ($LASTEXITCODE -ne 0) { throw 'go test -race failed' }
    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw 'go vet failed' }
    Push-Location web
    try {
        npm ci
        if ($LASTEXITCODE -ne 0) { throw 'npm ci failed' }
        npm test
        if ($LASTEXITCODE -ne 0) { throw 'frontend tests failed' }
        npm run build
        if ($LASTEXITCODE -ne 0) { throw 'frontend build failed' }
    } finally {
        Pop-Location
    }
} finally {
    Pop-Location
}

