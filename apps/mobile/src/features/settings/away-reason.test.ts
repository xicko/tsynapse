import { awayReason } from './away-reason';

type Files = { readonly readFileSync: (file: string, encoding: 'utf8') => string };

const { readFileSync } = jest.requireActual<Files>('node:fs');
const root = (expect.getState().testPath ?? '').replace(/apps.mobile.+$/, '');

test('each reason that Tailscale is away has a sentence of the app', () => {
  const source = readFileSync(`${root}server/internal/identity/identity.go`, 'utf8');
  const written = [...source.matchAll(/^\t\w+ +AwayError = "(.+)"$/gm)];
  expect(written.length).toBeGreaterThan(3);
  for (const [, reason = ''] of written) expect(awayReason(reason)).not.toBe(reason);
});

test('another reason stays as it is', () => {
  expect(awayReason('the hub closed the link')).toBe('the hub closed the link');
});
