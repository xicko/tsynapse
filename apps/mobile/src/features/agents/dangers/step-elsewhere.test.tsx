import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

jest.mock('tsynapse-native', () => {
  const phone = jest.requireActual<{ readonly tsynapseNative: object }>('@/testing/fake-phone');
  return { ...phone, tsynapseNative: { ...phone.tsynapseNative, ownerKey: undefined } };
});

const agents = installFakeAgents();
const { hub } = agents;
const refusal = 'this step is dangerous, so allow it on your phone with your fingerprint';

test('a device without a key sends the step to the phone', async () => {
  hub.answer('get', '/approvers', {
    mayApprove: true,
    because: 'setting',
    items: [{ deviceId: 'phone', name: 'Pixel' }],
  });
  hub.fail('post', '/agent-approvals/{approvalId}/decision', 403, {
    type: 'urn:tsynapse:needs-phone',
    detail: refusal,
  });
  const session = agents.session({ state: 'waiting' });
  const approval = agents.approval(session, { dangers: ['becomes_root'] });
  await agents.open(`/agents/approvals/${approval.id}`);
  expect(await screen.findByText('Your phone has to approve this: Pixel.')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Ask the phone' }));
  expect(await screen.findByText('Sent. Open the message on Pixel.')).toBeOnTheScreen();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Deny' })).toBeEnabled());
});
