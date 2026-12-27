import { EyeOff } from '@tamagui/lucide-icons';
import { Group, Row, Section, withoutPicture } from '@tsynapse/ui';

import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';

import { openProject } from '../open-agent';
import { revealHidden } from '../text/plain-text';

import { useHiddenProjects } from './project-queries';
import { countOf } from './project-words';

export function HiddenProjects() {
  const query = useHiddenProjects(true);
  useTellMissing(query, 'hidden projects');
  const projects = query.data ?? [];
  return (
    <LatePart
      isHere={projects.length > 0}
      label="Hidden projects"
      detail={`Show ${countOf(projects.length, 'project')}`}
      icon={EyeOff}
      pb="$4"
    >
      <Section label="Hidden projects">
        <Group>
          {projects.map(({ id, name, workers, others, manager }) => (
            <Row
              key={id}
              title={revealHidden(name)}
              icon={withoutPicture('a list of projects, all the same')}
              detail={countOf(workers.total + others.total + (manager ? 1 : 0), 'conversation')}
              onPress={() => openProject(id)}
            />
          ))}
        </Group>
      </Section>
    </LatePart>
  );
}
