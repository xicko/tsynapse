const parts = ['Why', 'Ideas weighed', 'Change', 'Checked', 'Not checked'];
const headings = [
  /^#{1,4} +(?<name>[^:]+):?$/,
  /^\*\*(?<name>[^*]+?)(?:[:,]\*\*|\*\*:|\*\*$)(?<rest>.*)$/,
  new RegExp(`^\\*\\*(?<name>${parts.join('|')})\\*\\*(?<rest>.*)$`),
];
const plan = /^(?:(?:Closes|Part of|Refs|Stacked on):? #\d+(?:,? (?:and )?#\d+)*[.,]? ?)+$/;

function headingOf(line) {
  return headings.map((pattern) => pattern.exec(line)?.groups).find(Boolean);
}

export function readRequest(text) {
  const sections = new Map([['', []]]);
  const plans = [];
  let current = sections.get('');
  for (const line of text.replaceAll('\r', '').split('\n')) {
    const heading = headingOf(line);
    if (heading) {
      current = [heading.rest?.trim() ?? ''];
      sections.set(heading.name.trim(), current);
    } else if (plan.test(line)) plans.push(line.trim());
    else current.push(line);
  }
  const section = (name) => sections.get(name)?.join('\n').trim() ?? '';
  return { why: section('Why') || section(''), ideas: section('Ideas weighed'), plans };
}
