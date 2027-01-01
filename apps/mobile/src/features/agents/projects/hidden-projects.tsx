import { plural, t } from '@lingui/core/macro';
import { EyeOff } from '@tamagui/lucide-icons';
import { Group, Row, Section, withoutPicture } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';

import { openProject } from '../open-agent';

import { useHiddenProjects } from './project-queries';
import { agentsIn } from './project-words';

export function HiddenProjects() {
  const query = useHiddenProjects(true);
  useTellMissing(query, t`hidden projects`);
  const projects = query.data ?? [];
  return (
    <LatePart
      isHere={projects.length > 0}
      label={t`Hidden projects`}
      detail={plural(projects.length, { one: 'Show # project', other: 'Show # projects' })}
      icon={EyeOff}
      pb="$4"
    >
      <Section label={t`Hidden projects`}>
        <Group>
          {projects.map((project) => (
            <Row
              key={project.id}
              title={revealHidden(project.name)}
              icon={withoutPicture('a list of projects, all the same')}
              detail={plural(agentsIn(project), {
                one: '# conversation',
                other: '# conversations',
              })}
              onPress={() => openProject(project.id)}
            />
          ))}
        </Group>
      </Section>
    </LatePart>
  );
}
