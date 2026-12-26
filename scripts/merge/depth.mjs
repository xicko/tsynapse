const small = [
  /\.(css|jpe?g|md|png|svg|webp)$/,
  /^(LICENSE|\.gitleaksignore)$/,
  /^server\/.*(_test\.go|\/testdata\/[^/]+)$/,
  /^(apps|deploy|packages|scripts)\/.*\.test(\.web)?\.(mjs|tsx?)$/,
];

export function depthFor(files) {
  return files.every((file) => small.some((pattern) => pattern.test(file))) ? 'static' : 'quick';
}
