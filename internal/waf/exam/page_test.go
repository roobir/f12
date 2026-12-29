package exam

// Writes docs/filter-test.md. A change of the filter that stops fewer attacks, or more ordinary requests,
// therefore fails the build until someone looks at the difference and accepts it with -update.

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

const page = "../../../docs/filter-test.md"

var titles = map[string]string{"sql": "SQL (databases)", "script": "Scripts in pages (XSS)", "command": "Commands of the system", "file": "Files and addresses", "code": "Code: PHP, Java, Node.js, templates",
	"sign-in": "Signing in", "search": "Searching", "text": "Writing text", "upload": "Uploads", "app": "Apps and APIs", "git": "Git"}

func TestPublicReport(t *testing.T) {
	r := run(t, model.SiteWAF{Mode: model.WAFBlock}, Options{})
	var b strings.Builder
	fmt.Fprintf(&b, `# How well does the attack filter work?

Two questions belong together: how many attacks does it stop, and how many ordinary requests does it stop by mistake? A filter that
blocks everything answers the first one perfectly.

This page is made by the build. It fails when a change of the filter makes a number different, so nothing gets worse unnoticed.
Core Rule Set %s, blocking score %d, %d requests. **Protection > Attacks > Test the filter** does the same for your own
sites, with their level and exceptions.

`, r.Rules, r.Threshold, len(r.Answers))
	table(&b, "Attacks that are stopped", r.Answers, true)
	table(&b, "Ordinary requests that are stopped by mistake", r.Answers, false)
	b.WriteString("Level 1 is the default. Higher levels stop more of both; each site can have its own.\n\n## What passes at level 1\n\n")
	for _, a := range r.Answers {
		if a.Attack() && !a.Stopped {
			fmt.Fprintf(&b, "- %s: %s%s\n", titles[a.Kind], a.About, from(a.Levels))
		}
	}
	b.WriteString("\n## What is stopped by mistake at level 1\n\n")
	for _, a := range r.Answers {
		if !a.Attack() && a.Stopped {
			fmt.Fprintf(&b, "- %s: %s (rules %s)\n", titles[a.Kind], a.About, strings.Trim(strings.ReplaceAll(fmt.Sprint(a.Rules), " ", ", "), "[]"))
		}
	}
	b.WriteString(limits)
	golden(t, page, b.String())
}

func table(b *strings.Builder, title string, answers []Answer, attack bool) {
	fmt.Fprintf(b, "| %s | Of | Level 1 | Level 2 | Level 3 | Level 4 |\n|---|---|---|---|---|---|\n", title)
	kinds := []string{}
	for _, a := range answers {
		if a.Attack() == attack && !slices.Contains(kinds, a.Kind) {
			kinds = append(kinds, a.Kind)
		}
	}
	for _, kind := range append(kinds, "") {
		all, at := 0, [levels]int{}
		for _, a := range answers {
			if a.Attack() != attack || kind != "" && a.Kind != kind {
				continue
			}
			all++
			for i, stopped := range a.Levels {
				if stopped {
					at[i]++
				}
			}
		}
		name, line := titles[kind], "| %s | %d | %d | %d | %d | %d |\n"
		if kind == "" {
			name, line = "All", "| **%s** | **%d** | **%d** | **%d** | **%d** | **%d** |\n"
		}
		fmt.Fprintf(b, line, name, all, at[0], at[1], at[2], at[3])
	}
	b.WriteString("\n")
}

func from(levels []bool) string {
	if i := slices.Index(levels, true); i > 0 {
		return fmt.Sprintf(" (stopped from level %d)", i+1)
	}
	return ""
}

const limits = `
Every filter of this kind confuses text about code with code. So a new site starts with **Learning**: F12 then reports what it
would have stopped, and you allow what your app needs before you switch to **Blocking**. For Git and
Nextcloud, choose the **App** of the site instead: it allows their normal requests.

## An independent test

The requests above were chosen by us, and many come from the tests of the rules themselves. So they give a better number than
somebody else would measure. [GoTestWAF](https://github.com/wallarm/gotestwaf) is a test tool of another maker. It says little alone, so
ModSecurity, the best-known open filter, was measured too (GoTestWAF 0.5.11, 816 requests; F12 0.1.6 on 29 December 2026, F12 0.1.1 and
ModSecurity on 26 December 2026, all with Core Rule Set 4.25.3):

| | F12 0.1.6, as installed | F12 0.1.6, base64 blocked | F12 0.1.1 | ModSecurity, level 1 | ModSecurity, level 2 |
|---|---|---|---|---|---|
| Attacks stopped | 421 of 440 (96%) | 421 (96%) | 330 (75%) | 312 (71%) | 357 (81%) |
| Attacks wrapped in base64 | 0 of 235, reported only | 221 (94%) | 0 | 0 | 0 |
| Ordinary texts stopped by mistake | 13 of 141 (9%) | 13 (9%) | 13 (9%) | 13 (9%) | 53 (38%) |
| Score of the tool | 88.09% | 96.45% | 63.45% | 62.77% | 67.97% |

- **We used this tool to find gaps.** The [rules of F12's own](attack-filter.md#rules-of-f12s-own) were written after reading what 0.1.1 let
  pass. Each looks for the form of an attack and was tested with other examples, but expect less against attacks that no tool has.
- **Base64** writes anything as plain letters. Such an attack only works if the app unpacks the text itself, which few do. F12 looks inside,
  and at first only reports what it finds. The second column has **Attacks written in base64** set to count like any other.
- **The numbers are steady.** F12 0.1.6 got the same ones in all 72 rounds of ten minutes as installed, and in all 10 rounds with base64
  blocked. Of 6,799 ordinary visits at the same time, none failed.
- The difference between F12 0.1.1 and ModSecurity is **not** a better filter: Apache answers 16 of these requests itself before the
  rules see them. Both used the same rules.

## What no such test shows

- It has known kinds of attacks. New ones, and mistakes in the logic of an app, such as showing somebody else's order, look like
  ordinary requests.
- The filter is one layer. It does not replace updates of the app.
- By default the filter reads the first 128 KB of a request, and lets the rest of a larger one pass. A filter profile can refuse larger ones.
`
