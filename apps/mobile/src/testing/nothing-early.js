const ofTheProduct = /(?:apps\/mobile\/(?:src|modules)|packages\/ui\/src)\/.*/;
const early = Object.keys(require.cache)
  .filter((path) => !path.includes('/testing/'))
  .flatMap((path) => ofTheProduct.exec(path) ?? []);

if (early.length > 0) {
  throw new Error(
    `The setup of the tests loads ${early.join(', ')} before the jest.mock of a test file, so no test can replace what it imports. Load it in src/testing/fresh-app.ts, which runs before each test.`,
  );
}
