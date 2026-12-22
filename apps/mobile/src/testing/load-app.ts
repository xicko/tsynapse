import { renderRouter } from 'expo-router/testing-library';

const longestLoad = 120_000;

export function loadAppBeforeTests() {
  beforeAll(() => {
    renderRouter('./src/app', { initialUrl: '/' }).unmount();
  }, longestLoad);
}
