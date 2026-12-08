# Installs the latest reveng CLI release on Windows.
#
#   irm https://raw.githubusercontent.com/RevEngAI/cli/main/install.ps1 | iex
#
# Environment:
#   REVENG_INSTALL_DIR  directory to install into (default: %LOCALAPPDATA%\Programs\reveng)

# Wrapped in a function so a partially downloaded script never runs.
function Install-Reveng {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    # Windows PowerShell 5.1 defaults to TLS 1.0, which GitHub rejects.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $downloadUrl = 'https://github.com/RevEngAI/cli/releases/latest/download'

    # PROCESSOR_ARCHITEW6432 holds the real architecture when running in 32-bit PowerShell.
    $processorArchitecture = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($processorArchitecture) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        default { throw "reveng install: unsupported architecture $processorArchitecture; supported: AMD64, ARM64" }
    }
    $asset = "reveng_windows_$arch.zip"
    $installDir = if ($env:REVENG_INSTALL_DIR) { $env:REVENG_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\reveng' }

    $workdir = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
    New-Item -ItemType Directory -Path $workdir | Out-Null
    try {
        Write-Host "Downloading $asset..."
        Invoke-WebRequest -UseBasicParsing -Uri "$downloadUrl/$asset" -OutFile (Join-Path $workdir $asset)
        Invoke-WebRequest -UseBasicParsing -Uri "$downloadUrl/checksums.txt" -OutFile (Join-Path $workdir 'checksums.txt')

        $expected = Get-Content (Join-Path $workdir 'checksums.txt') |
            ForEach-Object { $fields = $_ -split '\s+'; if ($fields[1] -eq $asset) { $fields[0] } } |
            Select-Object -First 1
        if (-not $expected) { throw "reveng install: no checksum for $asset" }
        $actual = (Get-FileHash -Algorithm SHA256 (Join-Path $workdir $asset)).Hash
        if ($actual -ne $expected) { throw "reveng install: checksum mismatch for $asset" }

        Expand-Archive -Force -Path (Join-Path $workdir $asset) -DestinationPath $workdir
        New-Item -ItemType Directory -Force -Path $installDir | Out-Null
        Copy-Item -Force (Join-Path $workdir 'reveng.exe') (Join-Path $installDir 'reveng.exe')
    }
    finally {
        Remove-Item -Recurse -Force $workdir
    }

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (($userPath -split ';') -notcontains $installDir) {
        [Environment]::SetEnvironmentVariable('Path', (@($userPath, $installDir) | Where-Object { $_ }) -join ';', 'User')
        $env:Path = "$env:Path;$installDir"
        Write-Host "Added $installDir to your user PATH. Restart other terminals to pick it up."
    }

    $version = & (Join-Path $installDir 'reveng.exe') --version
    Write-Host "Installed $version to $installDir\reveng.exe"
    Write-Host "Run 'reveng login' to get started."
}

Install-Reveng
