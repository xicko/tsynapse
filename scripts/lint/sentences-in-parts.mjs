const marked = "TaggedTemplateExpression[tag.name='t'] > TemplateLiteral";
const aWord = '/[a-z]{2}/i';
const says = `:matches(TaggedTemplateExpression[tag.name='t'], CallExpression[callee.name=/^(t|plural)$/], Literal[value=${aWord}], TemplateLiteral:has(> TemplateElement[value.raw=${aWord}]))`;

export const sentencesInParts = [
  {
    selector: `${marked} :matches(ConditionalExpression, LogicalExpression):has(> ${says})`,
    message:
      'Choose between whole sentences, isIt ? t`…` : t`…`. Another language puts its words in another order, so nobody can translate a part.',
  },
  {
    selector: `${marked} CallExpression[callee.name='plural']`,
    message:
      'Write the whole sentence in each branch of plural. Another language puts its words in another order, so nobody can translate a part.',
  },
  {
    selector:
      "ConditionalExpression[test.operator='==='][test.right.value=1][consequent.tag.name='t'][alternate.tag.name='t']",
    message:
      "Use plural of @lingui/core/macro with a whole sentence for each number: plural(count, { one: '# file waits', other: '# files wait' }).",
  },
];
