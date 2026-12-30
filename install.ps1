# Downloads Elo, checks the download, and lets the program install itself. It works in Windows PowerShell 5.1
# and in PowerShell 7, and does not need an administrator.
#
#   irm https://github.com/3nderXP/elo/releases/latest/download/install.ps1 | iex
#
# The choices come from ELO_REF, ELO_TERMINAL, ELO_INSTALL_DIR, and ELO_REPOSITORY, or from the options of a
# copy of this file: -Ref, -Terminal, -InstallDir, -Repo, -ConfigureShortcut, and -NoShortcut.

# Everything is in one block, so that nothing runs when the download of this script stops halfway, and nothing
# stays in the terminal after it.
& {
    param(
        [string]$Ref = $env:ELO_REF,
        [string]$Terminal = $env:ELO_TERMINAL,
        [string]$InstallDir = $env:ELO_INSTALL_DIR,
        [string]$Repo = $env:ELO_REPOSITORY,
        [switch]$ConfigureShortcut,
        [switch]$NoShortcut
    )

    Set-StrictMode -Off
    $ErrorActionPreference = 'Stop'
    # The progress bar of Windows PowerShell makes a download many times slower.
    $ProgressPreference = 'SilentlyContinue'

    function Get-Machine {
        # A 32-bit PowerShell only tells about the real processor in the second variable.
        $machine = $env:PROCESSOR_ARCHITECTURE
        if ($env:PROCESSOR_ARCHITEW6432) { $machine = $env:PROCESSOR_ARCHITEW6432 }
        switch ($machine) {
            'AMD64' { return 'amd64' }
            'ARM64' { return 'arm64' }
        }
        throw "There is no Elo for $machine processors."
    }

    function Get-NewestVersion {
        $answer = (Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/$Repo/releases/latest").BaseResponse
        $address = $answer.ResponseUri
        if (-not $address) { $address = $answer.RequestMessage.RequestUri }
        if ("$address" -notmatch '/tag/([^/]+)$') { throw "$Repo has no published version." }
        return $Matches[1]
    }

    function Save-File([string]$Name) {
        $address = "https://github.com/$Repo/releases/download/$Ref/$Name"
        try { Invoke-WebRequest -UseBasicParsing -Uri $address -OutFile (Join-Path $workplace $Name) }
        catch { throw "Could not download $address. $($_.Exception.Message)" }
    }

    # Get-FileHash is in a module that Windows PowerShell does not find when PowerShell 7 started it.
    function Get-Checksum([string]$Path) {
        $algorithm = [Security.Cryptography.SHA256]::Create()
        $content = [IO.File]::OpenRead($Path)
        try { return [BitConverter]::ToString($algorithm.ComputeHash($content)).Replace('-', '').ToLowerInvariant() }
        finally { $content.Dispose(); $algorithm.Dispose() }
    }

    function Assert-Published([string]$Name) {
        $lines = [IO.File]::ReadAllLines((Join-Path $workplace 'checksums.txt'))
        $expected = $lines | Where-Object { ($_ -split '\s+')[1] -eq $Name } | ForEach-Object { ($_ -split '\s+')[0] }
        if (-not $expected) { throw "The release has no checksum for $Name." }
        if ((Get-Checksum (Join-Path $workplace $Name)) -ne $expected) {
            throw "$Name was refused because it does not match what was published."
        }
    }

    function Save-Program {
        $archive = "elo_windows_$(Get-Machine).zip"
        Write-Host "Downloading Elo $Ref..."
        Save-File 'checksums.txt'
        Save-File $archive
        Assert-Published $archive
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $files = Join-Path $workplace 'files'
        [IO.Compression.ZipFile]::ExtractToDirectory((Join-Path $workplace $archive), $files)
        return Join-Path $files 'elo.exe'
    }

    function Install-Program([string]$Program) {
        $choices = @('setup', '--repo', $Repo, '--ref', $Ref, '--install-dir', $InstallDir)
        if ($Terminal) { $choices += @('--terminal', $Terminal) }
        if ($ConfigureShortcut) { $choices += '--configure-shortcut' }
        if ($NoShortcut) { $choices += '--no-shortcut' }
        & $Program $choices
        if ($LASTEXITCODE -ne 0) { throw 'Elo was not installed.' }
    }

    # The guide is only for who has just arrived, and only where there is someone to answer.
    function Test-FirstInstallation {
        $data = $env:ELO_HOME
        if (-not $data) { $data = Join-Path $env:USERPROFILE '.elo' }
        return -not ((Test-Path -LiteralPath (Join-Path $InstallDir 'install.conf')) -or
            (Test-Path -LiteralPath (Join-Path $data 'config.conf')))
    }

    function Open-Guide {
        if ([Console]::IsInputRedirected -or [Console]::IsOutputRedirected) { return }
        & (Join-Path $InstallDir 'bin\elo.exe') init
        if ($LASTEXITCODE -ne 0) { Write-Host 'Run "elo init" to configure Elo later.' }
    }

    if (-not $Repo) { $Repo = '3nderXP/elo' }
    if (-not $InstallDir) { $InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\elo' }
    $InstallDir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallDir)
    if (-not $Ref) { $Ref = Get-NewestVersion }
    $workplace = Join-Path ([IO.Path]::GetTempPath()) "elo-install-$([Guid]::NewGuid())"
    $null = New-Item -ItemType Directory -Path $workplace
    try {
        $isFirst = Test-FirstInstallation
        Install-Program (Save-Program)
    }
    finally { Remove-Item -LiteralPath $workplace -Recurse -Force -ErrorAction SilentlyContinue }
    if ($isFirst) { Open-Guide }
} @args
