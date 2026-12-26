import { appendFileSync, readFileSync, writeFileSync } from 'node:fs';

const [, , file, ...given] = process.argv;
const request = JSON.parse(readFileSync(file, 'utf8'));
const save = () => writeFileSync(file, JSON.stringify(request));
appendFileSync(`${file}.asked`, `${given.join(' ')}\n`);

function fail(reason) {
  console.error(`WARNING: something else\n${reason}`);
  process.exit(1);
}

if (request.silent > 0) {
  request.silent -= 1;
  save();
  fail('Post "https://api.example.com/graphql": dial tcp 192.0.2.1:443: i/o timeout');
}
if (given[1] === 'merge') {
  const valueOf = (name) => given[given.indexOf(name) + 1];
  if (valueOf('--match-head-commit') !== request.headRefOid) fail('Head branch was modified');
  const { execFileSync } = await import('node:child_process');
  const git = (...rest) =>
    execFileSync('git', ['-C', request.elsewhere, ...rest], { encoding: 'utf8' }).trim();
  git('fetch', '--quiet', 'origin');
  git('checkout', '--quiet', '--detach', 'origin/main');
  const message = `${valueOf('--subject')}\n\n${valueOf('--body')}`;
  git('merge', '--quiet', '--no-ff', '--message', message, request.headRefOid);
  git('push', '--quiet', 'origin', 'HEAD:main');
  request.state = 'MERGED';
  request.mergeCommit = { oid: git('rev-parse', 'HEAD') };
  save();
  if (request.losesAnswer) {
    request.losesAnswer = false;
    save();
    fail('unexpected EOF');
  }
}
if (given[0] === 'api' && given[1].includes('/issues/')) {
  console.log(JSON.stringify({ title: 'An idea', body: request.issue ?? null }));
}
if (given[1] === 'view') console.log(JSON.stringify(request));
