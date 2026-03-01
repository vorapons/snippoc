# 🧪 Curl Test Commands for SnipTest API

## Prerequisites
Make sure the server is running:
```bash
./sniptest
```

## ⚠️ Validation Rules
- **Text**: Required, must not be empty
- **Text Length**: Maximum 4000 characters
- **TTL**: Optional, 0 = no expiration

---

## 1️⃣ Health Check

```bash
curl http://localhost:3456/healthz
```

**Expected Response:**
```
ok
```

---

## 2️⃣ Create a Simple Snippet (No Expiration)

```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "Hello, World! This is my first snippet.", "ttlSeconds": 0}'
```

**Expected Response:**
```json
{
  "code": "aZ3kP9",
  "shortUrl": "http://localhost:3456/s/aZ3kP9"
}
```

---

## 3️⃣ Create a Snippet with Expiration (60 seconds)

```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "This snippet will expire in 60 seconds!", "ttlSeconds": 60}'
```

**Expected Response:**
```json
{
  "code": "xY9Zw2",
  "shortUrl": "http://localhost:3456/s/xY9Zw2"
}
```

---

## 4️⃣ Create a Code Snippet

```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{
    "text": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, Go!\")\n}",
    "ttlSeconds": 0
  }'
```

---

## 5️⃣ Create a Long Text Snippet

```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{
    "text": "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.",
    "ttlSeconds": 3600
  }'
```

---

## 6️⃣ Retrieve a Snippet (HTML View)

Replace `{CODE}` with the actual code from the create response:

```bash
curl http://localhost:3456/s/{CODE}
```

**Example:**
```bash
curl http://localhost:3456/s/aZ3kP9
```

**Expected Response:** HTML page showing the snippet

---

## 7️⃣ View Snippet in Browser

Open in your browser:
```
http://localhost:3456/s/{CODE}
```

---

## 8️⃣ Test Error Cases

### Non-existent snippet (should return 404)
```bash
curl -i http://localhost:3456/s/NOTEXIST
```

### Empty text (should return 400)
```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "", "ttlSeconds": 0}'
```

### Invalid JSON (should return 400)
```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d 'invalid json'
```

### Wrong method on GET endpoint (should return 405)
```bash
curl -X POST http://localhost:3456/s/anycode
```

### Text too long (should return 400)
```bash
# Text over 4000 characters
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d "{\"text\": \"$(printf 'A%.0s' {1..4001})\", \"ttlSeconds\": 0}"
```

---

## 9️⃣ Complete Test Flow

```bash
# 1. Check server health
echo "1. Checking health..."
curl http://localhost:3456/healthz
echo -e "\n"

# 2. Create a snippet
echo "2. Creating snippet..."
RESPONSE=$(curl -s -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "Testing the complete flow!", "ttlSeconds": 0}')
echo $RESPONSE
echo -e "\n"

# 3. Extract the code
CODE=$(echo $RESPONSE | grep -o '"code":"[^"]*"' | cut -d'"' -f4)
echo "3. Snippet code: $CODE"
echo -e "\n"

# 4. Retrieve the snippet
echo "4. Retrieving snippet..."
curl -s http://localhost:3456/s/$CODE | head -20
echo -e "\n"

# 5. Show the URL
echo "5. View in browser: http://localhost:3456/s/$CODE"
```

---

## 🔟 Pretty Print JSON Responses

If you have `jq` installed:

```bash
curl -s -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "Pretty JSON!", "ttlSeconds": 0}' | jq
```

---

## Tips

- Use `-i` flag to see response headers:
  ```bash
  curl -i http://localhost:3456/api/v1/snips ...
  ```

- Use `-v` for verbose output (debugging):
  ```bash
  curl -v http://localhost:3456/api/v1/snips ...
  ```

- Save response to file:
  ```bash
  curl http://localhost:3456/s/{CODE} > snippet.html
  ```

- Measure response time:
  ```bash
  curl -w "\nTime: %{time_total}s\n" http://localhost:3456/healthz
  ```
