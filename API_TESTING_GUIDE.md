# 📖 Web Crawler API - Complete Testing Guide

## 🎯 What This API Does

This is an **RSS Feed Aggregator** that:

1. Allows users to create accounts
2. Users can create and register RSS feeds
3. Users can follow specific feeds
4. Background goroutines automatically fetch posts from RSS feeds every minute
5. Authenticated users can retrieve posts from feeds they follow

---

## 🔧 Fix DNS Error Issue

**Problem:** The error `dial tcp: lookup wageslane.dev: no such host` means you have a feed in your database with a non-existent URL.

**Solution:** Either:

1. **Delete the bad feed from database**, OR
2. **Restart with a fresh database** (recommended for testing)

---

## 🧪 Complete API Testing Guide

### **Environment Setup**

Make sure your `.env` has:

```
PORT=8080
DB_URL=postgres://username:password@localhost:5432/dbname
```

---

## 📝 Step-by-Step Testing with Thunder Client

### **Step 1: Create a User** ✅

Creates a new user account and returns an API key for authentication.

**Endpoint:** `POST http://localhost:8080/v1/users`

**Headers:**

```
Content-Type: application/json
```

**Body:**

```json
{
  "name": "John Doe"
}
```

**Expected Response:**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2025-10-27T15:00:00Z",
  "updated_at": "2025-10-27T15:00:00Z",
  "name": "John Doe",
  "api_key": "abc123def456ghi789..."
}
```

**✅ Save the `api_key`** - you'll need it for authenticated requests!

---

### **Step 2: Get User Info** ✅

Retrieve the current authenticated user's information.

**Endpoint:** `GET http://localhost:8080/v1/users`

**Headers:**

```
Authorization: ApiKey YOUR_API_KEY_HERE
```

**Expected Response:**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2025-10-27T15:00:00Z",
  "updated_at": "2025-10-27T15:00:00Z",
  "name": "John Doe",
  "api_key": "abc123def456ghi789..."
}
```

---

### **Step 3: Create a Feed** ✅

Create a new RSS feed. **Must be authenticated!**

**Endpoint:** `POST http://localhost:8080/v1/feeds`

**Headers:**

```
Authorization: ApiKey YOUR_API_KEY_HERE
Content-Type: application/json
```

**Body:**

```json
{
  "name": "WagsLane Blog",
  "url": "https://wagslane.dev/index.xml"
}
```

**Other good test RSS feeds:**

- `https://wagslane.dev/index.xml`
- `https://www.nasa.gov/rss/dyn/breaking_news.rss`
- `https://rss.cnn.com/rss/edition.rss`
- `https://feeds.bbci.co.uk/news/rss.xml`

**Expected Response:**

```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "created_at": "2025-10-27T15:01:00Z",
  "updated_at": "2025-10-27T15:01:00Z",
  "name": "WagsLane Blog",
  "url": "https://wagslane.dev/index.xml",
  "user_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**✅ Save the feed `id`** - you'll need it for following!

---

### **Step 4: Get All Available Feeds** ✅

Get list of all feeds in the system. **No authentication required!**

**Endpoint:** `GET http://localhost:8080/v1/feeds`

**Headers:** None

**Expected Response:**

```json
[
  {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "created_at": "2025-10-27T15:01:00Z",
    "updated_at": "2025-10-27T15:01:00Z",
    "name": "WagsLane Blog",
    "url": "https://wagslane.dev/index.xml",
    "user_id": "550e8400-e29b-41d4-a716-446655440000"
  }
]
```

---

### **Step 5: Follow a Feed** ✅

Subscribe a user to a specific feed. This connects the user to the feed so they can receive posts.

**Endpoint:** `POST http://localhost:8080/v1/feed_follows`

**Headers:**

```
Authorization: ApiKey YOUR_API_KEY_HERE
Content-Type: application/json
```

**Body:**

```json
{
  "feed_id": "660e8400-e29b-41d4-a716-446655440001"
}
```

**Expected Response:**

```json
{
  "id": "770e8400-e29b-41d4-a716-446655440002",
  "created_at": "2025-10-27T15:02:00Z",
  "updated_at": "2025-10-27T15:02:00Z",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "feed_id": "660e8400-e29b-41d4-a716-446655440001"
}
```

**✅ Save the `feed_follows.id`** - you'll need it to unfollow!

---

### **Step 6: Get User's Followed Feeds** ✅

Get all feeds that the current user is following.

**Endpoint:** `GET http://localhost:8080/v1/feed_follows`

**Headers:**

```
Authorization: ApiKey YOUR_API_KEY_HERE
```

**Expected Response:**

```json
[
  {
    "id": "770e8400-e29b-41d4-a716-446655440002",
    "created_at": "2025-10-27T15:02:00Z",
    "updated_at": "2025-10-27T15:02:00Z",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "feed_id": "660e8400-e29b-41d4-a716-446655440001"
  }
]
```

---

### **Step 7: Get Posts from Followed Feeds** ✅

Retrieve the latest posts from all feeds the user is following. **Posts are automatically fetched by background goroutines!**

**Endpoint:** `GET http://localhost:8080/v1/posts`

**Headers:**

```
Authorization: ApiKey YOUR_API_KEY_HERE
```

**Expected Response:**

```json
[
  {
    "id": "880e8400-e29b-41d4-a716-446655440003",
    "created_at": "2025-10-27T15:03:00Z",
    "updated_at": "2025-10-27T15:03:00Z",
    "title": "Understanding Go Interfaces",
    "description": "Learn how to use interfaces in Go...",
    "published_at": "2025-10-20T10:00:00Z",
    "url": "https://wagslane.dev/posts/understanding-go-interfaces/",
    "feed_id": "660e8400-e29b-41d4-a716-446655440001"
  },
  {
    "id": "990e8400-e29b-41d4-a716-446655440004",
    "created_at": "2025-10-27T15:03:01Z",
    "updated_at": "2025-10-27T15:03:01Z",
    "title": "Concurrency Patterns in Go",
    "description": null,
    "published_at": "2025-10-19T09:00:00Z",
    "url": "https://wagslane.dev/posts/concurrency-patterns/",
    "feed_id": "660e8400-e29b-41d4-a716-446655440001"
  }
]
```

**⏰ Note:** Posts appear after the scraper goroutines fetch them (every minute). Wait a bit after following a feed!

---

### **Step 8: Unfollow a Feed** ✅

Remove a feed from the user's followed feeds.

**Endpoint:** `DELETE http://localhost:8080/v1/feed_follows/{feedFollowID}`

**Headers:**

```
Authorization: ApiKey YOUR_API_KEY_HERE
```

**Example URL:**

```
DELETE http://localhost:8080/v1/feed_follows/770e8400-e29b-41d4-a716-446655440002
```

**Expected Response:**

```json
{}
```

---

## 🎮 Complete Test Flow Summary

```
1. POST /v1/users          → Create user, get API key
2. POST /v1/feeds          → Create a feed (use API key)
3. POST /v1/feed_follows   → Follow the feed (use API key)
4. Wait ~1 minute          → Let scraper fetch posts
5. GET /v1/posts           → Get posts (use API key)
```

---

## 🔄 Background Scraper

- Runs **10 goroutines** simultaneously
- Fetches feeds **every 1 minute**
- Automatically creates posts in database
- Logs when it finds new posts

**Logs to watch for:**

```
Feed WagsLane Blog collection,5 posts found
```

---

## 🐛 Common Issues & Solutions

### Issue 1: "column 'id' does not exist"

**Fixed!** ✅ - SQL syntax errors have been corrected.

### Issue 2: "dial tcp: lookup xyz.dev: no such host"

**Solution:** The RSS URL doesn't exist. Use valid RSS feeds like:

- `https://wagslane.dev/index.xml`
- `https://www.nasa.gov/rss/dyn/breaking_news.rss`

### Issue 3: "Auth err" on authenticated requests

**Solution:** Include `Authorization: ApiKey YOUR_API_KEY` header

### Issue 4: Empty posts after following feed

**Solution:** Wait up to 1 minute for background scraper to fetch posts

---

## 📋 Quick Reference

| Endpoint                | Method | Auth Required | What It Does              |
| ----------------------- | ------ | ------------- | ------------------------- |
| `/v1/healthz`           | GET    | No            | Server health check       |
| `/v1/users`             | POST   | No            | Create user               |
| `/v1/users`             | GET    | Yes           | Get current user          |
| `/v1/feeds`             | POST   | Yes           | Create feed               |
| `/v1/feeds`             | GET    | No            | Get all feeds             |
| `/v1/posts`             | GET    | Yes           | Get followed feeds' posts |
| `/v1/feed_follows`      | POST   | Yes           | Follow a feed             |
| `/v1/feed_follows`      | GET    | Yes           | Get followed feeds        |
| `/v1/feed_follows/{id}` | DELETE | Yes           | Unfollow a feed           |

---

## 💡 Pro Tips

1. **Use Thunder Client Collections** - Save all requests for easy testing
2. **Test with multiple users** - Create 2-3 users and see how feeds work
3. **Try different RSS feeds** - Not all RSS feeds work perfectly
4. **Watch the server logs** - See when scrapers run and find posts
5. **Test error cases** - Invalid API keys, malformed JSON, etc.

---

Happy Testing! 🚀
