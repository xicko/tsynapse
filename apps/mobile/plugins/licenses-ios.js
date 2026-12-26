const { IOSConfig, withPodfile, withXcodeProject } = require('expo/config-plugins');

const fileName = 'licenses.txt';
const hook = `
post_integrate do |installer|
  pods = installer.aggregate_targets.flat_map(&:pod_targets).uniq(&:pod_name).map do |target|
    spec = target.root_spec
    text = target.file_accessors.map(&:license).compact.first
    { name: spec.name, version: spec.version.to_s, license: spec.license, source: spec.homepage, file: text&.to_s }
  end
  writer = File.join(__dir__, '..', 'scripts', 'write-iphone-licenses.mjs')
  IO.popen(['node', writer], 'w') { |input| input.write(JSON.generate(pods)) }
  raise 'the licenses of the iPhone app could not be written' unless $?.success?
end
`;

function withHook(config) {
  return withPodfile(config, (change) => {
    const { contents } = change.modResults;
    if (!contents.includes(hook)) change.modResults.contents = contents + hook;
    return change;
  });
}

function withFile(config) {
  return withXcodeProject(config, (change) => {
    const { projectName } = change.modRequest;
    const filepath = `${projectName}/${fileName}`;
    if (!change.modResults.hasFile(filepath)) {
      IOSConfig.XcodeUtils.addResourceFileToGroup({
        filepath,
        groupName: projectName,
        project: change.modResults,
        isBuildFile: true,
      });
    }
    return change;
  });
}

module.exports = (config) => withFile(withHook(config));
