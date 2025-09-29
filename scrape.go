package main

import (
	"fmt"

	"github.com/gocolly/colly"
)

// CarReview stores the scraped data
type CarReview struct {
	Review string
}

func main() {
	// Instantiate default collector
	c := colly.NewCollector()

	// Struct to hold the scraped data
	var review CarReview

	// Scrape the review sentence
	c.OnHTML("#primary_list_best_compact_cars > div > div > div.css-olyy4 > div > div > div > p", func(e *colly.HTMLElement) {
		review.Review = e.Text
		fmt.Println("Review found:", review.Review)
	})

	// Before making a request
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting", r.URL.String())
	})

	// After scraping
	c.OnScraped(func(r *colly.Response) {
		fmt.Printf("\nCar Review Struct:\nReview: %s\n", review.Review)
	})

	// Start scraping the KBB cars page
	c.Visit("https://www.kbb.com/cars/")
} // <- Make sure this closing brace is present
