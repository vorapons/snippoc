# Milestone 2 - MongoDB Integration ✅

## Overview
Successfully migrated from in-memory storage to MongoDB with TTL support, collision handling, and configuration management.

---

## ✅ Completed Tasks

### 1. **MongoDB Integration**
- ✅ Added MongoDB driver (`go.mongodb.org/mongo-driver`)
- ✅ Created MongoDB repository implementation
- ✅ Kept old in-memory repository for backwards compatibility
- ✅ Connected to MongoDB Atlas cluster

**Connection Details:**
```
URI: xxxx
Database: snaptest
Collection: snaps
```

### 2. **Configuration Management**
Created [`internal/config/config.go`](internal/config/config.go) with:
- Environment variable support
- Sensible defaults
- All MongoDB and server settings

**Configurable Settings:**
- `MONGO_URI` - MongoDB connection string
- `MONGO_DB_NAME` - Database name (default: snaptest)
- `MONGO_COLLECTION` - Collection name (default: snaps)
- `SERVER_PORT` - Server port (default: :3456)
- `BASE_URL` - Base URL for short links

### 3. **TTL (Time-To-Live) Support**
- ✅ **Default TTL**: 3 days for all snippets
- ✅ **MongoDB TTL Index**: Automatically created on `expiresAt` field
- ✅ **Custom TTL**: Can be specified via `ttlSeconds` in request
- ✅ **Prepared for Milestone 3**: TTL parameter ready for customization

**How it works:**
```go
// Snippet without explicit TTL → gets 3-day expiration
// Snippet with ttlSeconds: 3600 → expires in 1 hour
// MongoDB automatically deletes expired documents
```

### 4. **Collision Handling**
Enhanced snippet creation with retry mechanism:
- ✅ Retry up to **3 times** if code collision occurs
- ✅ Unique index on `code` field in MongoDB
- ✅ New error type: `domain.ErrCodeCollision`
- ✅ Graceful fallback if all retries fail

**Implementation:**
```go
// Try generating unique code 3 times
for attempt := 0; attempt < maxRetries; attempt++ {
    code := generateCode()
    err := repo.Save(snip)
    if err == ErrCodeCollision {
        continue // Try again with new code
    }
    return success
}
```

### 5. **Database Indexes**
MongoDB automatically creates:

1. **TTL Index** on `expiresAt`:
   ```javascript
   { "expiresAt": 1 }, expireAfterSeconds: 0
   ```
   - Documents expire at their `expiresAt` time
   - MongoDB removes them automatically

2. **Unique Index** on `code`:
   ```javascript
   { "code": 1 }, unique: true
   ```
   - Prevents duplicate codes
   - Enables collision detection

---

## 📁 New Files Created

### 1. [`internal/config/config.go`](internal/config/config.go)
Configuration management with environment variables and defaults.

### 2. [`internal/repo/mongo.go`](internal/repo/mongo.go)
MongoDB implementation of `SnipRepository` interface:
- `NewMongoSnipRepository()` - Constructor with TTL and index setup
- `Save()` - Insert with collision detection
- `GetByCode()` - Retrieve by code

### 3. **Kept Existing:** [`internal/repo/memory.go`](internal/repo/memory.go)
In-memory implementation still available as fallback.

---

## 🔄 Modified Files

### 1. [`main.go`](main.go)
**Changes:**
- Added MongoDB connection setup
- Added configuration loading
- Switched from memory to MongoDB repository
- Added connection health check
- Added graceful shutdown

**Before:**
```go
snipRepo := repo.NewMemorySnipRepository()
```

**After:**
```go
cfg := config.LoadConfig()
mongoClient := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
db := mongoClient.Database(cfg.MongoDBName)
snipRepo := repo.NewMongoSnipRepository(db, cfg.MongoCollection, cfg.DefaultTTLDays)
```

### 2. [`internal/usecase/snip.go`](internal/usecase/snip.go)
**Changes:**
- Added collision handling with 3-retry mechanism
- Refactored `CreateSnip()` to retry on collision
- Moved TTL calculation before the retry loop (optimization)

### 3. [`internal/domain/errors.go`](internal/domain/errors.go)
**Added:**
```go
ErrCodeCollision = errors.New("code collision")
```

### 4. [`README.md`](README.md)
**Updated:**
- Tech stack now lists MongoDB
- Features updated to reflect Milestone 2
- Added configuration section
- Added TTL information

### 5. [`go.mod`](go.mod)
**Added dependencies:**
- `go.mongodb.org/mongo-driver v1.17.9`
- Supporting packages (snappy, stats, crypto, sync, text)

---

## 🧪 Testing

### 1. Build Test
```bash
go build -o sniptest main.go
```
✅ **Result:** Builds successfully with no errors

### 2. Connection Test
Run the server and check logs:
```bash
./sniptest
```
Expected output:
```
✅ Connected to MongoDB successfully
🚀 Server listening on :3456
💾 Using MongoDB: snaptest / snaps
⏰ Default TTL: 3 days
```

### 3. API Test
```bash
# Create snippet
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "MongoDB test!", "ttlSeconds": 0}'

# Response includes code and shortUrl
{"code":"xY9zAb","shortUrl":"http://localhost:3456/s/xY9zAb"}

# View snippet
curl http://localhost:3456/s/xY9zAb
```

### 4. TTL Test
Check MongoDB collection after 3 days - documents should be automatically deleted.

---

## 🗄️ MongoDB Data Model

### Document Structure:
```javascript
{
  "_id": ObjectId("..."),
  "code": "xY9zAb",
  "text": "Hello, MongoDB!",
  "createdAt": ISODate("2026-02-24T..."),
  "expiresAt": ISODate("2026-02-27T..."),  // 3 days later
  "contentType": "text/plain"
}
```

### Indexes:
```javascript
// Unique index on code
{ "code": 1 }, unique: true

// TTL index on expiresAt
{ "expiresAt": 1 }, expireAfterSeconds: 0
```

---

## 🎯 What's Next (Milestone 3 Preparation)

The codebase is ready for:
- ✅ Custom TTL per snippet (already supported via `ttlSeconds`)
- ✅ TTL configuration adjustable through code
- ⏳ Statistics/analytics (MongoDB queries ready)
- ⏳ Optional endpoint: `GET /api/v1/snips/{code}` (JSON debug endpoint)

---

## 📊 Performance Considerations

### MongoDB Advantages:
- **Persistence** - Data survives server restarts
- **TTL** - Automatic cleanup of expired data
- **Scalability** - Can handle millions of snippets
- **Indexing** - Fast lookups by code
- **Collision Detection** - Unique constraints enforced

### Code Optimizations:
- **TTL Calculation** - Moved outside retry loop (computed once)
- **Early Returns** - Non-collision errors return immediately
- **Connection Pooling** - MongoDB driver handles connection pool
- **Index Creation** - Only done once at startup

---

## 🔐 Security Notes

**⚠️ For Production:**
1. Move MongoDB credentials to environment variables (already supported)
2. Use MongoDB IAM roles instead of password
3. Enable MongoDB network access restrictions
4. Use TLS/SSL for connections
5. Implement rate limiting
6. Add input sanitization for XSS prevention

---

## 📖 Developer Notes

### Switching Back to In-Memory (for testing):
```go
// In main.go, replace this line:
snipRepo := repo.NewMongoSnipRepository(db, cfg.MongoCollection, cfg.DefaultTTLDays)

// With this:
snipRepo := repo.NewMemorySnipRepository()
```

Both implementations satisfy the same `domain.SnipRepository` interface!

### MongoDB Queries for Debugging:
```javascript
// Connect to MongoDB
use snaptest

// View all snippets
db.snaps.find().pretty()

// Count snippets
db.snaps.countDocuments()

// View indexes
db.snaps.getIndexes()

// Find expired but not yet deleted
db.snaps.find({ expiresAt: { $lt: new Date() } })
```

---

## ✨ Summary

**Milestone 2 is complete!** The application now:
- 💾 Uses MongoDB for persistent storage
- ⏰ Automatically expires old snippets (3 days default)
- 🔄 Handles code collisions with retry logic
- ⚙️ Configurable via environment variables
- 🏗️ Maintains clean architecture with repository pattern
- ✅ 100% backward compatible API

All functionality from Milestone 1 is preserved, with added persistence and production-ready features!
