# Performance Fixes: Likes/Dislikes + Notifications Slowness

## Status: In Progress

### 1. [✅ DONE] Add DB Indexes (backend/database/migrations.go)
   - Added idx_post_reactions_post_reaction, idx_comment_reactions_comment_reaction  
   - Applied via sqlite3 to forum.db/forum.container.db

### 2. [✅ DONE] Optimize Reaction Count Queries (backend/api/reactions.go)
   - Single GROUP BY query replaces 2x COUNT(*) for likes/dislikes
   - Updated GetPostReactions, GetCommentReactions, GetPostReactionCounts batch

### 3. [TODO] Add WS Reaction Updates (backend/handlers/reactions.go)
   - Broadcast 'reaction_update' to post/comment author after reaction change
   - Compute counts in transaction

### 4. [TODO] Frontend WS Handling + Optimize Polling (frontend/app.js)
   - handleWebSocketMessage 'reaction_update': update UI reactions without refetch
   - notificationRefreshTimer: 10000ms (10s) from 5000ms

### 5. [TODO] Test & Restart
   - docker-compose up -d (rebuild backend)
   - Test likes real-time for author, faster notifications

### 6. [TODO] Cleanup TODO.md

**Track progress here.**
