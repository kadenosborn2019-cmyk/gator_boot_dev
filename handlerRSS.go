package main

import (
	"context"
	"crypto/tls"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func httpClientRSS() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()

	if t.TLSClientConfig == nil {
		t.TLSClientConfig = &tls.Config{}
	}
	t.TLSClientConfig.MinVersion = tls.VersionTLS12

	t.MaxIdleConns = 100
	t.MaxIdleConnsPerHost = 10
	t.IdleConnTimeout = 30 * time.Second
	return &http.Client{
		Transport: t,
		Timeout:   15 * time.Second,
	}
}

func fetchFeed(ctx context.Context, feedUrl string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedUrl, nil)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("request failed: %w", err)
	}

	req.Header.Set("User-Agent", "gatorRSS/0.1")

	client := httpClientRSS()
	resp, err := client.Do(req)
	if err != nil {
		return &RSSFeed{}, fmt.Errorf("no response: %w", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &RSSFeed{}, nil
	}

	rss := &RSSFeed{}
	err = xml.Unmarshal(body, rss)
	if err != nil {
		return &RSSFeed{}, nil
	}

	rss.Channel.Description = html.UnescapeString(rss.Channel.Description)
	rss.Channel.Title = html.UnescapeString(rss.Channel.Title)

	for i, item := range rss.Channel.Item {
		rss.Channel.Item[i].Title = html.UnescapeString(item.Title)
		rss.Channel.Item[i].Link = html.UnescapeString(item.Link)
		rss.Channel.Item[i].Description = html.UnescapeString(item.Description)
		rss.Channel.Item[i].PubDate = html.UnescapeString(item.PubDate)
	}

	return rss, nil

}
