import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../../testing/fake-agents';

const agents = installFakeAgents();

const field = () => screen.getByLabelText('Message to the agent');

async function quote() {
  fireEvent.press(await screen.findByRole('button', { name: 'More for this answer' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Quote' }));
}

test('one press on a part of an answer puts it into the message as a quote', async () => {
  const session = agents.session({ state: 'idle' });
  agents.write(session, {
    text: 'The port is taken.\n\n- Use another port\n- Stop the other program',
  });
  await agents.open(`/agents/${session.id}`);
  await quote();
  fireEvent.press(await screen.findByRole('button', { name: 'Use another port' }));
  await waitFor(() => expect(field()).toHaveDisplayValue('> - Use another port\n\n'));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Use another port' })).not.toBeOnTheScreen(),
  );
  await quote();
  fireEvent.press(await screen.findByRole('button', { name: 'The port is taken.' }));
  await waitFor(() =>
    expect(field()).toHaveDisplayValue('> - Use another port\n\n\n> The port is taken.\n\n'),
  );
});
