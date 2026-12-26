const styleMakers = /^(styled|create|useAnimatedStyle)$/;
const statesOfTamagui = /^(hover|press|focus|focusVisible|focusWithin|disabled|enter|exit)Style$/;
const drawnWithTokens = new Set(['tamagui', '@tsynapse/ui', '@tamagui/lucide-icons']);

function definitionOf(node, sourceCode) {
  for (let scope = sourceCode.getScope(node); scope; scope = scope.upper) {
    const [definition] = scope.set.get(node.name)?.defs ?? [];
    if (definition) return definition;
  }
  return undefined;
}

function constantOf(node, sourceCode) {
  const definition = definitionOf(node, sourceCode);
  const isConstant = definition?.type === 'Variable' && definition.parent.kind === 'const';
  return isConstant && definition.node.id.type === 'Identifier' ? definition.node.init : undefined;
}

export function valuesOf(node, sourceCode, at = node) {
  const inside = (parts) =>
    parts.flatMap((part) => valuesOf(part, sourceCode, at === node ? part : at));
  switch (node?.type) {
    case 'Literal':
      return [{ at, value: node.value, direct: at === node }];
    case 'UnaryExpression': {
      const { value } = node.argument;
      const isNegative = node.operator === '-' && typeof value === 'number';
      return isNegative ? [{ at, value: -value, direct: at === node }] : [];
    }
    case 'ConditionalExpression':
      return inside([node.consequent, node.alternate]);
    case 'LogicalExpression':
      return inside([node.left, node.right]);
    case 'TSAsExpression':
    case 'TSSatisfiesExpression':
      return inside([node.expression]);
    case 'Identifier':
      return valuesOf(constantOf(node, sourceCode), sourceCode, at);
    default:
      return [];
  }
}

export const nameOfCall = ({ callee }) => callee.name ?? callee.property?.name ?? '';

export function keyOf({ type, key, computed }) {
  return type === 'Property' && !computed ? (key.name ?? key.value) : undefined;
}

function* above(node) {
  for (let up = node.parent; up; up = up.parent) yield up;
}

export function isInStyle(node) {
  for (const up of above(node)) {
    if (up.type === 'JSXAttribute') return /style$/i.test(up.name.name);
    if (up.type === 'CallExpression') return styleMakers.test(nameOfCall(up));
    if (up.type === 'Property' && /style$/i.test(keyOf(up) ?? '')) return true;
    if (up.type === 'VariableDeclarator') return /style$/i.test(up.id.name ?? '');
  }
  return false;
}

export function usesTokens({ properties }) {
  return properties.some(
    ({ value }) => typeof value?.value === 'string' && value.value.startsWith('$'),
  );
}

export function isDrawnWithTokens(element, sourceCode) {
  let { name } = element;
  while (name.type === 'JSXMemberExpression') name = name.object;
  const definition = definitionOf(name, sourceCode);
  if (definition?.type === 'ImportBinding') {
    return drawnWithTokens.has(definition.parent.source.value);
  }
  const made = definition?.node.init;
  return made?.type === 'CallExpression' && nameOfCall(made) === 'styled';
}

export function takesTokens(property, sourceCode) {
  if (usesTokens(property.parent)) return true;
  for (const up of above(property)) {
    if (up.type === 'CallExpression') return nameOfCall(up) === 'styled';
    if (up.type === 'JSXAttribute') {
      return statesOfTamagui.test(up.name.name) && isDrawnWithTokens(up.parent, sourceCode);
    }
  }
  return false;
}
