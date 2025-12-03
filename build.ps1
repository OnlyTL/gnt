# build.ps1

Write-Host "Start building project..." -ForegroundColor Cyan

# 1. Build Windows
Write-Host "[1/2] Building Windows version (gnt.exe)..."
go build -o gnt.exe
if ($LASTEXITCODE -ne 0) { Write-Host "Error: Windows build failed"; exit }

# 2. Build Linux
Write-Host "[2/2] Building Linux version (gnt)..."
& {
    $Env:CGO_ENABLED = "0"
    $Env:GOOS = "linux"
    $Env:GOARCH = "amd64"
    go build -o gnt
}
if ($LASTEXITCODE -ne 0) { Write-Host "Error: Linux build failed"; exit }

Write-Host "Success! All done." -ForegroundColor Green