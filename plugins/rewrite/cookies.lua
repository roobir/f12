-- Takes the cookies of F12's own sign-in out of a request, so that no app ever holds the session of
-- a visitor. The names are plain text: everything that starts with "__Host-f12-" is F12's.

function envoy_on_request(handle)
  local headers = handle:headers()
  local value = headers:get("cookie")
  if not value or not value:find("__Host-f12-", 1, true) then return end
  local kept = {}
  for cookie in value:gmatch("[^;]+") do
    cookie = cookie:match("^%s*(.*)") -- spaces at the end stay: to look for them takes seconds in a long run of them
    if cookie:sub(1, 11) ~= "__Host-f12-" then kept[#kept + 1] = cookie end
  end
  headers:remove("cookie")
  if #kept > 0 then headers:add("cookie", table.concat(kept, "; ")) end
end
