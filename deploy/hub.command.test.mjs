import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { once } from 'node:events';
import { existsSync } from 'node:fs';
import { createServer } from 'node:http';
import { delimiter, join } from 'node:path';
import { test } from 'node:test';

import { computerWith, succeeded } from './testing/computer.mjs';

const hubAddress = '100.64.0.1:7420';
const folders = process.env.PATH.split(delimiter);
const hasPowerShell = folders.some((folder) => existsSync(join(folder, 'pwsh')));
const systems = {
  Unix: {
    path: '/api/v1/install.sh',
    line: /^ {2}(PATH=.*\| sh)$/m,
    script: 'echo "the hub, $# options:" "$@"',
    evil: 'echo the proxy',
    shell: ['/bin/sh', '-c'],
    withOptions: (line) => `${line} -s -- --capabilities battery,wake`,
  },
  Windows: {
    path: '/api/v1/install.ps1',
    line: /^ {2}(tailscale .*\})$/m,
    script: 'Write-Output "the hub, $($args.Count) options: $args"',
    evil: 'Write-Output "the proxy"',
    shell: ['pwsh', '-NoProfile', '-NonInteractive', '-Command'],
    withOptions: (line) => line.replace(/ \}$/, ' --capabilities battery }'),
  },
};

async function serve(t, answer) {
  const server = createServer((request, response) => response.end(answer(request.url)));
  t.after(() => server.close());
  await once(server.listen(0, '127.0.0.1'), 'listening');
  return `127.0.0.1:${server.address().port}`;
}

async function prepare(t, { path, line, script, evil, shell }) {
  const computer = await computerWith(t, 'v1');
  const printed = line.exec(succeeded(computer.hub('computer')))?.[1];
  assert.ok(printed?.includes(`http://${hubAddress}${path}`), printed);
  const hub = await serve(t, (url) => (url === path ? script : 'exit 1'));
  const proxy = `http://${await serve(t, () => evil)}`;
  const command = printed.replace(`http://${hubAddress}`, `http://${hub}`);
  const run = (typed, variables = {}) =>
    new Promise((resolve) => {
      const environment = { ...computer.environment, http_proxy: proxy, all_proxy: proxy };
      environment.PATH += `:${process.env.PATH}`;
      const options = { env: { ...environment, ...variables } };
      execFile(shell[0], [...shell.slice(1), typed], options, (_, stdout) => resolve(stdout));
    });
  return { command, run };
}

for (const [name, system] of Object.entries(systems)) {
  const skip = name === 'Windows' && !hasPowerShell && 'PowerShell is not on this computer';

  test(`the command for ${name} runs the script of the hub`, { skip }, async (t) => {
    const { command, run } = await prepare(t, system);
    assert.match(await run(command), /^the hub, 0 options:/);
    assert.match(await run(system.withOptions(command)), /^the hub, 2 options: --capabilities/);
  });

  test(`the command for ${name} runs nothing from a stranger`, { skip }, async (t) => {
    const { command, run } = await prepare(t, system);
    const strange = [
      { FAKE_OFFLINE: 'yes' },
      { FAKE_STOPPED: 'yes' },
      { FAKE_DEVICE: 'nOTHER9CNTRL' },
    ];
    for (const variables of strange) {
      assert.doesNotMatch(await run(command, variables), /options:|the proxy/);
    }
  });
}

test('the status has the answer of the hub', async (t) => {
  const computer = await computerWith(t, 'v1');
  const running = succeeded(computer.hub('status'));
  assert.match(running, /^-T hub tsyn status of v1$/m);
  succeeded(computer.hub('stop'));
  assert.match(
    succeeded(computer.hub('status')),
    /the hub does not run\. Start it with: .*hub\.sh start/,
  );
  succeeded(computer.hub('remove'));
  assert.match(succeeded(computer.hub('status')), /Start it with: .*hub\.sh start/);
});

test('the status of a hub that crashes again and again leads to its log', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({ broken: ['v1'], running: null });
  assert.match(succeeded(computer.hub('status')), /the hub does not answer\. See why with/);
});
