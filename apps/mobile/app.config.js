const { contractIdOf } = require('@tsynapse/api/contract-id');

const { commitName } = require('../../scripts/commit-name.cjs');

module.exports = ({ config }) => ({
  ...config,
  extra: {
    ...config.extra,
    release: process.env.TSYN_RELEASE || commitName(),
    contract: contractIdOf(),
  },
});
