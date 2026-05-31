$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$backend = Start-Process -FilePath 'go' -ArgumentList 'run ./cmd/api' -WorkingDirectory $root -PassThru
$frontend = Start-Process -FilePath 'pnpm' -ArgumentList 'dev' -WorkingDirectory (Join-Path $root 'frontend') -PassThru

Write-Host "Experia backend PID: $($backend.Id)"
Write-Host "FlowForge frontend PID: $($frontend.Id)"
Write-Host 'Backend:  http://localhost:8080'
Write-Host 'Frontend: http://localhost:5173'
