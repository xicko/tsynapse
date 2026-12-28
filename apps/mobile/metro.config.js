const { getDefaultConfig } = require('expo/metro-config');

const { mergeSmallChunks } = require('./bundler/merge-small-chunks');
const { lastingIds } = require('./bundler/module-ids');

const config = getDefaultConfig(__dirname);
config.resolver.assetExts.push('wasm');
config.resolver.sourceExts.push('po');
config.transformer.babelTransformerPath = require.resolve('@lingui/metro-transformer/expo');
config.serializer.mergeChunks = mergeSmallChunks;

const { createModuleIdFactory } = config.serializer;
config.serializer.createModuleIdFactory = () => {
  const idOnPhones = createModuleIdFactory();
  const idOnTheWeb = lastingIds(config.server.unstable_serverRoot);
  return (path, context) =>
    context?.platform === 'web' ? idOnTheWeb(path) : idOnPhones(path, context);
};

module.exports = config;
