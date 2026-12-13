# Install the published x64 release with Windows PowerShell and the built-in .NET Framework.
[CmdletBinding()]
param([string]$BinDir = (Join-Path $env:LOCALAPPDATA 'muse-ai-cli\bin'))
$ErrorActionPreference = 'Stop'
$build = (Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion').CurrentBuildNumber
if (![Environment]::Is64BitOperatingSystem -or [int]$build -lt 22000) {
    throw 'This release supports Windows 11 x64 or later.'
}
$version = '0.2.0'
$checksum = '48f8cc494066b97c9a47f9068b0b386816a8d369ea412bda1cc86e914b548948'
$archive = 'muse-ai-windows-x64.zip'
$helper = "muse-ai-native-$version.exe"
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$null = New-Item -ItemType Directory -Path $BinDir -Force
$temp = Join-Path $BinDir ('.install-' + [guid]::NewGuid())
$null = New-Item -ItemType Directory -Path $temp
try {
    $zip = Join-Path $temp $archive
    Invoke-WebRequest "https://github.com/clonn/muse-ai-cli/releases/download/v$version/$archive" -OutFile $zip -UseBasicParsing
    if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $checksum) { throw 'Archive checksum mismatch.' }
    Expand-Archive -LiteralPath $zip -DestinationPath $temp -Force
    $entry = Join-Path $temp 'muse-ai.exe'
    if ((& $entry --version) -ne "muse-ai $version") { throw 'Version check failed.' }
    foreach ($name in @($helper,'muse-ai.exe')) {
        $src = Join-Path $temp $name
        $dst = Join-Path $BinDir $name
        if ([IO.File]::Exists($dst)) {
            if ((Get-FileHash $src).Hash -ne (Get-FileHash $dst).Hash) {
                [IO.File]::Replace($src, $dst, (Join-Path $temp ($name + '.old')))
            }
        } else { [IO.File]::Move($src, $dst) }
    }
    $userPath = [Environment]::GetEnvironmentVariable('Path','User')
    if ($BinDir -notin ($userPath -split ';')) {
        [Environment]::SetEnvironmentVariable('Path', ((([string]$userPath).TrimEnd(';') + ';' + $BinDir).TrimStart(';')), 'User')
    }
    if ($BinDir -notin ($env:Path -split ';')) { $env:Path += ";$BinDir" }
    Write-Output "Installed muse-ai $version in $BinDir. Run muse-ai doctor."
} finally { Remove-Item -LiteralPath $temp -Recurse -Force }
