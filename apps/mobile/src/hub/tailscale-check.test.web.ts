import { tailscaleCheck } from './tailscale-check';

test('a page in a browser asks no phone about Tailscale', () => {
  expect(tailscaleCheck).toBeNull();
});
