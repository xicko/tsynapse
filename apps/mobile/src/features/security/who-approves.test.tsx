import type { Approvers } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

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

function show(approvers: Approvers, computersApprove = false) {
  hub.answer('get', '/approvers', approvers);
  hub.answer('get', '/settings', { ...hubAnswers['/settings'], computersApprove });
  hub.answer('patch', '/settings', ({ body }) => ({
    ...hubAnswers['/settings'],
    ...(body as object),
  }));
  renderWithHub(hub, <WhoApproves />);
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
