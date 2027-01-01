# Sign-in

For the people who manage F12, and for the visitors of your sites.

## Sign-in for administrators

**Users > Sign in with a provider** lets people use the account they already have. Create a client at the provider with the
redirect address that F12 shows, `https://<F12>:8181/api/v1/session/callback`, and say which group gets which role.

- Operators can edit providers, so the form shows what decides who gets in: the address of the provider, the client ID, the field with the
  groups, and whether it has a CA of its own. Check them before you turn it on. Later edits do not count until you save this form again.
- The groups count at every sign-in; with several, the highest role wins, and without any nobody gets in. A session ends after
  four hours.
- One administrator with a password always remains, for the day the provider is away. Exports and other actions that ask for
  the password need such an account.

## Sign-in for visitors

A site can ask visitors to sign in before they reach the app, with any provider that speaks OpenID Connect, such as
Radish, Keycloak or Entra ID. This also protects apps that have no sign-in of their own.

1. **Sign-in providers > Add**: enter the address of the provider and choose **Look up**.
2. Create a client for F12 at the provider: a web application with a client secret. Enter its ID and secret in F12.
3. Choose the provider under **Sign-in** of a site, and the groups that may enter. Allow the redirect URI that F12 shows
   there at the provider. It is `https://` and the name of the site, followed by `/.f12/callback`.
4. Publish. Visitors sign out at `/.f12/sign-out` of the site.

The app gets the headers `X-Auth-Request-User` (the permanent ID), `X-Auth-Request-Preferred-Username`,
`X-Auth-Request-Email` and `X-Auth-Request-Groups` (a JSON list). F12 removes them, and the usual names that other
proxies use for them, from what visitors send. The app must only be reachable through F12, or anyone could send them.

Good to know:

- **Programs that cannot sign in**, such as webhooks and phone apps, need a rule with **Open without sign-in**. The app has
  to check these requests itself.
- **A session** lasts as long as the access token of the provider, often an hour. Then the provider decides again, with the
  groups of that moment, usually without asking anything. Blocking somebody at the provider takes effect by then.
- **If the provider is away**, nobody new gets in, and existing sessions work for about ten minutes. It also takes up to ten
  minutes until F12 knows a new signing key.
- The groups must be in the **ID token**. If they are not, set up a groups claim at the provider.
- Sites with sign-in are never served over plain HTTP. Scripts without a session get the answer 401, not the sign-in page.
- F12 never shows a client secret again, and only sends it to the token address it was entered for.

In **Radish**, choose the type "Other OIDC application". Radish also decides itself who may use an application, so add a
policy for F12 with a result that allows it.
