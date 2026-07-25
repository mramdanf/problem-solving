package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

/*
 You are working as a backend engineer for ABC Network - ABC.com . Recently, you
 noticed a slowdown of certain pages of the site, and want to investigate the
 issue. The site ABC Network - ABC.com is served by an application server that
 is placed behind an Nginx frontend proxy. You have collected several Nginx
 access log files, where Nginx records each request to the site.

 The access log file format is <URL>, <Response Time>, <Response Status>, with data as follows:

 /articles.html?id=4, 0.12s, Status Code: 200
 /articles.html?id=4, 0.23s, Status Code: 200
 /articles.html?id=1, 0.33s, Status Code: 401
 /vendor/bootstrap.min.js, 0.89s, Status Code: 200
 /vendor/bootstrap.gif, 0.05s, Status Code: 200
 /VENDOR/BOOTSTRAP.MIN.JS, 0.67s, Status Code: 200
 /VENDOR/BOOTSTRAP.MIN.JS, 0.63s, Status Code: 401
 /articles.html?id=4, 0.12s, Status Code: 401
 /vendor/bootstrap.min.js --
 /articles.html?id=4 --

 Write a function analyze_requests that accepts the path of the Nginx access logfile, and returns a list of the 10 URLs with the largest average processing time.
 For example:

 /articles.html?id=4
 /articles.html?id=1
 /vendor/bootstrap.min.js
 /vendor/bootstrap.min.css
 /img/logo/vendor_3.png
 …

 Additional requirements
 Consider only the average processing time of each URL, not the individual processing times.
 Consider only GET requests that have returned the 200 status code. Ignore all other methods and status codes.
 Consider the URLs to be case-insensitive. (/articles.html == /ARTICLES.html)
 Exclude all URLs ending in .gif, since they are not relevant for this analysis.

 Sort the output URLs by decreasing average processing time. For simplicity, ignore the unlikely case where different URLs have exactly the same average processing time.
 If the input log file contains fewer than 10 distinct URLs, your function will return fewer than 10 elements. In the extreme case of an empty log file, the output will be an empty list.
 Push your code to a version management tool of your choice.

 Assumptions
 All fields described in the sample input are guaranteed to be present, and have a valid value.
 We will assess your solution based on the clarity of your code, output for edge cases, tests, and other considerations related to scalability issues that your solution might pose.
*/

type reqStat struct {
	count int
	sum   float64
}

type reqAvg struct {
	url string
	avg float64
}

func request_analyzer(requests []string) []string {
	stats := make(map[string]*reqStat)

	for _, req := range requests {
		parts := strings.Split(req, ", ")
		if len(parts) < 3 {
			continue
		}

		statusCode, err := strconv.Atoi(strings.TrimPrefix(parts[2], "Status Code: "))
		if err != nil || statusCode != 200 {
			continue
		}

		url := strings.ToLower(strings.TrimSpace(parts[0]))
		if strings.HasSuffix(url, ".gif") {
			continue
		}

		reqTime, err := strconv.ParseFloat(strings.TrimSuffix(parts[1], "s"), 64)
		if err != nil {
			continue
		}

		if stats[url] == nil {
			stats[url] = &reqStat{}
		}

		stats[url].count++
		stats[url].sum += reqTime
	}

	avgs := make([]reqAvg, 0, len(stats))
	for reqUrl, stat := range stats {
		avgs = append(avgs, reqAvg{
			url: reqUrl,
			avg: stat.sum / float64(stat.count),
		})
	}

	sort.Slice(avgs, func(i, j int) bool {
		return avgs[i].avg > avgs[j].avg
	})

	limit := 10
	if len(avgs) < 10 {
		limit = len(avgs)
	}

	res := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		res = append(res, avgs[i].url)
	}

	return res
}

func main() {
	reqs := []string{
		"/articles.html?id=4, 0.12s, Status Code: 200",
		"/articles.html?id=4, 0.23s, Status Code: 200",
		"/vendor/bootstrap.min.js, 0.89s, Status Code: 200",
		"/VENDOR/BOOTSTRAP.MIN.JS, 0.67s, Status Code: 200",
	}

	slowestReqs := request_analyzer(reqs)

	for _, req := range slowestReqs {
		fmt.Println(req)
	}
}
