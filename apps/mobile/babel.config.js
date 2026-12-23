module.exports = (api) => {
  api.cache.forever();
  return {
    presets: [require.resolve('expo/internal/babel-preset')],
    plugins: [require.resolve('./babel/icon-imports.js')],
  };
};
