const { dirname, resolve } = require('node:path');

const option = '--findRelatedTests';
const changed = process.argv.slice(process.argv.indexOf(option) + 1);
const folders = new Set(changed.map((file) => dirname(resolve(file))));

module.exports = (tests) => ({ filtered: tests.filter((test) => folders.has(dirname(test))) });
