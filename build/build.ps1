$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root 'build\bin\qemu-manager.exe'
$manifest = Join-Path $root 'build\windows\qemu-manager.manifest'

New-Item -ItemType Directory -Force -Path (Split-Path -Parent $exe) | Out-Null
go build -o $exe .
Copy-Item -Force $manifest "$exe.manifest"
Write-Host "Built $exe"
