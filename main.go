package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/PuerkitoBio/goquery"
)

func main() {
	blogTitle, err := GetLatestBlogTitle("https://blog.logrocket.com/")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(blogTitle)
}

func GetLatestBlogTitle(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code %s", resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", err
	}

	title := ""
	doc.Find(".post-card-title").Each(func(i int, s *goquery.Selection) {
		title += "-" + s.Text() + "\n"
	})

	return title, nil
}
