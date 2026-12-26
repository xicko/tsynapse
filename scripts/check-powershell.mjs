import { spawnSync } from 'node:child_process';

import { trackedFiles } from './files.mjs';

const image = 'mcr.microsoft.com/dotnet/sdk:10.0.405';
const analyzer = 'PSScriptAnalyzer -Version 1.25.0';

const files = trackedFiles().filter((path) => path.endsWith('.ps1'));
const program = `
  $ErrorActionPreference = 'Stop'
  Install-PSResource ${analyzer} -TrustRepository
  $found = $args | ForEach-Object { Invoke-ScriptAnalyzer $_ -ExcludeRule PSAvoidUsingWriteHost }
  $found | Format-List ScriptPath, Line, RuleName, Message
  exit @($found).Count
`;

const docker = (...given) => spawnSync('docker', given, { stdio: 'inherit' }).status;
const folder = ['--volume', `${process.cwd()}:/repository:ro`, '--workdir', '/repository'];
const shell = ['pwsh', '-NoProfile', '-CommandWithArgs', program];
const status = docker('run', '--rm', ...folder, image, ...shell, ...files);
docker('image', 'rm', image);

process.exit(status === 0 ? 0 : 1);
