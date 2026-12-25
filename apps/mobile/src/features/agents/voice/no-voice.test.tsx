import { screen } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();

test('without speech recognition of its own a device shows no microphone', async () => {
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  expect(screen.queryByRole('button', { name: 'Speak a message' })).toBeNull();
});
