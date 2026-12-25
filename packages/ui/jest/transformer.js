const { createHash } = require('node:crypto');
const { existsSync, readFileSync } = require('node:fs');
const { join, relative, sep } = require('node:path');
const { transform } = require('jest-expo/jest-preset');

const [babelJest] = transform['\\.[jt]sx?$'];
const root = join(__dirname, '../../..');
const libraries = join(root, 'node_modules') + sep;

function digest(parts) {
  const hash = createHash('sha256');
  for (const part of parts) hash.update(part).update('\0');
  return hash.digest('hex').slice(0, 32);
}

function describeEverythingElse({ config, configString, transformerConfig, ...given }) {
  const babelConfig = join(config.rootDir, 'babel.config.js');
  const files = [__filename, join(root, 'pnpm-lock.yaml'), babelConfig].filter(existsSync);
  const settings = Object.entries(process.env)
    .filter(([name]) => /^(BABEL_ENV|EXPO_.*|NODE_ENV)$/.test(name))
    .sort();
  const { supportsDynamicImport, supportsExportNamespaceFrom } = given;
  const { supportsStaticESM, supportsTopLevelAwait } = given;
  return digest([
    ...files.map((file) => readFileSync(file)),
    configString.replaceAll(root, ''),
    JSON.stringify([settings, transformerConfig]).replaceAll(root, ''),
    JSON.stringify([supportsDynamicImport, supportsExportNamespaceFrom]),
    JSON.stringify([supportsStaticESM, supportsTopLevelAwait]),
    process.version,
  ]);
}

exports.createTransformer = (options) => {
  const babel = require(babelJest).default.createTransformer(options);
  let everythingElse;
  return {
    ...babel,
    getCacheKey(source, path, given) {
      if (given.instrument || !path.startsWith(libraries)) {
        return babel.getCacheKey(source, path, given);
      }
      everythingElse ??= describeEverythingElse(given);
      return digest([everythingElse, relative(root, path), source]);
    },
  };
};
