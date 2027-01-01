# An actual per-user installation needs a disposable Windows account. Never
# register, replace, or remove a program on a developer's computer.
param([string]$Previous)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:RUNNER_OS -ne 'Windows') {
    throw 'Run this check only on an ephemeral GitHub-hosted Windows VM.'
}
$version = (Get-Content package.json -Raw | ConvertFrom-Json).version
$package = @(Get-ChildItem -Path "release/MCP-Harbor-Desktop-$version-windows-*-setup.exe" -File)
if ($package.Count -ne 1) { throw 'Expected one distribution for this host' }
$setup = $package[0].FullName
$registry = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\io.mcpharbor.desktop'
$shortcut = Join-Path ([Environment]::GetFolderPath('Programs')) 'MCP Harbor Desktop.lnk'
$target = Join-Path $env:RUNNER_TEMP "Harbor 安装 $([Guid]::NewGuid().ToString('N'))"
$exe = Join-Path $target 'Harbor.exe'
$remove = Join-Path $target 'Uninstall.exe'
$keep = Join-Path $target 'preserve.txt'
if ((Test-Path -LiteralPath $registry) -or (Test-Path -LiteralPath $shortcut) -or (Test-Path -LiteralPath $target)) {throw 'Refusing to change existing state'}
function Invoke-HarborSetup([string]$Path, [string[]]$Options) {
    $proc = Start-Process -FilePath $Path -ArgumentList $Options -PassThru -Wait -WindowStyle Hidden
    if ($proc.ExitCode -ne 0) { throw "Installer failed with code $($proc.ExitCode)" }
}
function Assert-HarborInstallation([string]$Expected) {
    $entry = Get-ItemProperty -LiteralPath $registry
    if ($entry.InstallLocation -ne $target -or $entry.DisplayVersion -ne $Expected) {throw 'Unexpected version or install location'}
    if (!(Test-Path -LiteralPath $shortcut -PathType Leaf) -or !(Test-Path -LiteralPath $exe -PathType Leaf)) {throw 'Missing Start menu entry or application'}
    if ($entry.UninstallString -ne ('"' + $remove + '"')) {throw 'Wrong uninstall command'}
}
$initial = $setup
$firstVersion = $version
if ($Previous) {
    if ((Get-FileHash -LiteralPath $Previous -Algorithm SHA256).Hash -ne '2FF240D152D5C3DEABAB6F668003EEE8A01BB1C8F3618ED0B24C9B3CEDF65E88') {throw 'Prior preview installer digest mismatch'}
    $initial = (Resolve-Path -LiteralPath $Previous).Path
    $firstVersion = '1.0.0'
}
Invoke-HarborSetup $initial @('/S',"/D=$target")
Assert-HarborInstallation $firstVersion
if ($Previous) {
    $saved = Join-Path $env:RUNNER_TEMP "Harbor-previous-$([Guid]::NewGuid().ToString('N')).exe"
    Copy-Item -LiteralPath $exe -Destination $saved -ErrorAction Stop
}
Set-Content -LiteralPath $keep -Value 'untouched' -NoNewline
Invoke-HarborSetup $setup @('/S')
Assert-HarborInstallation $version
if ((Get-FileHash -LiteralPath $exe).Hash -ne (Get-FileHash -LiteralPath 'build/Harbor.exe').Hash) {throw 'Upgraded payload mismatch'}
node scripts/smoke.mjs $exe
if ($LASTEXITCODE) { throw 'Updated installation failed protocol test' }
if ($Previous) {
    node scripts/native-smoke.mjs $exe $saved
    if ($LASTEXITCODE) { throw 'Old encrypted library did not open in the updated application' }
}
Invoke-HarborSetup $remove @('/S')
# NSIS hands off to an independent temporary uninstaller. The launcher
# process can exit first. Observe the real postconditions with a deadline.
$items = [ordered]@{
    'registration' = $registry
    'shortcut' = $shortcut
    'program' = $exe
    'uninstaller' = $remove
    'license' = (Join-Path $target 'LICENSE.txt')
    'notices' = (Join-Path $target 'THIRD-PARTY-NOTICES.txt')
}
$watch = [Diagnostics.Stopwatch]::StartNew()
do {
    $pending = @($items.Keys | Where-Object { Test-Path -LiteralPath $items[$_] })
    if ($pending.Count -eq 0) { break }
    Start-Sleep -Milliseconds 150
} while ($watch.Elapsed.TotalSeconds -lt 30)
if ($pending.Count -ne 0) { throw ('Uninstall left ' + ($pending -join ', ')) }
Write-Output "All six uninstall checks passed after $($watch.ElapsedMilliseconds) ms"
if ((Get-Content -LiteralPath $keep -Raw) -ne 'untouched') {throw 'Unrelated file was modified'}
Write-Output "Per-user $firstVersion to $version, Start menu, registry, protocol and uninstall verified"
