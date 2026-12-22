const { join, sep } = require('node:path');

const reactNativeResolver = require('@react-native/jest-preset/jest/resolver');

const workletsPackage = join('node_modules', 'react-native-worklets', sep);

module.exports = (request, options) => {
  const forWorklets =
    request.startsWith('react-native-worklets') ||
    `${options.basedir}${sep}`.includes(workletsPackage);
  if (!forWorklets) return reactNativeResolver(request, options);
  return reactNativeResolver(request, {
    ...options,
    extensions: options.extensions?.filter((extension) => !extension.includes('native')),
  });
};
