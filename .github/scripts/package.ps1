param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^v[0-9]+\.[0-9]+\.[0-9]+$')]
    [string]$Version,
    [string]$OutputDir = 'dist'
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

$goos = (go env GOOS).Trim()
$goarch = (go env GOARCH).Trim()
$package = "hanmo-$Version-$goos-$goarch"
$output = [IO.Path]::GetFullPath($OutputDir)
$stage = Join-Path $output $package
$binary = if ($goos -eq 'windows') { 'hanmo.exe' } else { 'hanmo' }

if (Test-Path -LiteralPath $stage) {
    throw "Package directory already exists: $stage"
}
New-Item -ItemType Directory -Path $stage | Out-Null

go build -trimpath -ldflags '-s -w' -o (Join-Path $stage $binary) .

# Keep the Lua API stubs and examples together with the standalone executable.
foreach ($file in @('README.md', 'LICENSE', 'logo.svg', 'show.svg') + @(git ls-files -- libs examples)) {
    $destination = Join-Path $stage $file
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $destination) | Out-Null
    Copy-Item -LiteralPath $file -Destination $destination
}

# Preserve dependency license and notice files for binary distribution.
$licenses = Join-Path $stage 'third-party-licenses'
New-Item -ItemType Directory -Path $licenses | Out-Null

function Copy-LicenseFiles([string]$Source, [string]$Destination, [bool]$Recursive) {
    $files = if ($Recursive) {
        Get-ChildItem -LiteralPath $Source -File -Recurse
    } else {
        Get-ChildItem -LiteralPath $Source -File
    }
    foreach ($file in $files) {
        if ($file.Name -notmatch '^(LICENSE|LICENCE|COPYING|NOTICE|PATENTS)([._-].+)?$') { continue }
        $relative = [IO.Path]::GetRelativePath($Source, $file.FullName)
        $target = Join-Path $Destination $relative
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $target) | Out-Null
        Copy-Item -LiteralPath $file.FullName -Destination $target
    }
}

Copy-LicenseFiles (go env GOROOT).Trim() (Join-Path $licenses 'go') $false
$modules = go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}' . |
    Where-Object { $_ -and $_.Contains('|') } | Sort-Object -Unique
foreach ($module in $modules) {
    $name, $directory = $module -split '\|', 2
    Copy-LicenseFiles $directory (Join-Path $licenses $name) $true
}

if ($goos -eq 'windows') {
    $archive = Join-Path $output "$package.zip"
    Compress-Archive -LiteralPath $stage -DestinationPath $archive
} else {
    $archive = Join-Path $output "$package.tar.gz"
    tar -C $output -czf $archive $package
}

Write-Output "Created $archive"
