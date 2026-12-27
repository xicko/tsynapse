const failures = /^(error|isError|isLoadingError)$/;

export const tellThemselves = ['useOpenTodos', 'useRememberedComputers'];

const isHook = (node) => {
  if (node?.type !== 'CallExpression') return false;
  const name = node.callee.name ?? node.callee.property?.name;
  return /^use[A-Z]/.test(name) && !tellThemselves.includes(name);
};

const isEmptyList = (node) => node.type === 'ArrayExpression' && node.elements.length === 0;

const keysOf = ({ properties }) => properties.map(({ key }) => key?.name);

const takesFailure = ({ id }) =>
  id.type === 'ObjectPattern' && keysOf(id).some((name) => failures.test(name));

function goesOn({ identifier }) {
  const { parent } = identifier;
  if (parent.type === 'MemberExpression' && parent.object === identifier) {
    return failures.test(parent.property.name);
  }
  if (parent.type === 'VariableDeclarator' && parent.id.type === 'ObjectPattern') {
    return takesFailure(parent);
  }
  return true;
}

function variableOf(name, scope) {
  for (let around = scope; around; around = around.upper) {
    const variable = around.set.get(name);
    if (variable) return variable;
  }
  return undefined;
}

const declaratorOf = (variable) => {
  const node = variable?.defs[0]?.node;
  return node?.type === 'VariableDeclarator' ? node : undefined;
};

function hidesFailure(source, scope) {
  if (isHook(source)) return true;
  if (source?.type !== 'Identifier') return false;
  const variable = variableOf(source.name, scope);
  return (
    isHook(declaratorOf(variable)?.init) &&
    !variable.references.some((reference) => !reference.init && goesOn(reference))
  );
}

const isDropped = (declarator, scope) =>
  declarator !== undefined &&
  declarator.id.type === 'ObjectPattern' &&
  !takesFailure(declarator) &&
  hidesFailure(declarator.init, scope);

const dataIn = (name, { id }) =>
  id.type === 'ObjectPattern' &&
  id.properties.some(({ key, value }) => key?.name === 'data' && value.name === name);

export const emptyForMissing = {
  'empty-for-missing': {
    meta: {
      type: 'problem',
      schema: [],
      messages: {
        hidden:
          "When this request fails, the list is empty and nobody says why. Call useTellMissing(query, 'what is missing'), or read its error. A hook that calls it itself stands in tellThemselves.",
      },
    },
    create: ({ report, sourceCode }) => ({
      'VariableDeclarator > ObjectPattern > Property[key.name="data"] > AssignmentPattern'(node) {
        const declarator = node.parent.parent.parent;
        const scope = sourceCode.getScope(node);
        if (isEmptyList(node.right) && isDropped(declarator, scope)) {
          report({ node, messageId: 'hidden' });
        }
      },
      'LogicalExpression[operator="??"]'(node) {
        if (!isEmptyList(node.right)) return;
        const scope = sourceCode.getScope(node);
        const left = node.left.type === 'ChainExpression' ? node.left.expression : node.left;
        if (left.type === 'MemberExpression') {
          if (left.property.name === 'data' && hidesFailure(left.object, scope)) {
            report({ node, messageId: 'hidden' });
          }
          return;
        }
        if (left.type !== 'Identifier') return;
        const declarator = declaratorOf(variableOf(left.name, scope));
        if (declarator && dataIn(left.name, declarator) && isDropped(declarator, scope)) {
          report({ node, messageId: 'hidden' });
        }
      },
    }),
  },
};
