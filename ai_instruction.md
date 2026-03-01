<!-- Project Brief -->
We’ll build a URL shortener for text:
POST /api/v1/snips receives a long plain string (or JSON), stores it in MongoDB
generates a short code (e.g., aZ3kP9)
returns a short link like https://myweb.com/s/aZ3kP9
GET /s/{code} renders an HTML page showing the stored string (plain text on page)
optionally GET /api/v1/snips/{code} returns JSON (useful for debugging)

<!-- Acchitechture -->
cmd/server/main.go              (wire dependencies, start http server)
internal/http/handler           (HTTP handlers / routing)
internal/usecase                (business logic)
internal/repo                   (mongo implementation)
internal/domain                 (entities, errors)
internal/config                 (env config)

<!-- Data model in MongoDB -->
{
  "_id": ObjectId("..."),
  "code": "aZ3kP9",
  "text": "very long string....",
  "createdAt": "2026-02-23T...",
  "expiresAt": null,
  "contentType": "text/plain"
}

<!-- API Design  -->
POST /api/v1/snips
Request (JSON):
{ "text": "hello world", "ttlSeconds": 0 }
Response:
{
  "code": "aZ3kP9",
  "shortUrl": "https://myweb.com/s/aZ3kP9"
}

<!-- Resolve snippet (HTML) -->
GET /s/{code} → returns text/html

<!-- Instruction  -->
<!-- Milestone 1 (no Mongo yet): in-memory repo -->
Tasks
Create domain + repo interface
In-memory repo implementation (map[string]Snip + mutex)
Usecases
HTTP server with 2 routes:
POST /api/v1/snips
GET /s/{code}

<!-- Milestone 2 -->
- change in-memory repo to mongodb by keep old in-memory repo files
- add connection to mongodb using following detail
    
- database : sniptest collection : snaps
- collection snips for store snap data by using TTL
- function save to mongo please use 3days for TTL but please prepare for next milestone
by support argument for TTL setting 
- support Collision handling when generate code,by retry to generate new for 3 times