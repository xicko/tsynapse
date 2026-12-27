const { getDefaultConfig } = require('expo/metro-config');

const config = getDefaultConfig(__dirname);
config.resolver.assetExts.push('wasm');
config.resolver.sourceExts.push('po');
config.transformer.babelTransformerPath = require.resolve('@lingui/metro-transformer/expo');

module.exports = config;
