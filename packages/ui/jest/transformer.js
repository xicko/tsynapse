const { resolve } = require('node:path');
const { transform } = require('jest-expo/jest-preset');

const { openCacheKeys } = require('./cache-key');

const [babelJest] = transform['\\.[jt]sx?$'];
const root = resolve(require.resolve('./transformer'), '../../../..');

exports.createTransformer = (options) => {
  const babel = require(babelJest).default.createTransformer(options);
  const keys = openCacheKeys(root);
  return {
    ...babel,
    getCacheKey: (source, path, given) =>
      keys.covers(path, given)
        ? keys.keyOf(source, path, given)
        : babel.getCacheKey(source, path, given),
  };
};
