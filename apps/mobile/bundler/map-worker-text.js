const { getCacheKey, transform } = require('@lingui/metro-transformer/expo');

const mapWorker = /[\\/]maplibre-gl[\\/]dist[\\/]maplibre-gl-csp-worker\.js$/;

function asText({ src, options }) {
  const isInPhonePage = Boolean(options.customTransformOptions?.dom);
  return `export default ${isInPhonePage ? JSON.stringify(src) : 'undefined'};`;
}

module.exports = {
  getCacheKey,
  transform: (file) =>
    transform(mapWorker.test(file.filename) ? { ...file, src: asText(file) } : file),
};
