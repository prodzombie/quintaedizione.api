# run.ps1
#   .\run.ps1            avvia l'API
#   .\run.ps1 -Studio    avvia lo Studio (apps/studio): tutti gli strumenti in un'unica applicazione
#   .\run.ps1 -Tutto     avvia lo Studio in una nuova finestra e l'API in questa
param([switch]$Studio, [switch]$Tutto)

Get-Content .env | ForEach-Object {
    if ($_ -match '^\s*([^#][^=]+)=(.*)$') {
        [System.Environment]::SetEnvironmentVariable(
            $matches[1].Trim(),
            $matches[2].Trim(),
            "Process"
        )
    }
}

# lo Studio parla con l'API sulla porta configurata in .env
$porta = if ($env:SERVER_PORT) { $env:SERVER_PORT } else { "8083" }
if (-not $env:STUDIO_API_URL) { $env:STUDIO_API_URL = "http://localhost:$porta" }
$cartellaStudio = Join-Path $PSScriptRoot "apps/studio"

if ($Studio) {
    Push-Location $cartellaStudio
    try { go run . } finally { Pop-Location }
    return
}

if ($Tutto) {
    # la nuova finestra eredita le variabili caricate da .env
    Start-Process powershell -WorkingDirectory $cartellaStudio -ArgumentList "-NoExit", "-Command", "go run ."
}

go run ./cmd/server/main.go
