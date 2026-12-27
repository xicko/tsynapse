const { createHash } = require('node:crypto');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');

module.exports.contractIdOf = (file = join(__dirname, '..', 'openapi.json')) => {
  const contract = JSON.stringify(JSON.parse(readFileSync(file, 'utf8')));
  return createHash('sha256').update(contract).digest('hex').slice(0, 16);
};
