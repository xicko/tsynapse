import { fileURLToPath } from 'node:url';

const source = fileURLToPath(import.meta.resolve('axe-core/axe.min.js'));
const standards = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];
const alsoWanted = ['aria-dialog-name', 'aria-text', 'presentation-role-conflict', 'tabindex'];
const leftOut = new Set(['label-content-name-mismatch', 'scrollable-region-focusable']);

const lacksOnlyItsLevel = ({ id }, { html }) =>
  id === 'aria-required-attr' && html.includes('role="heading"');
const short = (html) => html.replace(/ (class|style)="[^"]*"/g, '').slice(0, 160);

export async function readByAxe(page, only) {
  await page.addScriptTag({ path: source });
  const violations = await page.evaluate(
    async ({ tags, extra, left, chosen }) => {
      const wanted = [...window.axe.getRules(tags).map(({ ruleId }) => ruleId), ...extra];
      const values = chosen ?? wanted.filter((rule) => !left.includes(rule));
      const read = await window.axe.run(document, {
        runOnly: { type: 'rule', values },
        resultTypes: ['violations'],
      });
      return read.violations;
    },
    { tags: standards, extra: alsoWanted, left: [...leftOut], chosen: only },
  );
  return violations.flatMap((violation) =>
    violation.nodes
      .filter((node) => !lacksOnlyItsLevel(violation, node))
      .map(({ html }) => `${violation.help}: ${short(html)}`),
  );
}
