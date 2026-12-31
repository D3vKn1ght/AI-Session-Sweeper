param([switch]$Weekly)
$ErrorActionPreference = 'Stop'
$dir = Join-Path $env:LOCALAPPDATA 'Programs\AISweep'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$exe = Join-Path $dir 'aisweep.exe'
Copy-Item -LiteralPath "$PSScriptRoot\aisweep.exe" -Destination $exe -Force
$start = [Environment]::GetFolderPath('Programs')
$shortcut = (New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path $start 'AISweep.lnk'))
$shortcut.TargetPath = $exe
$shortcut.Arguments = '-web'
$shortcut.WorkingDirectory = $dir
$shortcut.Save()
if ($Weekly) {
    $action = New-ScheduledTaskAction -Execute $exe -Argument '-tool files -days 90 -keep 10 -backup -delete' -WorkingDirectory $dir
    $trigger = New-ScheduledTaskTrigger -Weekly -DaysOfWeek Sunday -At 10am
    Register-ScheduledTask -TaskName 'AISweep weekly cleanup' -Action $action -Trigger $trigger -RunLevel Limited -Force
}
Write-Output $exe
