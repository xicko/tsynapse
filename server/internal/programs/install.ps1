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

function Save-Program {
  param([string] $Name, [string] $Path)
  $web = New-Object Net.WebClient
  $web.Proxy = $null
  $web.DownloadFile("$hub_url/api/v1/programs/$Name", $Path)
}

function Install-Node {
  param([string[]] $Options)
  $chosen = Select-Program
  $folder = Join-Path ([IO.Path]::GetTempPath()) ('tsynapse-' + [guid]::NewGuid())
  New-Item -ItemType Directory -Path $folder | Out-Null
  try {
    $program = Join-Path $folder 'tsyn.exe'
    Write-Host "tsynapse: downloading $($chosen.Name) $version"
    Save-Program -Name $chosen.Name -Path $program
    $checksum = (Get-FileHash -Algorithm SHA256 -Path $program).Hash
    if ($checksum -ne $chosen.Checksum) {
      throw 'tsynapse: the download is damaged, run the command again'
    }
    & $program install "--hub=$hub_url" "--hub-device=$hub_device" "--release-key=$release_key" @Options
    if ($LASTEXITCODE -ne 0) { throw 'tsynapse: the installation did not finish, see above' }
  } finally {
    Remove-Item -Recurse -Force -Path $folder
  }
}

$options = @($args | ForEach-Object { $_ -join ',' })
Install-Node -Options $options
