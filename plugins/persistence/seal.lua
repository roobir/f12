-- Encrypts the cookie with which Envoy keeps a visitor on one server, as it holds the address of that
-- server. Runs around Envoy's persistence filter: it opens the cookie before, and seals it after.
--
-- Envoy's Lua has no encryption, so this follows the idea of SIV (RFC 5297) with HMAC-SHA-256: the tag
-- is the HMAC of the text, and the text is XORed with HMACs of the tag. It needs no random numbers. What
-- does not open is removed, and then the visitor gets a server like a new one. Go puts hmac.lua in front
-- of this, where hmac, word, from_hex and to_hex come from.

local TAG, SMALLEST, LARGEST = 16, 80, 160 -- bytes; the padding hides how long the address is
local TRIES = 4 -- cookies of this name that are looked at; opening thousands would hold up everybody

local function mask(key, tag, s)
  local out = {}
  for at = 1, #s, 32 do
    local stream = hmac(key, tag .. word(at))
    for i = at, math.min(at + 31, #s) do out[i] = string.char(bxor(s:byte(i), stream:byte(i - at + 1))) end
  end
  return table.concat(out)
end

local function seal(text, hide, prove)
  local size = math.max(SMALLEST, math.ceil(#text / 16) * 16)
  text = text .. (" "):rep(size - #text)
  local tag = hmac(prove, text):sub(1, TAG)
  return to_hex(tag .. mask(hide, tag, text))
end

local function open(value, hide, prove)
  local size = #value / 2 - TAG
  if size < SMALLEST or size > LARGEST or size % 16 ~= 0 or value:find("[^0-9a-f]") then return nil end
  local raw = from_hex(value)
  local tag = raw:sub(1, TAG)
  local text = mask(hide, tag, raw:sub(TAG + 1))
  local want, wrong = hmac(prove, text), 0
  for i = 1, TAG do wrong = bor(wrong, bxor(want:byte(i), tag:byte(i))) end -- takes as long for every value
  return wrong == 0 and text:match("^(.-) *$") or nil
end

-- Splits "name=value" like Envoy does. Patterns with a choice of where to split take seconds on a long run of spaces.
local function parts(cookie)
  cookie = cookie:match("^%s*(.*)")
  local at = cookie:find("=", 1, true)
  if not at then return nil, cookie end
  return cookie:sub(1, at - 1), cookie:sub(at + 1):match("^%s*(.*)")
end

local function unquoted(value) return value:match('^"([^"]*)"') or value:match("^%S*") end

-- Calls change with each header of this name, and writes back what it returns.
local function each(headers, name, change)
  local values = {}
  for i = 0, headers:getNumValues(name) - 1 do values[#values + 1] = change(headers:getAtIndex(name, i)) end
  headers:remove(name)
  for _, value in ipairs(values) do headers:add(name, value) end
end

local function settings(handle)
  local own = handle:filterContext()
  return handle:headers(), own:get("name"), own:get("hide"), own:get("prove")
end

function envoy_on_request(handle)
  local headers, name, hide, prove = settings(handle)
  if not name or not (headers:get("cookie") or ""):find(name, 1, true) then return end
  local tries = 0
  each(headers, "cookie", function(header)
    local kept = {}
    for cookie in header:gmatch("[^;]+") do
      local key, value = parts(cookie)
      if key ~= name then
        kept[#kept + 1] = cookie:match("^%s*(.*)")
      elseif tries < TRIES then
        tries = tries + 1
        value = open(unquoted(value), hide, prove)
        if value then kept[#kept + 1] = name .. '="' .. value .. '"' end
      end
    end
    return #kept > 0 and table.concat(kept, "; ") or nil
  end)
end

function envoy_on_response(handle)
  local headers, name, hide, prove = settings(handle)
  if not name or not headers:get("set-cookie") then return end
  each(headers, "set-cookie", function(header)
    local cookie, rest = header:match("^([^;]*)(.*)$")
    local key, value = parts(cookie)
    if key ~= name then return header end
    return name .. "=" .. seal(unquoted(value), hide, prove) .. rest
  end)
end
