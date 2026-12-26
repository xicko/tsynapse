import { spawnSync } from 'node:child_process';

import { readSource, trackedFiles } from './files.mjs';

const shellcheck = 'github.com/wasilibs/go-shellcheck/cmd/shellcheck@v0.12.0';
const shfmt = 'mvdan.cc/sh/v3/cmd/shfmt@v3.15.0';
const named = /(\.sh$|^\.husky\/[^/]+$)/;
const started = /^#!.*\b(ba|da)?sh\b/;

const isShell = (path) => {
  if (named.test(path)) return true;
  const { source, generated } = readSource(path);
  return !generated && started.test(source);
};

const files = trackedFiles().filter(isShell);
const passes = [
  [shellcheck, '--format=gcc'],
  [shfmt, '--diff'],
].map(([program, option]) => {
  const { status } = spawnSync('go', ['run', program, option, ...files], { stdio: 'inherit' });
  return status === 0;
});

process.exit(passes.every(Boolean) ? 0 : 1);
