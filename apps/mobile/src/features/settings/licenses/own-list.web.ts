export async function readOwnList(): Promise<string | undefined> {
  const answer = await fetch('/licenses.txt');
  if (!answer.ok) throw new Error(`The list could not be read (${answer.status})`);
  const list = await answer.text();
  return list.startsWith('<') ? undefined : list;
}
