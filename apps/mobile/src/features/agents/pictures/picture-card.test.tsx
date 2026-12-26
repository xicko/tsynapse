import { fireEvent, screen } from '@testing-library/react-native';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const shot = { id: idOf(901), name: 'shot.png', mediaType: 'image/png', sizeBytes: 2_048 };

const mockImage = jest.fn((_props: Readonly<Record<string, unknown>>) => null);
jest.mock('expo-image', () => ({
  Image: (props: Readonly<Record<string, unknown>>) => mockImage(props),
}));

beforeEach(() => mockImage.mockClear());

const asked = () => new Set(mockImage.mock.calls.map(([{ source }]) => source));

async function shown(attachments: (typeof shot)[]) {
  agents.known.nodes.push(computer('desk'));
  const session = agents.session({ state: 'idle' });
  agents.write(session, { kind: 'picture', text: 'The \u202enew page', attachments });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/^The .*new page$/)).toBeOnTheScreen();
  expect(screen.queryByText(/\u202e/)).not.toBeOnTheScreen();
}

test('a picture of an agent comes from the hub, says who shows it, and opens large', async () => {
  await shown([shot]);
  const uri = `${agents.hub.url}/api/v1/agent-attachments/${shot.id}/content`;
  expect(asked()).toEqual(new Set([{ uri }]));
  expect(screen.getByText(/^Picture from the agent · /)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^Look at the picture: The / }));
  expect(await screen.findByRole('button', { name: 'Close' })).toBeOnTheScreen();
});

test('only a picture that is on the hub is asked for', async () => {
  await shown([{ ...shot, mediaType: 'application/octet-stream' }]);
  expect(asked().size).toBe(0);
  expect(screen.getByText(/no longer on the hub/)).toBeOnTheScreen();
});
