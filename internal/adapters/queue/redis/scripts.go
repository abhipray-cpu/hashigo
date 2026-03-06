package queue

// Lua scripts for atomic Redis operations

// enqueueScript automatically checks queue size and enqueus if under capacity
// KEYS[1] = queue key
// ARGV[1] = serialized notification
// ARGV[2] = max queue size (0 = unlimited)
// Returns: number of elements in list push, or error if full
const enqueueScript = `
    local key = KEYS[1]
    local value = ARGV[1]
    local maxSize = tonumber(ARGV[2])
    
    -- Check if max size limit is set and enforce it
    if maxSize > 0 then
        local currentSize = redis.call('LLEN', key)
        if currentSize >= maxSize then
            return redis.error_reply('queue full')
        end
    end
    
    -- Push to the left (head) of the list
    return redis.call('LPUSH', key, value)
`

// dequeueScript atomically dequeues from the right (tail) of the list
// KEYS[1] = queue key
// Returns: the value, or nil if empty
const dequeueScript = `
    local key = KEYS[1]
    return redis.call('RPOP', key)
`

// peekScript returns the rightmost (tail) element without removing it
// KEYS[1] = queue key
// Returns: the value, or nil if empty
const peekScript = `
    local key = KEYS[1]
    return redis.call('LINDEX', key, -1)
`

// clearScript deletes the queue key
// KEYS[1] = queue key
// Returns: 1 if deleted, 0 if key didn't exist
const clearScript = `
    local key = KEYS[1]
    return redis.call('DEL', key)
`

// lenScript returns the length of the queue
// KEYS[1] = queue key
// Returns: length of the list
const lenScript = `
    local key = KEYS[1]
    return redis.call('LLEN', key)
`

// multiDequeueScript atomically dequeues multiple items (for batch processing)
// KEYS[1] = queue key
// ARGV[1] = batch size
// Returns: array of values
// Unused for now - keeping for future batch dequeue implementation
/*
const multiDequeueScript = `
    local key = KEYS[1]
    local batchSize = tonumber(ARGV[1])
    local results = {}

    for i = 1, batchSize do
        local value = redis.call('RPOP', key)
        if value == false then
            break
        end
        table.insert(results, value)
    end

    return results
`
*/

// healthCheckScript performs a health check by testing basic operations
// Returns: "PONG" if healthy
const healthCheckScript = `
    return redis.call('PING')
`
