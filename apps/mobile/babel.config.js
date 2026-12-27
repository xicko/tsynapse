const iconPackage = '@tamagui/lucide-icons';

const iconImports = ({ types }) => ({
  name: 'icon-imports',
  visitor: {
    ImportDeclaration(path) {
      const { source, specifiers, importKind } = path.node;
      if (source.value !== iconPackage || importKind === 'type') return;
      path.replaceWithMultiple(
        specifiers
          .filter((specifier) => specifier.importKind !== 'type')
          .map((specifier) => {
            if (!types.isImportSpecifier(specifier)) {
              throw path.buildCodeFrameError(`Import each icon of ${iconPackage} by its name`);
            }
            const from = `${iconPackage}/icons/${specifier.imported.name}`;
            const declaration = types.importDeclaration([specifier], types.stringLiteral(from));
            return types.inherits(declaration, path.node);
          }),
      );
    },
  },
});

module.exports = (api) => {
  api.cache.forever();
  return {
    presets: ['babel-preset-expo'],
    plugins: ['@lingui/babel-plugin-lingui-macro', iconImports],
  };
};
