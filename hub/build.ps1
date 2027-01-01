#!/usr/bin/env pwsh
# Builds the hub for the Raspberry Pi as bin/lasertheft-hub.
# The 32-bit ARMv6 build is meant to run on both 32-bit and 64-bit Raspberry Pi OS.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

Push-Location $PSScriptRoot
try {
    npm --prefix web ci
    npm --prefix web run build
    $env:GOOS = 'linux'; $env:GOARCH = 'arm'; $env:GOARM = '6'; $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags '-s -w' -o bin/lasertheft-hub .
}
finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:GOARM, Env:CGO_ENABLED -ErrorAction Ignore
    Pop-Location
}
