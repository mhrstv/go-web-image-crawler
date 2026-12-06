package crawler

import (
	"context"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"imgcrawler/internal/imaging"
	"imgcrawler/internal/storage"
)

type Crawler struct {
	workers   int
	external  bool
	wait      time.Duration
	processor *imaging.Processor
	store     *storage.Store
	scope     scope
	fetcher   *fetcher
	seen      sync.Map
}

func New(workers int, external bool, wait time.Duration, processor *imaging.Processor, store *storage.Store) *Crawler {
	return &Crawler{
		workers:   workers,
		external:  external,
		wait:      wait,
		processor: processor,
		store:     store,
	}
}

func (c *Crawler) Run(ctx context.Context, seeds []string) error {
	fetcher, closeBrowser, err := newFetcher(ctx, c.wait)
	if err != nil {
		return err
	}
	defer closeBrowser()

	c.fetcher = fetcher
	c.scope = newScope(seeds, c.external)

	jobs := make(chan string)
	results := make(chan []string)

	var wg sync.WaitGroup
	for i := 0; i < c.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.work(ctx, jobs, results)
		}()
	}

	visited := make(map[string]bool)
	var queue []string
	enqueue := func(link string) {
		if !visited[link] {
			visited[link] = true
			queue = append(queue, link)
		}
	}
	for _, seed := range seeds {
		enqueue(seed)
	}

	pending := 0
loop:
	for len(queue) > 0 || pending > 0 {
		var out chan string
		var next string
		if len(queue) > 0 {
			out = jobs
			next = queue[0]
		}
		select {
		case out <- next:
			queue = queue[1:]
			pending++
		case links := <-results:
			pending--
			for _, link := range links {
				enqueue(link)
			}
		case <-ctx.Done():
			break loop
		}
	}

	close(jobs)
	wg.Wait()
	return nil
}

func (c *Crawler) work(ctx context.Context, jobs <-chan string, results chan<- []string) {
	for link := range jobs {
		links := c.visit(ctx, link)
		select {
		case results <- links:
		case <-ctx.Done():
			return
		}
	}
}

func (c *Crawler) visit(ctx context.Context, rawURL string) []string {
	base, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}
	body, err := c.fetcher.fetch(rawURL)
	if err != nil {
		log.Printf("fetch %s: %v", rawURL, err)
		return nil
	}
	links, images, err := parse(base, strings.NewReader(body))
	if err != nil {
		log.Printf("parse %s: %v", rawURL, err)
		return nil
	}

	for _, img := range images {
		c.saveImage(ctx, rawURL, img)
	}

	var allowed []string
	for _, link := range links {
		if c.scope.allows(link) {
			allowed = append(allowed, link)
		}
	}
	return allowed
}

func (c *Crawler) saveImage(ctx context.Context, pageURL string, found pageImage) {
	if _, loaded := c.seen.LoadOrStore(found.URL, struct{}{}); loaded {
		return
	}
	img, err := c.processor.Process(ctx, found.URL)
	if err != nil {
		log.Printf("image %s: %v", found.URL, err)
		return
	}
	img.PageURL = pageURL
	img.Alt = found.Alt
	img.Title = found.Title
	if err := c.store.Save(ctx, img); err != nil {
		log.Printf("save %s: %v", found.URL, err)
	}
}
