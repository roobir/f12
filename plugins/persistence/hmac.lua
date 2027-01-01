-- HMAC-SHA-256 for seal.lua, as Envoy's Lua has none. The test in test/e2e compares it with Go's.

local band, bor, bxor, bnot, tobit = bit.band, bit.bor, bit.bxor, bit.bnot, bit.tobit
local ror, rshift, lshift = bit.ror, bit.rshift, bit.lshift

local K, START = {}, {}
do -- the constants of SHA-256: the first bits of the roots of the first 64 primes
  local function fraction(x) return tobit(math.floor((x - math.floor(x)) * 2 ^ 32)) end
  local function cube(n) -- exact enough only after a step of Newton's method
    local x = n ^ (1 / 3)
    return x - (x * x * x - n) / (3 * x * x)
  end
  local n = 2
  while #K < 64 do
    local prime = true
    for d = 2, math.floor(math.sqrt(n)) do prime = prime and n % d ~= 0 end
    if prime then K[#K + 1] = fraction(cube(n)) end
    if prime and #START < 8 then START[#START + 1] = fraction(math.sqrt(n)) end
    n = n + 1
  end
end

local w = {}
local function compress(state, s, at)
  for i = 1, 16 do
    local a, b, c, d = s:byte(at + i * 4 - 4, at + i * 4 - 1)
    w[i] = bor(lshift(a, 24), lshift(b, 16), lshift(c, 8), d)
  end
  for i = 17, 64 do
    local x, y = w[i - 15], w[i - 2]
    w[i] = tobit(w[i - 16] + bxor(ror(x, 7), ror(x, 18), rshift(x, 3)) + w[i - 7] + bxor(ror(y, 17), ror(y, 19), rshift(y, 10)))
  end
  local a, b, c, d, e, f, g, h = unpack(state)
  for i = 1, 64 do
    local t = h + bxor(ror(e, 6), ror(e, 11), ror(e, 25)) + bxor(band(e, f), band(bnot(e), g)) + K[i] + w[i]
    local u = bxor(ror(a, 2), ror(a, 13), ror(a, 22)) + bxor(band(a, b), band(a, c), band(b, c))
    a, b, c, d, e, f, g, h = tobit(t + u), a, b, c, tobit(d + t), e, f, g
  end
  local out = { a, b, c, d, e, f, g, h }
  for i = 1, 8 do out[i] = tobit(out[i] + state[i]) end
  return out
end

local function word(x) return string.char(rshift(x, 24), band(rshift(x, 16), 255), band(rshift(x, 8), 255), band(x, 255)) end

-- Finishes a hash of which one block, the padded key, is done.
local function finish(state, s)
  local bits = (64 + #s) * 8
  s = s .. "\128" .. ("\0"):rep((55 - #s) % 64) .. word(0) .. word(bits)
  for at = 1, #s, 64 do state = compress(state, s, at) end
  for i = 1, 8 do state[i] = word(state[i]) end
  return table.concat(state)
end

local function from_hex(s) return (s:gsub("%x%x", function(x) return string.char(tonumber(x, 16)) end)) end
local function to_hex(s) return (s:gsub(".", function(c) return ("%02x"):format(c:byte()) end)) end

local prepared = {} -- by key: the state after the first block, which is the same every time
local function hmac(key, s)
  local p = prepared[key]
  if not p then
    local raw = from_hex(key) .. ("\0"):rep(32)
    local function pad(with) return (raw:gsub(".", function(c) return string.char(bxor(c:byte(), with)) end)) end
    p = { inner = compress(START, pad(0x36), 1), outer = compress(START, pad(0x5c), 1) }
    prepared[key] = p
  end
  return finish(p.outer, finish(p.inner, s))
end
