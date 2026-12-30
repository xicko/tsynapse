import { explained } from './facts';

const mostTopics = 15;
const mostWords = 25;

const facts = Object.entries(explained).flatMap(([topic, all]) =>
  all.map((fact) => [topic, fact] as const),
);

test('few things need a sheet of their own', () => {
  expect(Object.keys(explained).length).toBeLessThanOrEqual(mostTopics);
});

test.each(facts)('%s: "%s" is one short fact', (_topic, fact) => {
  expect(fact.split(/\s+/).length).toBeLessThanOrEqual(mostWords);
  expect(fact).toMatch(/\.$/);
});
