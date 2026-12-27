const { mkdirSync, readFileSync, writeFileSync } = require('node:fs');
const { basename, dirname, join, resolve } = require('node:path');

const repository = resolve(require.resolve('../../package.json'), '../../..');

function listOf(folder) {
  return join(resolve(repository, process.env.FAILED_TESTS), `${basename(folder)}.json`);
}

exports.isKept = () => Boolean(process.env.FAILED_TESTS);

exports.read = (folder) => {
  try {
    return JSON.parse(readFileSync(listOf(folder), 'utf8'));
  } catch (error) {
    if (error.code === 'ENOENT') return undefined;
    throw error;
  }
};

exports.write = (folder, failed) => {
  const list = listOf(folder);
  mkdirSync(dirname(list), { recursive: true });
  writeFileSync(list, JSON.stringify(failed));
};
