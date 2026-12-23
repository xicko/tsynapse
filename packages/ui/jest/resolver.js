const reactNativeResolver = require('@react-native/jest-preset/jest/resolver');
const animationResolver = require('react-native-reanimated/jest/resolver');

module.exports = (request, options) =>
  animationResolver(request, {
    ...options,
    defaultResolver: (path, settings) =>
      reactNativeResolver(path, { ...settings, defaultResolver: options.defaultResolver }),
  });
