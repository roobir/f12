
-- Runs a script on an example instead of real traffic. The only way out of a check is an error message,
-- so that carries the result.

local result = {}
local function note(kind, name, value)
  for _, part in ipairs({ kind, tostring(name), tostring(value or "") }) do
    result[#result + 1] = part:gsub(".", function(c) return ("%02x"):format(c:byte()) end) .. "."
  end
end

local function headers(list)
  local own, reading = {}, false
  local function change()
    if reading then
      error("headers cannot change while a loop goes through them", 3)
    end
  end
  local function each(_, name, visit)
    name = tostring(name):lower()
    for i = #list, 1, -1 do
      if list[i][1] == name then
        visit(i)
      end
    end
  end
  function own:getAtIndex(name, index)
    local found = {}
    each(self, name, function(i) table.insert(found, 1, list[i][2]) end)
    return found[index + 1]
  end
  function own:get(name) return self:getAtIndex(name, 0) end
  function own:getNumValues(name)
    local n = 0
    each(self, name, function() n = n + 1 end)
    return n
  end
  function own:add(name, value)
    change()
    list[#list + 1] = { tostring(name):lower(), tostring(value) }
  end
  function own:remove(name)
    change()
    each(self, name, function(i) table.remove(list, i) end)
  end
  function own:replace(name, value)
    self:remove(name)
    self:add(name, value)
  end
  own.setHttp1ReasonPhrase = function() end
  return setmetatable(own, { __pairs = function()
    local i = 0
    reading = true -- as in Envoy
    return function()
      i = i + 1
      reading = list[i] ~= nil
      if list[i] then
        return list[i][1], list[i][2]
      end
    end
  end })
end

local answered = {} -- ends a script that answers by itself

local function example(step, list)
  local handle, own = {}, headers(list)
  for name in pairs(allowed) do
    handle[name] = name:sub(1, 3) == "log" and function(_, text) note("log", name:sub(4):lower(), text) end
      or function() error("h:" .. name .. "() needs a real request, so it cannot be tried here", 2) end
  end
  function handle:headers() return own end
  function handle:respond(own_headers, body)
    if step == "response" then
      error("respond only works in envoy_on_request", 2)
    end
    for name, value in pairs(own_headers) do
      note("answer", name, value)
    end
    note("body", "", body)
    error(answered, 0)
  end
  return handle
end

local function try(step, list)
  local script = scripts[1]
  local fine, problem = true, nil
  if script[step] then
    hook(stop, "", limit)
    fine, problem = pcall(script[step], example(step, list))
    hook()
  end
  if not fine and problem ~= answered then
    note("failed", step, problem)
  end
  for _, header in ipairs(list) do
    note(step, header[1], header[2])
  end
  return problem ~= answered
end

local function finish(request, response)
  if try("request", request) then
    try("response", response)
  end
  error("f12-result " .. table.concat(result), 0)
end
