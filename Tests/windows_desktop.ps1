# Exercise a disposable WinForms window on a Windows runner with an interactive desktop.
param([Parameter(Mandatory=$true)][string]$Native)
$ErrorActionPreference = 'Stop'
$folder = Join-Path $env:TEMP ('muse-fixture-' + [guid]::NewGuid())
$null = New-Item -ItemType Directory $folder
$fixture = Join-Path $folder 'fixture.ps1'
@'
Add-Type -AssemblyName System.Windows.Forms
$form = New-Object System.Windows.Forms.Form
$form.Text = 'Muse CLI fixture'
$field = New-Object System.Windows.Forms.TextBox
$field.Text = 'initial draft'
$form.Controls.Add($field)
$button = New-Object System.Windows.Forms.Button
$button.Text = 'Accept draft'
$button.Top = 60
$button.Add_Click({$field.Text = 'accepted'})
$form.Controls.Add($button)
[System.Windows.Forms.Application]::Run($form)
'@ | Set-Content $fixture
$proc = Start-Process powershell -ArgumentList @('-NoProfile','-STA','-File',('"' + $fixture + '"')) -PassThru
try {
    $deadline = (Get-Date).AddSeconds(25)
    do {
        Start-Sleep -Milliseconds 300
        $window = & $Native window list --pid $proc.Id | ConvertFrom-Json | ForEach-Object { $_ } | Where-Object title -eq 'Muse CLI fixture' | Select-Object -First 1
    } until ($window -or (Get-Date) -gt $deadline)
    if (!$window) { throw 'Fixture window was unavailable' }
    function Read-Tree { & $Native ui tree $proc.Id | ConvertFrom-Json }
    $tree = Read-Tree
    $field = $tree.nodes | Where-Object role -eq 'ControlType.Edit' | Select-Object -First 1
    if (!$field) { throw 'Fixture text field was unavailable' }
    $null = & $Native ui set $proc.Id $tree.snapshot $field.path 'changed draft'
    if ($LASTEXITCODE) { throw 'Text edit failed' }
    $tree = Read-Tree
    if ('changed draft' -notin $tree.nodes.value) { throw 'Text edit not observed' }
    $button = $tree.nodes | Where-Object title -eq 'Accept draft' | Select-Object -First 1
    $null = & $Native ui press $proc.Id $tree.snapshot $button.path
    if ($LASTEXITCODE) { throw 'Button press failed' }
    $deadline = (Get-Date).AddSeconds(5)
    do { $tree = Read-Tree } until ('accepted' -in $tree.nodes.value -or (Get-Date) -gt $deadline)
    if ('accepted' -notin $tree.nodes.value) { throw 'Button effect not observed' }
    $out = Join-Path $folder 'window.png'
    $null = & $Native window capture $window.id $out
    if ($LASTEXITCODE -or (Get-Item $out).Length -lt 60) { throw 'Fixture capture failed' }
} finally {
    if (!$proc.HasExited) { $proc.Kill(); $proc.WaitForExit() }
    Remove-Item -LiteralPath $folder -Recurse -Force
}
