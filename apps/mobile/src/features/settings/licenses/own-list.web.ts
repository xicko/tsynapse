export async function readOwnList(): Promise<string | undefined> {
  const answer = await fetch('/licenses.txt');
  if (!answer.ok) throw new Error(`Could not read the list (${answer.status})`);
  const list = await answer.text();
  return list.startsWith('<') ? undefined : list;
}
