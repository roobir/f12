// What F12 is, its versions for a bug report, and where to find out more.
import { useFilterRules, useStatus } from "@/api/queries";
import { CopyButton } from "@/components/copy-button";
import { Failure } from "@/components/form";
import { Card, Loading, Page } from "@/components/layout";
import { Logo } from "@/components/logo";
import { readEngine } from "@/lib/engine";

const home = "https://github.com/roobir/f12";
const links = [
  ["Source code", home, "All of F12, to read, build and change"],
  ["Documentation", `${home}/tree/main/docs`, "Guides for sites, the attack filter, sign-in and several hosts"],
  ["What is new", `${home}/blob/main/CHANGELOG.md`, "Every version, and what changed in it"],
  ["Report a problem", `${home}/issues`, "Something that does not work, or an idea"],
  ["Report a vulnerability", `${home}/security/policy`, "In private, before others know of it"],
  ["Licences of others", `${home}/blob/main/THIRD_PARTY_NOTICES.txt`, "The software that F12 is built with"],
] as const;

export function About() {
  const { data: status, error } = useStatus();
  const rules = useFilterRules(status?.attackFilter === true).data;
  if (!status) return error ? <Failure error={error} /> : <Loading />;
  const engine = readEngine(status.engine);
  const versions = [
    ["F12", status.version],
    ["Envoy", engine?.envoy ?? "unknown"],
    ["Coraza, the attack filter", engine?.filter ?? "unknown"],
    ["OWASP Core Rule Set", rules?.active.version ?? "not in use"],
  ] as const;
  // Nothing about this installation: no names, no addresses.
  const text = versions.map(([name, version]) => `${name}: ${version}`).join("\n");
  return (
    <Page title="About">
      <div className="grid gap-5 @3xl:grid-cols-2">
        <Card>
          <div className="flex items-center gap-4">
            <Logo />
            <div>
              <h2 className="text-lg font-semibold">F12</h2>
              <p className="text-muted">Reverse proxy and web application firewall</p>
            </div>
          </div>
          <p className="mt-5">
            F12 puts a web interface on a standard Envoy proxy, looks after your certificates, and blocks attacks with
            Coraza and the OWASP Core Rule Set. You run it yourself, and it reports to nobody.
          </p>
          <p className="mt-3 text-muted">Made by Nico Fouché. Free software under the MIT licence.</p>
        </Card>
        <Card title="Versions" action={<CopyButton text={text} label="Copy for a bug report" />}>
          <dl className="grid grid-cols-[1fr_auto] gap-x-6 gap-y-2.5">
            {versions.map(([name, version]) => (
              <div key={name} className="contents">
                <dt className="text-muted">{name}</dt>
                <dd className="text-right">
                  <code>{version}</code>
                </dd>
              </div>
            ))}
          </dl>
        </Card>
      </div>
      <Card title="More">
        <ul className="grid gap-x-8 gap-y-4 @3xl:grid-cols-2">
          {links.map(([name, address, about]) => (
            <li key={name}>
              <a href={address} target="_blank" rel="noreferrer" className="link font-medium">
                {name}
              </a>
              <span className="block text-[13px] text-muted">{about}</span>
            </li>
          ))}
        </ul>
      </Card>
    </Page>
  );
}
