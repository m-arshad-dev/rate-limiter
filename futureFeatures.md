
### 1. **Request count within a time window**

**What it is:**
Number of requests made by a client during the current window.

**Implementation:**

* Stored as an integer counter
* Incremented on every request
* Kept in memory, Redis, or a database
* Keyed by `(client_id, window_id)`

---

### 2. **Remaining quota**

**What it is:**
How many requests the client can still make before being blocked.

**Implementation:**

* `remaining = max_requests - request_count`
* Often calculated dynamically rather than stored
* Returned in response headers (e.g., `X-RateLimit-Remaining`)

---

### 3. **Reset timestamp / window expiration**

**What it is:**
When the current rate-limit window resets.

**Implementation:**

* Stored as a UNIX timestamp
* In fixed window: calculated as `window_start + window_size`
* In Redis: implemented via key TTL

---

### 4. **Last request timestamp**

**What it is:**
Time of the most recent request.

**Implementation:**

* Store timestamp on each request
* Used for sliding window and token refill logic
* Useful for cleanup and analytics

---

### 5. **Rate limit threshold (max requests)**

**What it is:**
Maximum allowed requests per window.

**Implementation:**

* Static config or dynamic per user/plan
* Stored in config files, database, or feature flags
* Applied during request evaluation

---

### 6. **Window size / duration**

**What it is:**
Length of time the limit applies to (e.g., 60 seconds).

**Implementation:**

* Fixed value per limiter
* Used to compute expiration or refill rates
* Drives TTL and reset logic

---

### 7. **Burst allowance (if supported)**

**What it is:**
Allows temporary traffic spikes beyond steady rate.

**Implementation:**

* Token Bucket algorithm
* Bucket capacity > refill rate
* Tokens consumed per request, refilled over time

---

### 8. **Penalty or backoff state**

**What it is:**
Extra restrictions after repeated violations.

**Implementation:**

* Track violation count
* Apply exponential backoff (cooldown increases)
* Store penalty expiration timestamp

---

### 9. **Client identifier (API key / user / IP)**

**What it is:**
Entity being rate-limited.

**Implementation:**

* Derived from request (headers, auth, IP)
* Used as part of the storage key
* Example key: `ratelimit:{client_id}`

---

### 10. **Scope or endpoint-specific limits**

**What it is:**
Different limits for different APIs or actions.

**Implementation:**

* Include route or scope in key
* Example: `ratelimit:{client}:{endpoint}`
* Configurable per endpoint

---

### 11. **Distributed lock / synchronization token**

**What it is:**
Prevents race conditions in distributed systems.

**Implementation:**

* Redis atomic operations (`INCR`, `SETNX`)
* Lua scripts for multi-step logic
* Avoids double-counting requests

---

### 12. **Sliding window or bucket fill level**

**What it is:**
Current usage level in advanced algorithms.

**Implementation:**

* Sliding window: timestamps stored in sorted sets
* Token bucket: store current token count + last refill time
* Leaky bucket: queue length or drain rate

---

### 13. **Throttle status (allowed / blocked)**

**What it is:**
Final decision for the current request.

**Implementation:**

* Boolean flag from evaluation logic
* If blocked: return `429 Too Many Requests`
* Often paired with retry-after metadata

