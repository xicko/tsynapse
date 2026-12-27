const rows =
  /^(Row|SwitchRow|InfoRow|FactRow|Fact|FactFold|DesktopSwitch|StatusRow|CopyRow|NodeNote|VitalWords|VitalRow)$/;
const groups = /^(Group|FactSection|Facts)$/;

const nameOf = ({ openingElement }) => openingElement.name.name ?? '';

const iconOf = ({ openingElement }) =>
  openingElement.attributes.find(({ name }) => name?.name === 'icon')?.value;

function together(one, other) {
  const names = new Set(one.map(({ value }) => value));
  return [...one, ...other.filter(({ value }) => !names.has(value))];
}

function namedIn(node) {
  if (node?.type === 'JSXExpressionContainer') return namedIn(node.expression);
  if (node?.type === 'ConditionalExpression') {
    return together(namedIn(node.consequent), namedIn(node.alternate));
  }
  return typeof node?.value === 'string' ? [node] : [];
}

function picturesBelow(node, keysOf) {
  if (node.type === 'ConditionalExpression') {
    const ways = [node.consequent, node.alternate].map((way) => picturesBelow(way, keysOf));
    return together(...ways);
  }
  if (node.type === 'JSXElement' && groups.test(nameOf(node))) return [];
  const own = node.type === 'JSXElement' && rows.test(nameOf(node)) ? namedIn(iconOf(node)) : [];
  return [...own, ...belowEach(node, keysOf)];
}

const belowEach = (node, keysOf) =>
  (keysOf[node.type] ?? [])
    .flatMap((key) => node[key] ?? [])
    .flatMap((child) => picturesBelow(child, keysOf));

const problem = (messages, create) => ({
  meta: { type: 'problem', schema: [], messages },
  create,
});

const once = problem(
  {
    twice:
      'The picture "{{value}}" is in this group already. Give the row its own from `pictures`, so that a glance finds it.',
  },
  ({ report, sourceCode }) => ({
    JSXElement(node) {
      if (!groups.test(nameOf(node))) return;
      const seen = new Set();
      for (const icon of belowEach(node, sourceCode.visitorKeys)) {
        const { value } = icon;
        if (seen.has(value)) report({ node: icon, messageId: 'twice', data: { value } });
        seen.add(value);
      }
    },
  }),
);

const byName = problem(
  {
    named:
      'Name what the row stands for, such as icon="backup". `pictures` in packages/ui/src/theme says which picture that is, so it looks the same on every page.',
  },
  ({ report }) => ({
    JSXElement(node) {
      const { expression } = (rows.test(nameOf(node)) && iconOf(node)) || {};
      const isPicture = expression?.type === 'Identifier' && /^[A-Z]/.test(expression.name);
      if (isPicture) report({ node: expression, messageId: 'named' });
    },
  }),
);

export const picturesInRows = { 'picture-once': once, 'picture-by-name': byName };
