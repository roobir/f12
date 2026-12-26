// Which messages the syslog export sends.
import type { Syslog } from "@/api/syslog";
import { Card } from "./layout";
import { Switch } from "./ui/controls";

export function SyslogContent({ body, change }: { body: Syslog; change: (part: Partial<Syslog>) => void }) {
  return (
    <Card title="What to send">
      <Switch id="events" label="Event log" checked={body.events} onChange={(events) => change({ events })}>
        Problems when they start and end, and news such as updates and renewed certificates.
      </Switch>
      <Switch id="attacks" label="Attacks" checked={body.attacks} onChange={(attacks) => change({ attacks })}>
        Requests that the attack filter blocked or reported, with visitor, site, path and rules.
      </Switch>
      {body.attacks && (
        <Switch
          id="matches"
          label="Matched text of attacks"
          checked={body.matches}
          onChange={(matches) => change({ matches })}
        >
          What a rule found in the request. It can hold what a visitor typed. Passwords, cookies and tokens stay hidden.
        </Switch>
      )}
      <Switch id="audit" label="Audit log" checked={body.audit} onChange={(audit) => change({ audit })}>
        Who signed in and changed something here.
      </Switch>
      <Switch id="requests" label="Every request" checked={body.requests} onChange={(requests) => change({ requests })}>
        All visits to all sites, with address, path and answer, but without what follows a question mark. That is a lot
        of data, and personal. Changing this renews open connections.
      </Switch>
    </Card>
  );
}
