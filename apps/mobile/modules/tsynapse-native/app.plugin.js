const { existsSync } = require('node:fs');
const { join } = require('node:path');

const googleServices = 'google-services.json';

module.exports = function withPushMessages(config) {
  const projectRoot = config._internal?.projectRoot ?? process.cwd();
  if (config.android?.googleServicesFile || !existsSync(join(projectRoot, googleServices))) {
    return config;
  }
  return { ...config, android: { ...config.android, googleServicesFile: `./${googleServices}` } };
};
