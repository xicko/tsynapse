const { createHash } = require('node:crypto');
const { existsSync, readFileSync } = require('node:fs');
const { join, relative, sep } = require('node:path');

const setting = /^(BABEL_ENV|EXPO_.*|NODE_ENV)$/;
const rules = [require.resolve('./cache-key'), require.resolve('./transformer')];

function digest(parts) {
  const hash = createHash('sha256');
  for (const part of parts) hash.update(part).update('\0');
  return hash.digest('hex').slice(0, 32);
}

function describeSettings(root, { config, configString, transformerConfig, ...given }) {
  const files = [...rules, join(root, 'pnpm-lock.yaml'), join(config.rootDir, 'babel.config.js')];
  const environment = Object.entries(process.env).filter(([name]) => setting.test(name));
  return digest([
    ...files.map((file) => (existsSync(file) ? readFileSync(file) : 'missing')),
    configString.replaceAll(root, ''),
    JSON.stringify([environment.sort(), transformerConfig]).replaceAll(root, ''),
    JSON.stringify([
      given.supportsDynamicImport,
      given.supportsExportNamespaceFrom,
      given.supportsStaticESM,
      given.supportsTopLevelAwait,
    ]),
    process.version,
  ]);
}

exports.openCacheKeys = (root) => {
  let settings;
  return {
    covers: (path, { instrument }) => !instrument && path.startsWith(root + sep),
    keyOf(source, path, given) {
      settings ??= describeSettings(root, given);
      return digest([settings, relative(root, path), source]);
    },
  };
};
