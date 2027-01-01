import { readFileSync } from 'node:fs';

import { answersOfOne, everyAnswer } from '../../src/testing/every-answer/index.ts';

const contract = JSON.parse(
  readFileSync(new URL('../../../../packages/api/openapi.json', import.meta.url), 'utf8'),
);
const documents = {
  'text/html': '<!doctype html><title>Page</title><h1>How the cart works</h1><p>Some words.</p>',
  'text/plain': 'Some words',
  'image/jpeg': readFileSync(new URL('../../assets/icon.png', import.meta.url)),
};
const emptyMap = { version: 8, sources: {}, layers: [{ id: 'background', type: 'background' }] };
const neverEmpty = new Set(['/devices', '/programs', '/problems', '/security-kinds']);

const placesIn = (template) => template.split('{').length;
const patternOf = (template) => new RegExp(`^${template.replace(/\{[^}]+\}/g, '([^/]+)')}$`);

const templates = Object.keys(contract.paths)
  .map((template) => ({ template, pattern: patternOf(template) }))
  .toSorted((one, other) => placesIn(one.template) - placesIn(other.template));

const successOf = (operation) =>
  Object.entries(operation?.responses ?? {}).find(([status]) => status.startsWith('2'));

export const operationOf = (path, method = 'GET') =>
  templates.find(
    ({ template, pattern }) => pattern.test(path) && contract.paths[template][method.toLowerCase()],
  )?.template;

const bodyOf = (operation) => {
  const [status, success] = successOf(operation);
  const [type, content] = Object.entries(success.content ?? {})[0] ?? [];
  return { status: Number(status), type, schema: content?.schema?.$ref };
};

const answersBySchema = new Map(
  Object.entries(everyAnswer).map(([template, answer]) => [
    bodyOf(contract.paths[template].get).schema,
    answer,
  ]),
);

function answerOfOne(path, search) {
  const chat = search?.get('with');
  if (chat) return answersOfOne[`${path}?with=${chat}`];
  return answersOfOne[`${path}?path=${search?.get('path')}`] ?? answersOfOne[path];
}

function valueOf(template, path, schema, search) {
  const list = everyAnswer[template.replace(/\/\{[^}]+\}$/, '')];
  const id = path.split('/').at(-1);
  return (
    answerOfOne(path, search) ??
    list?.items?.find((item) => item.id === id) ??
    everyAnswer[template] ??
    answersBySchema.get(schema) ??
    {}
  );
}

const json = (body, status = 200) => ({
  status,
  contentType: status < 400 ? 'application/json' : 'application/problem+json',
  body: JSON.stringify(body),
});

export const problem = (status, detail, type) =>
  json({ title: 'Failed', status, detail, type }, status);

function onlyOfProject(value, projectId) {
  if (!projectId || !value.items) return value;
  return { ...value, items: value.items.filter((item) => item.projectId === projectId) };
}

const artifactLists = {
  review: ({ reviewed }) => !reviewed,
  starred: ({ starred }) => starred,
};

function onlyOfList(value, template, list) {
  const isIn = template === '/agent-artifacts' && artifactLists[list];
  return isIn ? { ...value, items: value.items.filter(isIn) } : value;
}

const onlyOfDevice = (value, template, deviceId) =>
  template === '/explorer/jobs' && deviceId
    ? { ...value, items: value.items.filter((job) => job.deviceId === deviceId) }
    : value;

function answerTo({ path, method = 'GET', search }, change) {
  if (path.startsWith('/map/tiles/styles/')) return json(emptyMap);
  const template = operationOf(path, method);
  if (!template) return problem(404, `the contract has no ${method} ${path}`);
  const { status, type, schema } = bodyOf(contract.paths[template][method.toLowerCase()]);
  if (!type) return { status, body: '' };
  if (documents[type]) return { status, contentType: type, body: documents[type] };
  if (type !== 'application/json') return problem(404, 'there is no such file');
  const found = valueOf(template, path, schema, search);
  if (found?.refusal)
    return problem(found.refusal.status, found.refusal.detail, found.refusal.type);
  const everything = onlyOfList(found, template, search?.get('show') ?? 'review');
  const ofProject = onlyOfProject(everything, search?.get('projectId'));
  const value = onlyOfDevice(ofProject, template, search?.get('deviceId'));
  return json(change(value, template), status);
}

export const fullAnswer = (request) => answerTo(request, (value) => value);

export const emptyAnswer = (request) =>
  answerTo(request, (value, template) =>
    value.items && !neverEmpty.has(template) ? { ...value, items: [] } : value,
  );
