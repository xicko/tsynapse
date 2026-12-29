const ownSpelling = /^(?:tsynapse\b|\p{Ll}+\p{Lu})/u;

const withCapital = (text: string) =>
  ownSpelling.test(text) ? text : text.charAt(0).toUpperCase() + text.slice(1);

export function sentence(text: string): string {
  const capital = withCapital(text.trim());
  return /[.!?…]$/.test(capital) ? capital : `${capital}.`;
}
