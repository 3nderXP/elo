# Tests install.ps1 with real programs and without the internet. Only on Windows, where it changes the PATH of
# the user for a moment, so it is made for the machines of GitHub Actions.

$ErrorActionPreference = 'Stop'
$project = Split-Path -Parent $PSScriptRoot
$installer = Join-Path $project 'install.ps1'
$root = Join-Path ([IO.Path]::GetTempPath()) "elo tests $([Guid]::NewGuid())"
$remote = Join-Path $root 'remote'
$archive = "elo_windows_$($env:PROCESSOR_ARCHITECTURE.ToLowerInvariant()).zip"
$newest = 'v9.0.0'

function Assert([bool]$Condition, [string]$Behavior) {
    if (-not $Condition) { throw "not ok - $Behavior" }
    Write-Host "ok - $Behavior"
}

# Publish puts a version in the place that the false download reads.
function Publish([string]$Version) {
    $folder = Join-Path $remote $Version
    $program = Join-Path $root "build\$Version"
    $null = New-Item -ItemType Directory -Force -Path $folder, $program
    Push-Location $project
    go build -ldflags "-X main.version=$Version" -o (Join-Path $program 'elo.exe') ./cmd/elo
    Pop-Location
    if ($LASTEXITCODE -ne 0) { throw 'Elo does not build.' }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::CreateFromDirectory($program, (Join-Path $folder $archive))
    $algorithm = [Security.Cryptography.SHA256]::Create()
    $sum = $algorithm.ComputeHash([IO.File]::ReadAllBytes((Join-Path $folder $archive)))
    $sum = [BitConverter]::ToString($sum).Replace('-', '').ToLowerInvariant()
    [IO.File]::WriteAllText((Join-Path $folder 'checksums.txt'), "$sum  $archive`n")
}

# The installer finds this function before the real command.
function Invoke-WebRequest([switch]$UseBasicParsing, [string]$Uri, [string]$OutFile) {
    $releases = 'https://github.com/3nderXP/elo/releases'
    if ($Uri -eq "$releases/latest") {
        $address = "$releases/tag/$newest"
        if ($PSVersionTable.PSVersion.Major -lt 6) { return @{ BaseResponse = @{ ResponseUri = $address } } }
        return @{ BaseResponse = @{ RequestMessage = @{ RequestUri = $address } } }
    }
    Copy-Item -LiteralPath (Join-Path $remote $Uri.Replace("$releases/download/", '')) -Destination $OutFile
}

function Get-Refusal([scriptblock]$Action) {
    try { & $Action | Out-Null }
    catch { return "$_" }
    return ''
}

function Get-SearchPath { return [Environment]::GetEnvironmentVariable('Path', 'User') -split ';' }

$before = @{}
$variables = 'USERPROFILE', 'LOCALAPPDATA', 'APPDATA', 'TEMP', 'TMP', 'ELO_LANG'
foreach ($name in $variables) { $before[$name] = [Environment]::GetEnvironmentVariable($name) }
try {
    Publish 'v9.0.0'
    Publish 'v9.1.0'

    # Not in ASCII, and with a space, as the names of people are.
    $person = Join-Path $root "Jos$([char]0xE9) Silva"
    $env:USERPROFILE = $person
    $env:LOCALAPPDATA = Join-Path $person 'AppData\Local'
    $env:APPDATA = Join-Path $person 'AppData\Roaming'
    $env:TEMP = Join-Path $env:LOCALAPPDATA 'Temp'
    $env:TMP = $env:TEMP
    $env:ELO_LANG = 'en'
    $minecraft = Join-Path $env:APPDATA '.minecraft'
    $null = New-Item -ItemType Directory -Force -Path $env:TEMP, (Join-Path $minecraft 'mods')
    [IO.File]::WriteAllText((Join-Path $minecraft 'mods\original.jar'), 'original')
    [IO.File]::WriteAllText((Join-Path $minecraft 'options.txt'), 'fov:0.5')
    $folder = Join-Path $env:LOCALAPPDATA 'Programs\elo'
    $elo = Join-Path $folder 'bin\elo.exe'
    $link = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Elo.lnk'

    Get-Content -Raw -LiteralPath $installer | Invoke-Expression
    Assert ((& $elo --version) -eq 'Elo v9.0.0') 'one command installs the newest version'
    Assert ((Get-SearchPath) -contains (Split-Path $elo)) 'new terminals find the command'
    $shortcut = (New-Object -ComObject WScript.Shell).CreateShortcut($link)
    Assert ($shortcut.TargetPath -eq $elo -and $shortcut.Arguments -eq 'launch') 'the Start menu opens Elo'
    Assert (([IO.File]::ReadAllBytes($link)[21] -band 0x20) -ne 0) 'the shortcut asks for an administrator'
    Assert (-not (Get-ChildItem $env:TEMP -Filter 'elo-install-*')) 'the download does not stay'

    $newest = 'v9.1.0'
    & $installer
    Assert ((& $elo --version) -eq 'Elo v9.1.0') 'the same command updates'
    Assert (@(Get-ChildItem (Join-Path $folder 'releases')).Count -eq 1) 'the previous version stays on the disk'
    Assert (@((Get-SearchPath) -eq (Split-Path $elo)).Count -eq 1) 'the folder is only once in the PATH'
    & $installer -Ref v9.0.0 -NoShortcut
    Assert ((& $elo --version) -eq 'Elo v9.0.0') 'an exact version can be chosen'
    Assert (-not (Test-Path -LiteralPath $link)) 'the shortcut is a choice'

    [IO.File]::AppendAllText((Join-Path $remote "v9.1.0\$archive"), 'corrupt')
    Assert ((Get-Refusal { & $installer }) -match 'does not match') 'a corrupt download is refused'
    Assert ((Get-Refusal { & $installer -Ref v1.2.3 }) -match 'Could not download') 'a version has to exist'
    Assert ((& $elo --version) -eq 'Elo v9.0.0') 'a failure keeps the program'

    & $elo init --minecraft-path $minecraft
    & $elo instances create first --version 1.21.1 --loader fabric
    & $elo instances activate first --yes
    Assert ((Get-Item -LiteralPath (Join-Path $minecraft 'mods')).LinkType -eq 'SymbolicLink') 'an activation links the folders'
    Assert ((Get-Item -LiteralPath (Join-Path $minecraft 'options.txt')).LinkType -eq 'SymbolicLink') 'an activation links the files'

    & $elo uninstall --yes
    Assert ($LASTEXITCODE -eq 0 -and -not (Test-Path -LiteralPath $folder)) 'the program removes itself'
    Assert ((Get-SearchPath) -notcontains (Split-Path $elo)) 'the PATH is as it was'
    Assert ([IO.File]::ReadAllText((Join-Path $minecraft 'mods\original.jar')) -eq 'original') 'the mods are as they were'
    Assert ([IO.File]::ReadAllText((Join-Path $minecraft 'options.txt')) -eq 'fov:0.5') 'the settings are as they were'
    Assert (Test-Path -LiteralPath (Join-Path $person '.elo\instances\first')) 'the instances stay'
}
finally {
    foreach ($name in $variables) { [Environment]::SetEnvironmentVariable($name, $before[$name]) }
    Remove-Item -LiteralPath $root -Recurse -Force -ErrorAction SilentlyContinue
}
