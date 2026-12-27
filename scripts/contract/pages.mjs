export function listsWithoutPages({ paths, components }) {
  const resolved = (schema) =>
    schema?.$ref ? components.schemas[schema.$ref.split('/').at(-1)] : schema;
  return Object.entries(paths)
    .filter(([, { get }]) => {
      const answer = get?.responses['200']?.content?.['application/json'];
      const { items, nextCursor } = resolved(answer?.schema)?.properties ?? {};
      const asked = new Set(get?.parameters?.map(({ name }) => name));
      return items && !(nextCursor && asked.has('cursor') && asked.has('limit'));
    })
    .map(([path]) => path)
    .sort();
}
