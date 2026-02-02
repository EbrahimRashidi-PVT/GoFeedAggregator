package main

import (
	"encoding/xml"
	"io"
	"net/http"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Language    string    `xml:"language"`
		Description string    `xml:"description"`
		Items       []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func urlToFeed(url string) (RSSFeed, error) {
	httpClient := http.Client{ // create a new http client
		Timeout: 10 * time.Second, // set the timeout to 10 seconds to prevent the program from hanging from a slow or unresponsive server
		// after 10 seconds the request will be cancelled
	}

	resp, err := httpClient.Get(url) // send a GET request to the URL
	if err != nil {
		return RSSFeed{}, err
	}
	defer resp.Body.Close() // close the response body when the function returns

	dat, err := io.ReadAll(resp.Body) // read the response body
	if err != nil {
		return RSSFeed{}, err // return an empty RSSFeed and the error if reading the response body fails
	}
	rssFeed := RSSFeed{}               // create a new RSSFeed struct
	err = xml.Unmarshal(dat, &rssFeed) // unmarshal the response body into the RSSFeed struct
	if err != nil {
		return RSSFeed{}, err
	}

	return rssFeed, nil // return the RSSFeed struct and nil error

}
