// Which hosts serve a site. Only shown once there is more than one group to choose from.
import type { Site } from "@/api/model";
import { defaultGroup, useGroups } from "@/lib/groups";
import { Card } from "./layout";
import { Switch } from "./ui/controls";

type Props = { site: Site; change: (part: Partial<Site>) => void };

export function SiteGroups({ site, change }: Props) {
  const groups = useGroups();
  const chosen = site.groups?.length ? site.groups : [defaultGroup];
  if (groups.length < 2) return null;
  const choose = (group: string, on: boolean) => {
    const next = on ? [...chosen, group].sort() : chosen.filter((g) => g !== group);
    if (next.length > 0) change({ groups: next });
  };
  return (
    <Card title="Host groups">
      <p className="mb-2 text-muted">Only hosts of these groups get this site and its certificate.</p>
      {groups.map((group) => (
        <Switch
          key={group}
          id={`group-${group}`}
          label={group}
          checked={chosen.includes(group)}
          onChange={(on) => choose(group, on)}
        />
      ))}
    </Card>
  );
}
