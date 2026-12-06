package crawler

import (
	"context"
	"time"

	"github.com/chromedp/chromedp"
)

const pageTimeout = 30 * time.Second

type fetcher struct {
	ctx  context.Context
	wait time.Duration
}

func newFetcher(ctx context.Context, wait time.Duration) (*fetcher, context.CancelFunc, error) {
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, chromedp.DefaultExecAllocatorOptions[:]...)
	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	cancel := func() {
		cancelBrowser()
		cancelAlloc()
	}
	if err := chromedp.Do(browserCtx); err != nil {
		cancel()
		return nil, nil, err
	}
	return &fetcher{ctx: browserCtx, wait: wait}, cancel, nil
}

func (f *fetcher) fetch(rawURL string) (string, error) {
	tabCtx, cancelTab := chromedp.NewContext(f.ctx)
	defer cancelTab()
	ctx, cancel := context.WithTimeout(tabCtx, pageTimeout)
	defer cancel()

	if _, err := chromedp.Run(ctx, chromedp.Navigate(rawURL)); err != nil {
		return "", err
	}
	if err := chromedp.Do(ctx,
		chromedp.WaitReady("body"),
		chromedp.Sleep(f.wait),
	); err != nil {
		return "", err
	}

	body, err := chromedp.Run(ctx, chromedp.OuterHTML("html"))
	return body, err
}
