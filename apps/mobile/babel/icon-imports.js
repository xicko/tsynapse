const packageName = '@tamagui/lucide-icons';

module.exports = ({ types }) => ({
  name: 'icon-imports',
  visitor: {
    ImportDeclaration(path) {
      const { source, specifiers, importKind } = path.node;
      if (source.value !== packageName || importKind === 'type') return;
      path.replaceWithMultiple(
        specifiers
          .filter((specifier) => specifier.importKind !== 'type')
          .map((specifier) => {
            if (!types.isImportSpecifier(specifier)) {
              throw path.buildCodeFrameError(`Import each icon of ${packageName} by its name`);
            }
            const from = `${packageName}/icons/${specifier.imported.name}`;
            return types.importDeclaration([specifier], types.stringLiteral(from));
          }),
      );
    },
  },
});
