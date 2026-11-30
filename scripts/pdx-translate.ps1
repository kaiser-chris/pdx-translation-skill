# Runs pdx-translate, building it first when the binary is missing or older
# than any source file. Needs Go on PATH.
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$bin = Join-Path $root 'bin\pdx-translate.exe'

$stale = -not (Test-Path $bin)
if (-not $stale) {
    $built = (Get-Item $bin).LastWriteTimeUtc
    $sources = @(Get-ChildItem -Path (Join-Path $root 'cmd'), (Join-Path $root 'internal'), (Join-Path $root 'glossaries') -Recurse -File -Include *.go, *.yml) +
        @(Get-Item (Join-Path $root 'go.mod'), (Join-Path $root 'go.sum'))
    $stale = [bool]($sources | Where-Object { $_.LastWriteTimeUtc -gt $built } | Select-Object -First 1)
}

if ($stale) {
    Push-Location $root
    try {
        go build -o $bin ./cmd/pdx-translate
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    } finally {
        Pop-Location
    }
}

& $bin @args
exit $LASTEXITCODE
