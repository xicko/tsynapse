import type { AgentArtifact, ChangeArtifactInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { json, problem } from '@/testing/fake-hub';

import { idOf, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const choose = async (name: string) => fireEvent.press(await screen.findByRole('radio', { name }));
const lastAsked = () => hub.requests.findLast(({ path }) => path === '/agent-artifacts')?.query;

let made: AgentArtifact[];

const artifact = (number: number, fields: Partial<AgentArtifact>): AgentArtifact => ({
  id: idOf(number),
  sessionId: idOf(77),
  sessionTitle: 'Repair the cart',
  kind: 'page',
  title: 'The plan',
  sequence: 2,
  at: new Date().toISOString(),
  reviewed: true,
  contentId: idOf(number + 100),
  ...fields,
});

beforeEach(() => {
  made = [
    artifact(803, { title: 'The shelves', reviewed: false }),
    artifact(802, { title: 'Two ways to pay' }),
    artifact(801, { kind: 'document', title: 'Prices', starred: true }),
  ];
  hub.answer('get', '/agent-artifacts', ({ query: { show = 'review', search = '' } }) => ({
    items: made
      .filter(({ title }) => title.toLowerCase().includes(search))
      .filter((one) => (show === 'review' ? !one.reviewed : show === 'all' || one.starred)),
  }));
  hub.answer('patch', '/agent-artifacts/{artifactId}', ({ path, body }) => {
    const { starred } = body as ChangeArtifactInputBody;
    made = made.map((one) => (path.endsWith(one.id) ? { ...one, starred } : one));
    return made.find(({ id }) => path.endsWith(id)) ?? artifact(1, {});
  });
});

test('the list to review has everything as another choice', async () => {
  const app = await agents.open('/agents?tab=artifacts');
  expect(await button(/^The shelves, Page · Repair the cart/)).toBeOnTheScreen();
  expect(screen.queryByText('Prices')).not.toBeOnTheScreen();
  await choose('All');
  expect(await button(/^Prices, Document · .*, with a star$/)).toBeOnTheScreen();
  expect(await button(/^The shelves, Page · .*, to review$/)).toBeOnTheScreen();
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ list: 'all' }));
  await choose('With a star');
  await waitFor(() => expect(screen.queryByText('The shelves')).not.toBeOnTheScreen());
  expect(await button(/^Prices, /)).toBeOnTheScreen();
});

test('the hub looks for the title, the kind and the project', async () => {
  const project = agents.project(agents.session({ title: 'The manager' }), []);
  await agents.open('/agents?tab=artifacts&list=all');
  fireEvent.changeText(await screen.findByLabelText('Search by title'), ' pay ');
  await waitFor(() => expect(screen.queryByText('Prices')).not.toBeOnTheScreen());
  expect(await button(/^Two ways to pay, /)).toBeOnTheScreen();
  await press('Filter');
  await choose('Pages');
  await choose(project.name);
  await press('Apply');
  await waitFor(() =>
    expect(lastAsked()).toMatchObject({ search: 'pay', kind: 'page', projectId: project.id }),
  );
  await press('Remove Pages');
  await waitFor(() => expect(lastAsked()).not.toHaveProperty('kind'));
  fireEvent.changeText(screen.getByLabelText('Search by title'), 'nowhere');
  expect(await screen.findByText('Nothing found')).toBeOnTheScreen();
});

test('a star is given and taken in the menu of a row', async () => {
  await agents.open('/agents?tab=artifacts&list=all');
  await press('More for Two ways to pay');
  await press('Keep it here with a star');
  expect(await button(/^Two ways to pay, .*, with a star$/)).toBeOnTheScreen();
  await choose('With a star');
  await press('More for Prices');
  await press('Take the star away');
  await waitFor(() => expect(screen.queryByText('Prices')).not.toBeOnTheScreen());
  expect(await button(/^Two ways to pay, /)).toBeOnTheScreen();
});

test('it says when the computer did not give what got a star', async () => {
  const { contentId: _, ...named } = artifact(804, { address: '~/plan.md' });
  made = [named];
  await agents.open('/agents?tab=artifacts&list=all');
  await press('More for The plan');
  await press('Keep it here with a star');
  expect(await screen.findByText('Only its name is kept so far')).toBeOnTheScreen();
});

test('a star that the hub refused is not shown', async () => {
  hub.fail('patch', '/agent-artifacts/{artifactId}', 404, { detail: 'there is a newer version' });
  await agents.open('/agents?tab=artifacts&list=all');
  await press('More for Two ways to pay');
  await press('Keep it here with a star');
  expect(await screen.findByText('The star did not change')).toBeOnTheScreen();
  expect(await button(/^Two ways to pay, Page · [^,]*$/)).toBeOnTheScreen();
});

test('it asks before the last thing that keeps something goes', async () => {
  made = [artifact(805, { title: 'Prices', starred: true, onlyStar: true, sequence: 0 })];
  await agents.open('/agents?tab=artifacts&list=starred');
  await press('More for Prices');
  await press('Take the star away');
  expect(await screen.findByText(/^Only the star still keeps "Prices"/)).toBeOnTheScreen();
  await press('Cancel');
  await waitFor(() => expect(screen.queryByText(/^Only the star/)).not.toBeOnTheScreen());
  expect(await button(/^Prices, .*, with a star$/)).toBeOnTheScreen();
  await press('More for Prices');
  await press('Take the star away');
  await press('Take it away');
  await waitFor(() => expect(made[0]?.starred).toBe(false));
});

test('a file that was sent has no star', async () => {
  made = [artifact(806, { kind: 'file', title: 'report.pdf', reviewed: false })];
  await agents.open('/agents?tab=artifacts&list=all');
  await press('More for report.pdf');
  expect(await button('Mark as reviewed')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Keep it here with a star' })).not.toBeOnTheScreen();
});

test('an older hub shows what is to review and says that it needs an update for the rest', async () => {
  const errors = [{ message: 'unknown query parameter', location: 'query.show' }];
  hub.respond('get', '/agent-artifacts', ({ query: { show } }) =>
    show ? problem(422, { errors }) : json(200, { items: made }),
  );
  hub.fail('patch', '/agent-artifacts/{artifactId}', 404, { detail: 'no route for PATCH /api' });
  await agents.open('/agents?tab=artifacts');
  await press('More for Two ways to pay');
  await press('Keep it here with a star');
  expect(await screen.findByText(/needs an update for this/)).toBeOnTheScreen();
  await choose('All');
  expect(await screen.findByText('Could not load what your agents made')).toBeOnTheScreen();
  expect(await screen.findAllByText(/needs an update for this/)).not.toHaveLength(0);
});
