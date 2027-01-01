-- F12 host rewrite. Envoy's header_to_metadata filter has already computed the backend host with
-- its RE2 engine (metadata f12.rewrite/upstream); this script applies it and undoes it on the
-- response. Per-site switches arrive through filterContext(). All matching is plain text.

local NS = "f12.rewrite"

-- "app.example.com", "app.cloud.example.com" -> "example.com", "cloud.example.com": what is left
-- after the leading labels both names share.
local function suffixes(client, upstream)
  while true do
    local a, b = client:match("^([^.]+)%."), upstream:match("^([^.]+)%.")
    if not a or a ~= b then return client, upstream end
    client, upstream = client:sub(#a + 2), upstream:sub(#b + 2)
  end
end

-- Maps a backend host to the client's view of it, or returns nil when it is not ours to change.
local function to_client(host, m)
  host = host:lower()
  if host == m.upstream then return m.client end
  if not m.wildcard then return nil end
  local client, upstream = suffixes(m.client, m.upstream)
  if host == upstream then return client end
  if #host > #upstream and host:sub(-#upstream - 1) == "." .. upstream then
    return host:sub(1, #host - #upstream) .. client
  end
  return nil
end

local function split_url(url)
  local scheme, authority, rest = url:match("^([%a][%w+.-]*://)([^/?#]*)(.*)$")
  if not scheme then scheme, authority, rest = url:match("^(//)([^/?#]*)(.*)$") end
  if not scheme or authority:find("@", 1, true) then return nil end
  -- One pattern for both would try every way to split a long run of digits, and take seconds for it.
  local host, port = authority:match("^([^:]+)(.*)$")
  if not host or (port ~= "" and not port:find("^:%d*$")) then return nil end
  return scheme, host, port, rest
end

function envoy_on_request(handle)
  local headers = handle:headers()
  local meta = handle:streamInfo():dynamicMetadata():get(NS)
  local client = headers:get(":authority")
  if not meta or not client then return end
  local upstream = meta["upstream"]
  if not upstream or upstream == client then return end
  client = client:lower()
  handle:streamInfo():dynamicMetadata():set(NS, "client", client)
  headers:replace(":authority", upstream)
  if handle:filterContext():get("origin") then
    for _, name in ipairs({ "origin", "referer" }) do
      local value = headers:get(name)
      if value then
        local scheme, host, port, rest = split_url(value)
        if host and host:lower() == client then
          headers:replace(name, scheme .. upstream .. (port or "") .. rest)
        end
      end
    end
  end
end

local function map_location(headers, name, m)
  local value = headers:get(name)
  if not value then return end
  local scheme, host, port, rest = split_url(value)
  if not host then return end
  local mapped = to_client(host, m)
  if not mapped then return end
  -- The backend may sit on plain HTTP or another port; the client reached us on its own terms.
  if scheme ~= "//" then scheme = m.scheme .. "://" end
  headers:replace(name, scheme .. mapped .. m.port .. rest)
end

local function map_cookie(value, m)
  return (value:gsub("(;%s*[Dd][Oo][Mm][Aa][Ii][Nn]%s*=%s*)(%.?)([^;%s]+)", function(attr, dot, domain)
    local mapped = to_client(domain, { client = m.client, upstream = m.upstream, wildcard = true })
    return attr .. dot .. (mapped or domain)
  end))
end

local function map_cookies(headers, m)
  local count, values = headers:getNumValues("set-cookie"), {}
  if count == 0 then return end
  for i = 0, count - 1 do values[#values + 1] = map_cookie(headers:getAtIndex("set-cookie", i), m) end
  headers:remove("set-cookie")
  for _, value in ipairs(values) do headers:add("set-cookie", value) end
end

function envoy_on_response(handle)
  local meta = handle:streamInfo():dynamicMetadata():get(NS)
  if not meta or not meta["client"] then return end
  local context, headers = handle:filterContext(), handle:headers()
  local m = {
    client = meta["client"], upstream = meta["upstream"]:lower(), wildcard = context:get("wildcard"),
    scheme = context:get("scheme"), port = context:get("port"),
  }
  if context:get("location") then
    map_location(headers, "location", m)
    map_location(headers, "content-location", m)
  end
  if context:get("cookies") then map_cookies(headers, m) end
end
