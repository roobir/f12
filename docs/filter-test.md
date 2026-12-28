# How well does the attack filter work?

Two questions belong together: how many attacks does it stop, and how many ordinary requests does it stop by mistake? A filter that
blocks everything answers the first one perfectly.

This page is made by the build. It fails when a change of the filter makes a number different, so nothing gets worse unnoticed.
Core Rule Set 4.25.3, blocking score 5, 206 requests. **Protection > Attacks > Test the filter** does the same for your own
sites, with their level and exceptions.

| Attacks that are stopped | Of | Level 1 | Level 2 | Level 3 | Level 4 |
|---|---|---|---|---|---|
| SQL (databases) | 34 | 33 | 33 | 33 | 33 |
| Scripts in pages (XSS) | 39 | 38 | 39 | 39 | 39 |
| Commands of the system | 31 | 28 | 31 | 31 | 31 |
| Files and addresses | 21 | 20 | 21 | 21 | 21 |
| Code: PHP, Java, Node.js, templates | 38 | 35 | 37 | 37 | 37 |
| **All** | **163** | **154** | **161** | **161** | **161** |

| Ordinary requests that are stopped by mistake | Of | Level 1 | Level 2 | Level 3 | Level 4 |
|---|---|---|---|---|---|
| Signing in | 6 | 0 | 1 | 2 | 4 |
| Searching | 10 | 0 | 3 | 5 | 10 |
| Writing text | 9 | 4 | 9 | 9 | 9 |
| Uploads | 5 | 1 | 1 | 1 | 4 |
| Apps and APIs | 8 | 1 | 3 | 3 | 6 |
| Git | 5 | 3 | 3 | 3 | 3 |
| **All** | **43** | **9** | **20** | **23** | **36** |

Level 1 is the default. Higher levels stop more of both; each site can have its own.

## What passes at level 1

- SQL (databases): A condition that is always true, wrapped in base64
- Scripts in pages (XSS): A script tag, wrapped in base64 (stopped from level 2)
- Commands of the system: Backticks, in the address (stopped from level 2)
- Commands of the system: Quotes inside the name of a program, in the address (stopped from level 2)
- Commands of the system: Reading the list of users, wrapped in base64 (stopped from level 2)
- Files and addresses: Going up to the list of users, wrapped in base64 (stopped from level 2)
- Code: PHP, Java, Node.js, templates: A template that calculates, in the address (stopped from level 2)
- Code: PHP, Java, Node.js, templates: Java, as an object, in the address
- Code: PHP, Java, Node.js, templates: PHP, wrapped in base64 (stopped from level 2)

## What is stopped by mistake at level 1

- Writing text: A comment with code, in a form (rules 932230, 932130, 932250, 942100, 942190)
- Writing text: A page in Markdown, in a form (rules 930120)
- Writing text: A comment with code, in JSON (rules 932230, 932130, 932250, 942100, 942190)
- Writing text: A page in Markdown, in JSON (rules 930120)
- Uploads: A picture inside JSON (rules 932235, 932260, 934170, 941130, 941170)
- Apps and APIs: GraphQL (rules 942290)
- Git: Asking for the branches (rules 930130)
- Git: Getting changes (rules 920420, 930130)
- Git: Sending changes (rules 920420, 930130)

Every filter of this kind confuses text about code with code. So a new site starts with **Learning**: F12 then reports what it
would have stopped, and you allow what your app needs before you switch to **Blocking**. For Git and
Nextcloud, choose the **App** of the site instead: it allows their normal requests.

## An independent test

The requests above were chosen by us, and many come from the tests of the rules themselves. So they give a better number than
somebody else would measure. [GoTestWAF](https://github.com/wallarm/gotestwaf) is a test tool of another maker. It says little alone, so
ModSecurity, the best-known open filter, was measured beside F12 with the same rules (GoTestWAF 0.5.11, 26 December 2026, F12 0.1.1
with Coraza 3.9.0, 812 requests):

| | F12, level 1 | ModSecurity, level 1 | ModSecurity, level 2 |
|---|---|---|---|
| Attacks stopped | 330 of 440 (75%) | 312 (71%) | 357 (81%) |
| Attacks wrapped in base64 | 0 of 235 | 0 | 0 |
| Ordinary texts stopped by mistake | 13 of 141 (9%) | 13 (9%) | 53 (38%) |
| Score of the tool | 63.45% | 62.77% | 67.97% |

- **Base64** writes anything as plain letters. The tool counts every attack wrapped in it as a miss. Such an attack only works
  if the app unpacks the text itself, which few do. This row lowers the score of all three in the same way.
- The difference between F12 and ModSecurity is **not** a better filter: Apache answers 16 of these requests itself before the
  rules see them. Both use the same rules.

## What no such test shows

- It has known kinds of attacks. New ones, and mistakes in the logic of an app, such as showing somebody else's order, look like
  ordinary requests.
- The filter is one layer. It does not replace updates of the app.
- By default the filter reads the first 128 KB of a request, and lets the rest of a larger one pass. A filter profile can refuse larger ones.
