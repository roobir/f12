-- Runs the scripts of a site. Envoy gives Lua the whole standard library, with which a script could read
-- the keys on the disk or start programs, and an endless loop would stop a worker and all its visitors. So
-- each script gets its own small world and a limit. Its source comes in as text, which cannot end the
-- function around it.

jit.off() -- compiled loops would not see the limit
local limit = 1000000 -- instructions between two waits; a normal script needs a few thousand
local longest = 1048576 -- of a repeated text
local hook, load, enclose = debug.sethook, loadstring, setfenv
local repeated = string.rep

local function stop()
  error("stopped, because it ran for too long", 0)
end

string.dump = nil
string.rep = function(text, times, between)
  if (#tostring(text) + #tostring(between or "")) * (tonumber(times) or 0) > longest then
    error("the repeated text would be too long", 2)
  end
  return repeated(text, times, between)
end

local function copy(from)
  local to = {}
  for name, value in pairs(from) do
    to[name] = value
  end
  return to
end

-- What is missing here is missing on purpose. With pcall a script could outlive its limit, and with
-- getmetatable it could change the functions of others.
local function world()
  return {
    assert = assert, error = error, ipairs = ipairs, next = next, pairs = pairs, select = select,
    setmetatable = setmetatable, tonumber = tonumber, tostring = tostring, type = type, unpack = unpack,
    math = copy(math), string = copy(string), table = copy(table), bit = copy(bit),
    os = { clock = os.clock, date = os.date, time = os.time },
  }
end

-- What a script can do with a request. Envoy offers more: calls to other systems, and choosing the site
-- again, which would go past the access rules of the site that was chosen first.
local allowed = {
  headers = true, body = true, bodyChunks = true, trailers = true, metadata = true, streamInfo = true,
  connection = true, respond = true, timestamp = true, timestampString = true, base64Escape = true,
  logTrace = true, logDebug = true, logInfo = true, logWarn = true, logErr = true, logCritical = true,
}
local class, narrowed = getmetatable, false

local function narrow(handle)
  local methods = class(handle)
  for name in pairs(copy(methods)) do
    if type(name) == "string" and name:sub(1, 2) ~= "__" and not allowed[name] then
      methods[name] = nil
    end
  end
  narrowed = true
end

local scripts = {}

local function add(name, refuse, source)
  -- Compiled code could leave this world. It begins with an escape character, perhaps after a first line.
  if source:find("\27", 1, true) then
    error("the script has characters that are not text", 0)
  end
  local chunk, problem = load(source, "=" .. name, "t")
  if not chunk then
    error(problem, 0)
  end
  local own = world()
  enclose(chunk, own)
  hook(stop, "", limit)
  chunk()
  scripts[#scripts + 1] = { refuse = refuse, request = own.envoy_on_request, response = own.envoy_on_response }
end

local function run(step, handle)
  local failed
  if not narrowed then
    narrow(handle)
  end
  for _, script in ipairs(scripts) do
    if script[step] then
      hook(stop, "", limit)
      local fine, problem = pcall(script[step], handle)
      if not fine and script.refuse and step == "request" then
        handle:logErr("script failed, request refused: " .. tostring(problem))
        handle:respond({ [":status"] = "500" }, "")
      elseif not fine then
        failed = failed or tostring(problem)
      end
    end
  end
  if failed then
    error(failed, 0) -- Envoy counts and logs it, and lets the request go on
  end
end

function envoy_on_request(handle)
  run("request", handle)
end

function envoy_on_response(handle)
  run("response", handle)
end
