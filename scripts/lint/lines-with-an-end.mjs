const text = /^(Text|PlainText|Problem|Name|Spoken|YStack)$/;

const nameOf = ({ openingElement }) => openingElement.name.name ?? '';

const valueOf = ({ openingElement }, name) => {
  const { value } = openingElement.attributes.find((one) => one.name?.name === name) ?? {};
  return value === undefined ? undefined : (value?.expression ?? value ?? true);
};

const isOne = (node, name) => valueOf(node, name)?.value === 1;

const wraps = (line) =>
  valueOf(line, 'flexWrap') !== undefined ||
  line.openingElement.attributes.some(({ argument }) => argument?.name === 'endGoesBelow');

function partsIn(node) {
  switch (node?.type) {
    case 'JSXElement':
      return [node];
    case 'JSXFragment':
      return node.children.flatMap(partsIn);
    case 'JSXExpressionContainer':
      return partsIn(node.expression);
    case 'ConditionalExpression':
      return [...partsIn(node.consequent), ...partsIn(node.alternate)];
    case 'LogicalExpression':
      return partsIn(node.right);
    default:
      return [];
  }
}

const isButtonWithWords = (node) =>
  nameOf(node) === 'Button' && !node.openingElement.selfClosing && !isOne(node, 'flex');

const growsAndShrinks = (node) => {
  const basis = valueOf(node, 'flexBasis');
  return isOne(node, 'grow') && isOne(node, 'shrink') && basis !== undefined && basis.value !== 0;
};

const rule = (message, find) => ({
  meta: { type: 'problem', schema: [], messages: { found: message } },
  create: ({ report }) => ({
    JSXElement(line) {
      if (nameOf(line) !== 'XStack') return;
      const node = find(line, line.children.flatMap(partsIn));
      if (node) report({ node: node.openingElement, messageId: 'found' });
    },
  }),
});

const hasRoom = rule(
  'With large letters this button leaves the text no room. Take InfoRow or ActionLine, or give the line endGoesBelow and the text textBeforeAnEnd() of @tsynapse/ui.',
  (line, parts) => {
    if (wraps(line)) return undefined;
    const first = parts.findIndex((part) => text.test(nameOf(part)) && isOne(part, 'flex'));
    return first < 0 ? undefined : parts.slice(first + 1).find(isButtonWithWords);
  },
);

const wrapsOnPhones = rule(
  'A phone counts the only part that grows and shrinks as 0 wide, so this line never wraps there. Take textBeforeAnEnd() of @tsynapse/ui, or shrink={0} with maxW="100%".',
  (line, parts) => {
    const found = parts.filter(growsAndShrinks);
    return wraps(line) && found.length === 1 ? found[0] : undefined;
  },
);

export const linesWithAnEnd = { 'end-has-room': hasRoom, 'wraps-on-phones': wrapsOnPhones };
