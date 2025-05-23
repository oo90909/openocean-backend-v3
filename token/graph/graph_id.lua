local tokenId = redis.call("HGET", KEYS[1], ARGV[1])
if not tokenId or tokenId == 0 then
    tokenId = redis.call("INCR", KEYS[2])
    redis.call("HSET", KEYS[1], ARGV[1], tokenId)
end
return tokenId
