package scraper

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Article represents a Substack article with its content
type Article struct {
	Title       string
	Author      string
	PublishedAt time.Time
	Content     string
	URL         string
	ImageURLs   []string
}

// ScrapeSubstack extracts content from a Substack article URL
func ScrapeSubstack(url string) (*Article, error) {
	// Make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	article := &Article{
		URL: url,
	}

	// Extract title
	article.Title = strings.TrimSpace(doc.Find("h1.post-title").Text())
	if article.Title == "" {
		article.Title = strings.TrimSpace(doc.Find("h1").First().Text())
	}

	// Extract author - try multiple selectors
	authorSelectors := []string{
		".byline-link",
		".author-name",
		".substack-author",
		".post-header .author",
		"meta[name='author']",
	}

	for _, selector := range authorSelectors {
		if selector == "meta[name='author']" {
			// Special case for meta tag
			author, exists := doc.Find(selector).Attr("content")
			if exists && author != "" {
				article.Author = strings.TrimSpace(author)
				break
			}
		} else {
			author := strings.TrimSpace(doc.Find(selector).Text())
			if author != "" {
				article.Author = author
				break
			}
		}
	}

	// If author is still empty, try to extract from URL
	if article.Author == "" {
		parts := strings.Split(url, "//")
		if len(parts) > 1 {
			domainParts := strings.Split(parts[1], ".")
			if len(domainParts) > 0 {
				article.Author = strings.Split(domainParts[0], "/")[0]
			}
		}
	}

	// Extract publish date
	dateStr := doc.Find("time").AttrOr("datetime", "")
	if dateStr != "" {
		publishDate, err := time.Parse(time.RFC3339, dateStr)
		if err == nil {
			article.PublishedAt = publishDate
		}
	}

	// Extract content
	contentSelector := ".available-content, .subscriber-content, .post-content, .body"
	contentHTML, err := doc.Find(contentSelector).Html()
	if err != nil {
		return nil, fmt.Errorf("failed to extract content: %w", err)
	}
	article.Content = contentHTML

	// Extract images
	doc.Find(contentSelector + " img").Each(func(i int, s *goquery.Selection) {
		if src, exists := s.Attr("src"); exists && src != "" {
			article.ImageURLs = append(article.ImageURLs, src)
		}
	})

	return article, nil
}

// ScrapeWordPress extracts content from a WordPress article URL
func ScrapeWordPress(url string) (*Article, error) {
	// Make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	article := &Article{
		URL: url,
	}

	// Extract title - WordPress sites typically use article/header/h1 or .entry-title
	article.Title = strings.TrimSpace(doc.Find(".entry-title").Text())
	if article.Title == "" {
		article.Title = strings.TrimSpace(doc.Find("article header h1").Text())
	}
	if article.Title == "" {
		article.Title = strings.TrimSpace(doc.Find("h1.entry-title").Text())
	}
	if article.Title == "" {
		article.Title = strings.TrimSpace(doc.Find("h1").First().Text())
	}

	// Extract author - try multiple selectors common in WordPress
	authorSelectors := []string{
		".author-name",
		".entry-author",
		".author .fn",
		".author-link",
		".author a",
		"meta[name='author']",
		".author-info",
		".byline",
	}

	for _, selector := range authorSelectors {
		if selector == "meta[name='author']" {
			// Special case for meta tag
			author, exists := doc.Find(selector).Attr("content")
			if exists && author != "" {
				article.Author = strings.TrimSpace(author)
				break
			}
		} else {
			author := strings.TrimSpace(doc.Find(selector).Text())
			if author != "" {
				article.Author = author
				break
			}
		}
	}

	// If author is still empty, try to extract from URL or site name
	if article.Author == "" {
		// Try getting site name
		siteName := strings.TrimSpace(doc.Find("meta[property='og:site_name']").AttrOr("content", ""))
		if siteName != "" {
			article.Author = siteName
		} else {
			// Extract from domain
			parts := strings.Split(url, "//")
			if len(parts) > 1 {
				domainParts := strings.Split(parts[1], ".")
				if len(domainParts) > 0 {
					article.Author = strings.Split(domainParts[0], "/")[0]
				}
			}
		}
	}

	// Extract publish date - WordPress typically uses time.entry-date or meta tags
	// First try time element
	dateStr := doc.Find("time.entry-date").AttrOr("datetime", "")
	if dateStr == "" {
		dateStr = doc.Find(".posted-on time").AttrOr("datetime", "")
	}
	if dateStr == "" {
		dateStr = doc.Find("meta[property='article:published_time']").AttrOr("content", "")
	}

	if dateStr != "" {
		// Try different date formats
		formats := []string{
			time.RFC3339,
			"2006-01-02T15:04:05-07:00",
			"2006-01-02 15:04:05",
			"2006-01-02",
		}

		for _, format := range formats {
			publishDate, err := time.Parse(format, dateStr)
			if err == nil {
				article.PublishedAt = publishDate
				break
			}
		}
	}

	// Extract content - WordPress typically uses .entry-content, .post-content or article
	contentSelectors := []string{
		".entry-content",
		".post-content",
		"article .content",
		".article-content",
		"article",
		".post",
	}

	var contentHTML string
	for _, selector := range contentSelectors {
		selection := doc.Find(selector)
		if selection.Length() > 0 {
			html, err := selection.Html()
			if err == nil && html != "" {
				contentHTML = html
				break
			}
		}
	}

	if contentHTML == "" {
		return nil, fmt.Errorf("failed to extract content: no content found")
	}

	article.Content = contentHTML

	// Extract images
	for _, selector := range contentSelectors {
		if contentHTML != "" {
			doc.Find(selector + " img").Each(func(i int, s *goquery.Selection) {
				if src, exists := s.Attr("src"); exists && src != "" {
					// Make sure the image URL is absolute
					if !strings.HasPrefix(src, "http") {
						// Handle relative URLs
						if strings.HasPrefix(src, "/") {
							// Domain relative
							parts := strings.Split(url, "//")
							if len(parts) > 1 {
								domainParts := strings.Split(parts[1], "/")
								if len(domainParts) > 0 {
									protocol := strings.Split(url, ":")[0]
									src = protocol + "://" + domainParts[0] + src
								}
							}
						} else {
							// Path relative
							src = url + "/" + src
						}
					}
					article.ImageURLs = append(article.ImageURLs, src)
				}
			})
			break
		}
	}

	return article, nil
}

// ScrapeURL detects the type of site and uses the appropriate scraper
func ScrapeURL(url string) (*Article, error) {
	// Check if it's a Substack URL
	if strings.Contains(url, "substack.com") || strings.Contains(url, ".substack.") {
		return ScrapeSubstack(url)
	}

	// Otherwise use WordPress scraper
	return ScrapeWordPress(url)
}
