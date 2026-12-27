const said = '/^(detail|failure|message|obstacle|problem|reason)$/';
export const saidByTheHub = [
  `CallExpression[callee.property.name=/^(endsWith|includes|match|startsWith)$/]:matches([callee.object.name=${said}], [callee.object.property.name=${said}]) > Literal.arguments[value=/\\S \\S/]`,
  `CallExpression[callee.property.name=/^(exec|test)$/]:matches([arguments.0.name=${said}], [arguments.0.property.name=${said}])[callee.object.regex.pattern=/\\w \\w/]`,
  `BinaryExpression[operator=/^[!=]==$/]:matches([left.name=${said}], [left.property.name=${said}]) > Literal.right[value=/\\S \\S/]`,
].map((selector) => ({
  selector,
  message:
    'The hub answers in the language of the reader and can say it in other words tomorrow. Let it send a type or a kind, and ask for that.',
}));
