# Runs pdx-translate. Uses, in this order:
#   1. a binary built from source, rebuilt when Go is installed and a source
#      file is newer than it;
#   2. a release binary put into the skill's bin folder;
#   3. pdx-translate on PATH.
# Release binaries: https://github.com/kaiser-chris/pdx-translation-skill/releases
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$bin = Join-Path $root 'bin\pdx-translate.exe'

if ((Get-Command go -ErrorAction SilentlyContinue) -and (Test-Path (Join-Path $root 'go.mod'))) {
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
}

if (Test-Path $bin) {
    & $bin @args
    exit $LASTEXITCODE
}

$onPath = Get-Command pdx-translate -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
if ($onPath) {
    & $onPath.Source @args
    exit $LASTEXITCODE
}

[Console]::Error.WriteLine(@'
pdx-translate is not installed. Download the archive for your system from
  https://github.com/kaiser-chris/pdx-translation-skill/releases
and unzip pdx-translate.exe into the skill's bin folder (or anywhere on PATH).
With Go 1.26+ installed, this script builds it from source instead.
'@)
exit 127
