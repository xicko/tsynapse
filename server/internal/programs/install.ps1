$ErrorActionPreference = 'Stop'

function Get-Processor {
  $processor = $env:PROCESSOR_ARCHITEW6432
  if (-not $processor) { $processor = $env:PROCESSOR_ARCHITECTURE }
  switch ($processor) {
    'AMD64' { return 'amd64' }
    'ARM64' { return 'arm64' }
    default { throw "tsynapse: there is no tsyn for the processor $processor" }
  }
}

function Select-Program {
  $processor = Get-Processor
  foreach ($line in $programs.Trim() -split "\r?\n") {
    $name, $system, $target, $minimum, $checksum = $line -split ' '
    if ($system -eq 'windows' -and $target -eq $processor) {
      return @{ Name = $name; Checksum = $checksum }
    }
  }
  throw "tsynapse: this hub has no tsyn for Windows on $processor"
}

function Select-App {
  $processor = Get-Processor
  foreach ($line in $apps.Trim() -split "\r?\n") {
    $name, $target, $checksum = $line -split ' '
    if ($target -eq $processor) { return @{ Name = $name; Checksum = $checksum } }
  }
}

function Save-File {
  param([string] $Address, [string] $Path)
  $web = New-Object Net.WebClient
  $web.Proxy = $null
  $web.DownloadFile("$hub_url/$Address", $Path)
}

function Save-Checked {
  param([hashtable] $Chosen, [string] $Path)
  Save-File -Address "api/v1/programs/$($Chosen.Name)" -Path $Path
  $checksum = (Get-FileHash -Algorithm SHA256 -Path $Path).Hash
  if ($checksum -ne $Chosen.Checksum) {
    throw 'tsynapse: the download is damaged, run the command again'
  }
}

function Install-Node {
  param([string] $Folder, [string[]] $Options)
  $chosen = Select-Program
  $program = Join-Path $Folder 'tsyn.exe'
  Write-Host "tsynapse: downloading $($chosen.Name) $version"
  Save-Checked -Chosen $chosen -Path $program
  & $program install "--hub=$hub_url" "--hub-device=$hub_device" "--release-key=$release_key" @Options
  if ($LASTEXITCODE -ne 0) { throw 'tsynapse: the installation did not finish, see above' }
}

function Install-App {
  param([string] $Folder, [hashtable] $Chosen)
  $app = Join-Path $env:LOCALAPPDATA 'tsynapse\tsynapse.exe'
  if (Test-Path $app) {
    Write-Host 'tsynapse: the app is already on this computer and tells you about updates'
    return
  }
  Write-Host 'tsynapse: downloading the app'
  $setup = Join-Path $Folder 'tsynapse-setup.exe'
  Save-Checked -Chosen $Chosen -Path $setup
  $icon = Get-DesktopIcon
  $had_icon = Test-Path $icon
  $run = Start-Process -FilePath $setup -ArgumentList '/S' -Wait -PassThru
  if ($run.ExitCode -ne 0 -or -not (Test-Path $app)) { throw 'tsynapse: the app was not installed' }
  if (-not $had_icon -and (Test-Path $icon)) { Remove-Item -Path $icon }
  $entry = Get-StartMenuEntry
  if (Test-Path $entry) { Remove-Item -Path $entry }
  Write-Host 'tsynapse: the app is installed, open tsynapse in the Start menu'
}

function Get-DesktopIcon {
  Join-Path ([Environment]::GetFolderPath('DesktopDirectory', 'DoNotVerify')) 'tsynapse.lnk'
}

function Find-Edge {
  foreach ($folder in ${env:ProgramFiles(x86)}, $env:ProgramFiles) {
    if (-not $folder) { continue }
    $edge = Join-Path $folder 'Microsoft\Edge\Application\msedge.exe'
    if (Test-Path $edge) { return $edge }
  }
  throw 'Microsoft Edge is not on this computer'
}

function Get-StartMenuEntry {
  Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\tsynapse in Edge.lnk'
}

function Add-Shortcut {
  param([string] $Path, [string] $Target, [string] $Arguments, [string] $Description)
  $icon = Join-Path $env:LOCALAPPDATA 'Programs\tsynapse\tsynapse.ico'
  Save-File -Address 'favicon.ico' -Path $icon
  $entry = (New-Object -ComObject WScript.Shell).CreateShortcut($Path)
  $entry.TargetPath = $Target
  $entry.Arguments = $Arguments
  $entry.IconLocation = $icon
  $entry.Description = $Description
  $entry.Save()
}

function Add-StartMenuEntry {
  Add-Shortcut -Path (Get-StartMenuEntry) -Target (Find-Edge) -Arguments "--app=$hub_url" -Description 'tsynapse'
}

function Test-OpensApp {
  param([string] $Path)
  if (-not (Test-Path $Path)) { return $false }
  $target = (New-Object -ComObject WScript.Shell).CreateShortcut($Path).TargetPath
  return [IO.Path]::GetFileName($target) -eq 'tsynapse.exe' -and (Test-Path $target)
}

function Add-SendTo {
  try {
    $entry = Join-Path $env:APPDATA 'Microsoft\Windows\SendTo\tsynapse.lnk'
    $program = Join-Path $env:LOCALAPPDATA 'Programs\tsynapse\tsyn.exe'
    if (-not (Test-OpensApp -Path $entry)) {
      Add-Shortcut -Path $entry -Target $program -Arguments 'send --ask' -Description 'Send to another device'
    }
    Write-Host 'tsynapse: the Explorer has "tsynapse" under "Send to" now'
  } catch {
    Write-Host 'tsynapse: this computer is ready, but the entry under "Send to" of the Explorer could not be made'
  }
}

function Add-Window {
  param([string] $Folder, [bool] $WantsApp)
  $chosen = Select-App
  if ($WantsApp -and $chosen) {
    try {
      Install-App -Folder $Folder -Chosen $chosen
      return
    } catch {
      Write-Host 'tsynapse: this computer is ready, but the app could not be installed. Run the command again to try once more'
    }
  }
  try {
    Add-StartMenuEntry
    Write-Host 'tsynapse: runs in the background. Open "tsynapse in Edge" in the Start menu to use it here'
  } catch {
    Write-Host "tsynapse: runs in the background. Open $hub_url in a browser to use it here"
  }
}

$options = @($args | ForEach-Object { $_ -join ',' })
$folder = Join-Path ([IO.Path]::GetTempPath()) ('tsynapse-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $folder | Out-Null
try {
  Install-Node -Folder $folder -Options @($options | Where-Object { $_ -ne '--without-app' })
  Add-SendTo
  Add-Window -Folder $folder -WantsApp ($options -notcontains '--without-app')
} finally {
  Remove-Item -Recurse -Force -Path $folder
}
