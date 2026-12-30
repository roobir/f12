// Decides between first-run setup, sign-in and the interface itself, and lists all pages.
import { Link, Route, Switch } from "wouter";
import { LiveProvider } from "./api/live";
import { useMe, useSetup } from "./api/queries";
import { Failure } from "./components/form";
import { Loading, Page } from "./components/layout";
import { Shell } from "./components/shell";
import { About } from "./pages/about";
import { Appearance } from "./pages/appearance";
import { AppEditor, Apps } from "./pages/apps";
import { Attacks } from "./pages/attacks";
import { Audit } from "./pages/audit";
import { Certificates } from "./pages/certificates";
import { ChoosePassword } from "./pages/choose-password";
import { Container } from "./pages/container";
import { CrowdSecPage } from "./pages/crowdsec";
import { Dashboard } from "./pages/dashboard";
import { EndpointEditor } from "./pages/endpoint-editor";
import { Endpoints } from "./pages/endpoints";
import { Events } from "./pages/events";
import { History } from "./pages/history";
import { Hosts } from "./pages/hosts";
import { IdentityEditor, IdentityProviders } from "./pages/identity";
import { Learning } from "./pages/learning";
import { MonitorEditor, Monitors } from "./pages/monitors";
import { Patches } from "./pages/patches";
import { PoolEditor } from "./pages/pool-editor";
import { Pools } from "./pages/pools";
import { Protection } from "./pages/protection";
import { RewriteEditor, Rewrites } from "./pages/rewrites";
import { ScriptEditor, Scripts } from "./pages/scripts";
import { Setup } from "./pages/setup";
import { SignIn } from "./pages/sign-in";
import { SitePage } from "./pages/site";
import { Sites } from "./pages/sites";
import { Suggestions } from "./pages/suggestions";
import { SyslogPage } from "./pages/syslog";
import { System } from "./pages/system";
import { TLSEditor, TLSProfiles } from "./pages/tls";
import { Users } from "./pages/users";
import { WAFEditor, WAFProfiles } from "./pages/waf";
import { Welcome } from "./pages/welcome";

export function App() {
  const me = useMe();
  const signedOut = me.data === null;
  const setup = useSetup(signedOut);
  if (me.data?.temporaryUntil) return <ChoosePassword />;
  if (me.data) return <Interface />;
  if (signedOut && setup.data) return setup.data.needed ? <Setup /> : <SignIn />;
  const error = signedOut ? setup.error : me.error;
  return <main className="p-6">{error ? <Failure error={error} /> : <Loading />}</main>;
}

const Interface = () => (
  <LiveProvider>
    <Shell>
      <Switch>
        <Route path="/" component={Dashboard} />
        <Route path="/sites" component={Sites} />
        <Route path="/welcome" component={Welcome} />
        <Route path="/sites/:id">{({ id }) => <SitePage key={id} id={id} />}</Route>
        <Route path="/pools" component={Pools} />
        <Route path="/pools/:id">{({ id }) => <PoolEditor key={id} id={id} />}</Route>
        <Route path="/monitors" component={Monitors} />
        <Route path="/monitors/:id">{({ id }) => <MonitorEditor key={id} id={id} />}</Route>
        <Route path="/rewrites" component={Rewrites} />
        <Route path="/rewrites/:id">{({ id }) => <RewriteEditor key={id} id={id} />}</Route>
        <Route path="/scripts" component={Scripts} />
        <Route path="/scripts/:id">{({ id }) => <ScriptEditor key={id} id={id} />}</Route>
        <Route path="/tls" component={TLSProfiles} />
        <Route path="/tls/:id">{({ id }) => <TLSEditor key={id} id={id} />}</Route>
        <Route path="/protection" component={Protection} />
        <Route path="/attacks" component={Attacks} />
        <Route path="/attacks/:id">{({ id }) => <Learning key={id} id={id} />}</Route>
        <Route path="/waf" component={WAFProfiles} />
        <Route path="/waf/:id">{({ id }) => <WAFEditor key={id} id={id} />}</Route>
        <Route path="/apps" component={Apps} />
        <Route path="/apps/:id">{({ id }) => <AppEditor key={id} id={id} />}</Route>
        <Route path="/endpoints" component={Endpoints} />
        <Route path="/endpoints/learned/:id">{({ id }) => <Suggestions key={id} id={id} />}</Route>
        <Route path="/endpoints/:id">{({ id }) => <EndpointEditor key={id} id={id} />}</Route>
        <Route path="/patches" component={Patches} />
        <Route path="/crowdsec" component={CrowdSecPage} />
        <Route path="/identity" component={IdentityProviders} />
        <Route path="/identity/:id">{({ id }) => <IdentityEditor key={id} id={id} />}</Route>
        <Route path="/certificates" component={Certificates} />
        <Route path="/events" component={Events} />
        <Route path="/history" component={History} />
        <Route path="/audit" component={Audit} />
        <Route path="/hosts" component={Hosts} />
        <Route path="/container" component={Container} />
        <Route path="/users" component={Users} />
        <Route path="/system" component={System} />
        <Route path="/syslog" component={SyslogPage} />
        <Route path="/appearance" component={Appearance} />
        <Route path="/about" component={About} />
        <Route>
          <Page title="Page not found">
            <p>
              There is nothing at this address.{" "}
              <Link href="/" className="link">
                Go to the dashboard
              </Link>
            </p>
          </Page>
        </Route>
      </Switch>
    </Shell>
  </LiveProvider>
);
