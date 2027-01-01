// Ready-made scripts to start from.
export const templates: readonly { name: string; about: string; source: string }[] = [
  {
    name: "Security headers",
    about: "Tells browsers to be stricter with your site.",
    source: `-- Tells browsers to be stricter with this site.
function envoy_on_response(h)
  local headers = h:headers()
  headers:replace("x-content-type-options", "nosniff")
  headers:replace("x-frame-options", "SAMEORIGIN")
  headers:replace("referrer-policy", "strict-origin-when-cross-origin")
end
`,
  },
  {
    name: "Hide what the app runs on",
    about: "Removes headers that name the software and its version.",
    source: `-- Attackers look for known versions, so do not name them.
function envoy_on_response(h)
  local headers = h:headers()
  headers:remove("server")
  headers:remove("x-powered-by")
  headers:remove("x-aspnet-version")
end
`,
  },
  {
    name: "Safer cookies",
    about: "Adds Secure, HttpOnly and SameSite to cookies that lack them.",
    source: `-- Adds what is missing to every cookie that the app sets.
local wanted = { "Secure", "HttpOnly", "SameSite=Lax" }

function envoy_on_response(h)
  local headers = h:headers()
  local cookies = {}
  for i = 0, headers:getNumValues("set-cookie") - 1 do
    local cookie = headers:getAtIndex("set-cookie", i)
    for _, part in ipairs(wanted) do
      local name = part:match("^%a+"):lower()
      if not cookie:lower():find(";%s*" .. name) then
        cookie = cookie .. "; " .. part
      end
    end
    cookies[#cookies + 1] = cookie
  end
  headers:remove("set-cookie")
  for _, cookie in ipairs(cookies) do
    headers:add("set-cookie", cookie)
  end
end
`,
  },
  {
    name: "Move old addresses",
    about: "Sends visitors of an old path to its new place.",
    source: `-- /blog/2024/title becomes /articles/title.
function envoy_on_request(h)
  local path = h:headers():get(":path")
  local title = path:match("^/blog/%d+/(.+)$")
  if title then
    h:respond({ [":status"] = "301", ["location"] = "/articles/" .. title }, "")
  end
end
`,
  },
  {
    name: "Read only",
    about: "Refuses every request that could change something.",
    source: `-- Visitors can look, but not change anything.
local allowed = { GET = true, HEAD = true, OPTIONS = true }

function envoy_on_request(h)
  if not allowed[h:headers():get(":method")] then
    h:respond({ [":status"] = "405", ["allow"] = "GET, HEAD, OPTIONS" }, "This site is read only.")
  end
end
`,
  },
  {
    name: "Office hours",
    about: "Closes a path outside working hours.",
    source: `-- Closes /admin at night and on weekends. The clock of F12 is in UTC.
function envoy_on_request(h)
  local path = h:headers():get(":path")
  local now = os.date("!*t")
  local weekend = now.wday == 1 or now.wday == 7
  if path:sub(1, 6) == "/admin" and (weekend or now.hour < 5 or now.hour >= 15) then
    h:respond({ [":status"] = "403" }, "Closed until the next working day.")
  end
end
`,
  },
  {
    name: "Hide from search engines",
    about: "Answers robots.txt itself and marks every page.",
    source: `-- Asks search engines to stay away.
function envoy_on_request(h)
  if h:headers():get(":path") == "/robots.txt" then
    h:respond({ [":status"] = "200", ["content-type"] = "text/plain" }, "User-agent: *\\nDisallow: /\\n")
  end
end

function envoy_on_response(h)
  h:headers():replace("x-robots-tag", "noindex, nofollow")
end
`,
  },
  {
    name: "Tell the app who visits",
    about: "Passes the visitor's address in a header that some apps expect.",
    source: `-- Some apps only look at X-Real-IP. F12 puts the visitor's address in X-Forwarded-For.
function envoy_on_request(h)
  local headers = h:headers()
  local list = headers:get("x-forwarded-for") or ""
  local visitor = list:match("^.*,%s*(.*)") or list -- what comes after the last comma
  headers:remove("x-real-ip")
  if visitor ~= "" then
    headers:add("x-real-ip", visitor)
  end
end
`,
  },
];
