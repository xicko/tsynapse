import { ownRelease } from './own-release';

const mockConfig: { extra?: Record<string, unknown> } = {};

jest.mock('expo-constants', () => ({
  __esModule: true,
  default: {
    get expoConfig() {
      return mockConfig;
    },
  },
}));

test.each([
  [{ release: '2026-12-22-0123456789ab' }, '2026-12-22-0123456789ab'],
  [{ release: '' }, undefined],
  [{ release: 7 }, undefined],
  [undefined, undefined],
])('the release in %j is %s', (extra, release) => {
  mockConfig.extra = extra;
  expect(ownRelease()).toBe(release);
});
