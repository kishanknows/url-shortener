package workers

import (
	"log"
	"strings"
	"time"
	"url-shortner/internal/cache"
	"url-shortner/internal/database"
)

func StartClickSyncWorker(db *database.Database, rdb *cache.Cache){
	ticker := time.NewTicker(1 * time.Minute)

	go func(){
		for range ticker.C {
			syncClicks(db, rdb)
		}
	}()
}

func syncClicks(db *database.Database, rdb *cache.Cache){
	log.Println("syncing clicks...")
	ctx := rdb.Context
	var cursor uint64

	for {
		keys, nextCursor, err := rdb.RDB.Scan(ctx, cursor, "clicks:*", 100).Result()
		if err != nil {
			log.Println("redis key scan error: ", err)
			return
		}

		for _, key := range keys {
			shortCode := strings.TrimPrefix(key, "clicks:")
			count, err := rdb.RDB.Get(ctx, key).Int()

			if err != nil {
				continue
			}

			_, err = db.DB.Exec(`
				UPDATE short_urls 
				SET clicks = clicks + $1
				WHERE short_code = $2
			`, count, shortCode)

			if err != nil {
				log.Println("db update failed: ", err)
				continue
			}

			rdb.RDB.Del(ctx, key)
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
}