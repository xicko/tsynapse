import type { Approvers } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { MissingLine } from '@/queries/missing-line';
import { PartsOfPage, usePageParts } from '@/queries/missing-parts';
import { hubAnswers } from '@/testing/every-answer/hub';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { WhoApproves } from './who-approves';

const hub = installFakeHub();
const phone: Approvers = {
  mayApprove: true,
  because: 'phone',
  items: [{ deviceId: 'phone', name: 'Pixel' }],
};

function Page() {
  const parts = usePageParts();
  return (
    <PartsOfPage value={parts}>
      <MissingLine parts={parts} />
      <WhoApproves />
    </PartsOfPage>
  );
}

beforeEach(() => hub.answer('get', '/consents', { items: [] }));

function show(approvers: Approvers, computersApprove = false) {
  hub.answer('get', '/approvers', approvers);
  hub.answer('get', '/settings', { ...hubAnswers['/settings'], computersApprove });
  hub.answer('patch', '/settings', ({ body }) => ({
    ...hubAnswers['/settings'],
    ...(body as object),
  }));
  renderWithHub(hub, <Page />);
}

test('a phone lets computers approve, too', async () => {
  show(phone);
  expect(
    await screen.findByText('Only your phone approves what agents ask for: Pixel.'),
  ).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('switch', { name: 'Computers may approve, too' }));
  await waitFor(() =>
    expect(hub.requests.filter(({ method }) => method === 'PATCH')).toHaveLength(1),
  );
});

test('a computer can only take that back', async () => {
  show({ ...phone, mayApprove: false, refusal: 'only your phone or tablet can approve this' });
  expect(
    await screen.findByText('Only your phone approves what agents ask for: Pixel.'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('switch')).toBeNull();
});

test('a computer keeps the switch while it may approve', async () => {
  show({ ...phone, because: 'setting' }, true);
  expect(
    await screen.findByText('Your phones and computers approve what agents ask for.'),
  ).toBeOnTheScreen();
  expect(await screen.findByRole('switch')).toBeChecked();
});

test('without a phone the page says that computers approve', async () => {
  show({ mayApprove: true, because: 'no-phone', items: [] });
  expect(
    await screen.findByText(
      'Your computers approve what agents ask for, until you open tsynapse on a phone.',
    ),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('switch')).toBeNull();
});

test.each([
  ['who approves', '/approvers'],
  ['requests of computers', '/consents'],
] as const)('says that it does not know %s, and asks again', async (what, path) => {
  hub.fail('get', path, 500);
  if (path === '/consents') show(phone);
  else renderWithHub(hub, <Page />);
  expect(await screen.findByText(`Did not load: ${what}`)).toBeOnTheScreen();
  hub.answer('get', '/approvers', phone);
  hub.answer('get', '/consents', { items: [] });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  await waitFor(() => expect(screen.queryByText(/^Did not load/)).not.toBeOnTheScreen());
  expect(
    screen.getByText('Only your phone approves what agents ask for: Pixel.'),
  ).toBeOnTheScreen();
});

test('the section stays in its place when it did not load', async () => {
  hub.fail('get', '/approvers', 500);
  renderWithHub(hub, <Page />);
  expect(await screen.findByText('Could not load who approves.')).toBeOnTheScreen();
  expect(screen.getByRole('heading', { name: 'Who approves' })).toBeOnTheScreen();
});
