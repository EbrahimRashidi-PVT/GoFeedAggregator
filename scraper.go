package main

import (
	"context"
	"database/sql"
	"log"
	"rssagg/internal/database"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

func startScraping(
	db *database.Queries,
	concurency int,
	timeBetweenRequests time.Duration,
) {
	log.Printf("Scraping on %v goroutines every %s duration", concurency, timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C { // this will run the loop every time the ticker ticks almost immediately
		feeds, err := db.GetNextFeedsToFetch(context.Background(), int32(concurency)) // get the next 10 feeds to fetch
		if err != nil {
			log.Println("error fetching feeds: ", err)
			continue // skip this iteration and try again since there is no time to stop the program
		}
		wg := &sync.WaitGroup{}      // create a wait group to wait for all the goroutines to finish
		for _, feed := range feeds { // loop through the feeds
			wg.Add(1)                   // add 1 to the wait group
			go scrapeFeed(db, wg, feed) // start a new goroutine to scrape the feed
		}
		wg.Wait() // wait for all the goroutines to finish
	}

}

func scrapeFeed(db *database.Queries, wg *sync.WaitGroup, feed database.Feed) {
	defer wg.Done() // decrement the wait group counter when the function returns that means all the goroutines have finished
	log.Printf("Scraping feed: %s", feed.Name)

	_, err := db.MarkedFeedAsFetched(context.Background(), feed.ID) // mark the feed as fetched
	if err != nil {
		log.Println("error marking feed as fetched: ", err)
		return
	}
	rssFeed, err := urlToFeed(feed.Url) // fetch the feed
	if err != nil {
		log.Println("error fetching feed: ", err)
		return
	}
	for _, item := range rssFeed.Channel.Items { // loop through the items
		//log.Println("Found post: ", item.Title, "on feed: ", feed.Name)
		description := sql.NullString{} // create a null string to store the description if it is empty it will be null
		if item.Description != "" {
			description.String = item.Description
			description.Valid = true
		}
		pubAt, err := time.Parse(time.RFC1123, item.PubDate)
		if err != nil {
			log.Printf("error parsing date %v wiht err %v ", item.PubDate, err)
			continue
		}

		_, err = db.CreatePost(context.Background(), database.CreatePostParams{ // create a new post and return the post to the database for storage
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Description: description,
			PublishedAt: pubAt,
			Title:       item.Title,
			Url:         item.Link,
			FeedID:      feed.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("failed to create post: %v ", err)
			continue
		}
	}
	log.Printf("Feed %s collected, %v posts found ", feed.Name, len(rssFeed.Channel.Items)) // log the number of posts found
}
