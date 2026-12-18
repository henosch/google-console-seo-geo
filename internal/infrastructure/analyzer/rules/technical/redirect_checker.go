package technical

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type RedirectChecker struct{}

const (
	maxRedirectPagesChecked  = 50
	redirectCheckConcurrency = 5
)

func (c *RedirectChecker) EstimateWork(result crawler.CrawlResult) int {
	return min(len(result.Pages), maxRedirectPagesChecked)
}

func (c *RedirectChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	// Counts hops; never follows more than 10.
	followClient := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}
	// Returns the first response as is, to read the initial redirect status.
	noFollowClient := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	var mutex sync.Mutex
	var waitGroup sync.WaitGroup
	semaphore := make(chan struct{}, redirectCheckConcurrency)
	redirectChains := 0
	temporaryRedirects := 0

	for _, page := range result.Pages[:min(len(result.Pages), maxRedirectPagesChecked)] {
		waitGroup.Add(1)
		go func(pageURL string) {
			defer waitGroup.Done()
			defer result.Progress.Done(1)
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			hops := 0
			request, err := http.NewRequest(http.MethodHead, pageURL, nil)
			if err != nil {
				return
			}
			request.Header.Set("User-Agent", crawlerUserAgent)
			clientWithCounter := *followClient
			clientWithCounter.CheckRedirect = func(redirectRequest *http.Request, via []*http.Request) error {
				hops = len(via)
				return followClient.CheckRedirect(redirectRequest, via)
			}
			response, err := clientWithCounter.Do(request)
			if err != nil {
				return
			}
			response.Body.Close()
			if hops == 0 {
				return
			}

			isTemporary := false
			initialRequest, err := http.NewRequest(http.MethodHead, pageURL, nil)
			if err == nil {
				initialRequest.Header.Set("User-Agent", crawlerUserAgent)
				if initialResponse, err := noFollowClient.Do(initialRequest); err == nil {
					initialResponse.Body.Close()
					isTemporary = initialResponse.StatusCode == http.StatusFound || initialResponse.StatusCode == http.StatusTemporaryRedirect
				}
			}

			mutex.Lock()
			defer mutex.Unlock()
			if hops > 1 {
				redirectChains++
			}
			if isTemporary {
				temporaryRedirects++
			}
		}(page.URL)
	}
	waitGroup.Wait()

	chainRule := valueobject.NewAuditRule("redirect_chains", valueobject.CategoryTechnical, valueobject.SeverityMedium)
	if redirectChains > 0 {
		chainRule.Warn(
			fmt.Sprintf("%d redirect chains detected (more than 1 hop)", redirectChains),
			"Eliminate redirect chains by updating links to point directly to the final destination URL.",
		)
	} else {
		chainRule.Pass("No redirect chains detected")
	}
	rules = append(rules, chainRule)

	tempRedirectRule := valueobject.NewAuditRule("temporary_redirects", valueobject.CategoryTechnical, valueobject.SeverityLow)
	if temporaryRedirects > 0 {
		tempRedirectRule.Warn(
			fmt.Sprintf("%d temporary (302/307) redirects found that may need to be permanent (301)", temporaryRedirects),
			"Convert temporary redirects to permanent 301 redirects if the move is permanent. Search engines pass more link equity through 301 redirects.",
		)
	} else {
		tempRedirectRule.Pass("No unnecessary temporary redirects")
	}
	rules = append(rules, tempRedirectRule)

	return rules
}

const crawlerUserAgent = crawler.BrowserUserAgent
