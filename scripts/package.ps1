param([string]$Output = "")
$ErrorActionPreference = "Stop"
$root = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot ".."))
if ([string]::IsNullOrWhiteSpace($Output)) { $Output = Join-Path $root "ily_gfs_statusmotd.c7s.zip" }
$outputPath = [System.IO.Path]::GetFullPath($Output)
$stage = Join-Path ([System.IO.Path]::GetTempPath()) ("ily-gfs-statusmotd-package-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path (Join-Path $stage "backend/src/routes"), (Join-Path $stage "backend/assets"), (Join-Path $stage "frontend") | Out-Null
try {
    Copy-Item -LiteralPath (Join-Path $root "Metadata.toml") -Destination $stage
    Copy-Item -LiteralPath (Join-Path $root "Cargo.toml") -Destination (Join-Path $stage "backend/Cargo.toml")
    Copy-Item -LiteralPath (Join-Path $root "src/lib.rs"), (Join-Path $root "src/settings.rs") -Destination (Join-Path $stage "backend/src")
    Copy-Item -LiteralPath (Join-Path $root "src/routes/admin.rs"), (Join-Path $root "src/routes/mod.rs"), (Join-Path $root "src/routes/remote.rs") -Destination (Join-Path $stage "backend/src/routes")
    Copy-Item -LiteralPath (Join-Path $root "assets/default-icon.png") -Destination (Join-Path $stage "backend/assets")
    Copy-Item -LiteralPath (Join-Path $root "frontend/package.json"), (Join-Path $root "frontend/tsconfig.json") -Destination (Join-Path $stage "frontend")
    Copy-Item -LiteralPath (Join-Path $root "frontend/src") -Destination (Join-Path $stage "frontend") -Recurse
    if (Test-Path -LiteralPath $outputPath) { Remove-Item -LiteralPath $outputPath -Force }
    & tar.exe -a -c -f $outputPath -C $stage Metadata.toml backend frontend
    if ($LASTEXITCODE -ne 0) { throw "tar.exe failed with exit code $LASTEXITCODE" }
} finally {
    $resolvedStage = [System.IO.Path]::GetFullPath($stage)
    $tempRoot = [System.IO.Path]::GetFullPath([System.IO.Path]::GetTempPath())
    if ($resolvedStage.StartsWith($tempRoot, [System.StringComparison]::OrdinalIgnoreCase) -and (Test-Path -LiteralPath $resolvedStage)) { Remove-Item -LiteralPath $resolvedStage -Recurse -Force }
}
Write-Output $outputPath
