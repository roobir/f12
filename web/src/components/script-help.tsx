// What a script can use, beside the place where it is written.
const calls: readonly (readonly [code: string, meaning: string])[] = [
  [
    'h:headers():get("name")',
    "Reads a header. :method, :path and :authority are the request line, :status is the answer.",
  ],
  ['h:headers():replace("name", "value")', "Sets a header, and removes older ones with that name."],
  ['h:headers():add("name", "value")', "Adds one more."],
  ['h:headers():remove("name")', "Removes all with that name."],
  ['h:respond({[":status"] = "403"}, "text")', "Answers the visitor. The app does not see the request."],
  ['h:logWarn("text")', "Writes to the container log."],
  ["h:body()", "Waits for the whole body, so avoid it for large uploads."],
];

export const ScriptHelp = () => (
  <details>
    <summary className="cursor-pointer text-muted hover:text-text">What a script can do</summary>
    <dl className="mt-3 grid gap-3">
      {calls.map(([code, meaning]) => (
        <div key={code}>
          <dt>
            <code className="break-all">{code}</code>
          </dt>
          <dd className="text-muted">{meaning}</dd>
        </div>
      ))}
    </dl>
    <p className="mt-3 text-muted">
      Scripts are written in Lua. They run after the request limits, the attack filter and the sign-in, so they cannot
      let anybody in. They cannot open files, start programs or call other systems, and F12 stops one that runs for too
      long.
    </p>
  </details>
);
