#!/usr/bin/env pwsh
# Builds the hub for the Raspberry Pi Zero 2 W (64-bit) as bin/lasertheft-hub.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

Push-Location $PSScriptRoot
try {
    npm --prefix web ci
    npm --prefix web run build
    $env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags '-s -w' -o bin/lasertheft-hub .
}
finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction Ignore
    Pop-Location
}
